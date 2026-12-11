#!/usr/bin/env python3
"""Valida os ícones do PWA e sua ligação com o logo oficial.

Confere o `manifest.webmanifest`, os PNGs em `frontend/public/icons/` e o SVG
que serve de fonte da arte. O objetivo é impedir ícones borrados, sem
antialiasing, com a cor de fundo fora do design system ou com a arte cortada
pela zona segura do ícone maskable.

Uso:
    python3 scripts/check_pwa_icons.py
"""

from __future__ import annotations

import json
import re
import struct
import sys
import zlib
from dataclasses import dataclass
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
TOKENS_CSS = Path("design-system/tokens.css")
MANIFEST = Path("frontend/public/manifest.webmanifest")
ICONS_DIR = Path("frontend/public/icons")
LOGO = Path("frontend/public/icons/logo.svg")
BRAND_LOGO_VUE = Path("frontend/src/components/BrandLogo.vue")
INDEX_HTML = Path("frontend/index.html")

MANIFEST_ADMIN = Path("frontend/public/manifest-admin.webmanifest")

PNG_SIGNATURE = b"\x89PNG\r\n\x1a\n"
CHANNELS_BY_COLOR_TYPE = {0: 1, 2: 3, 4: 2, 6: 4}

# Faixa aceitável para o maior lado da arte em relação ao lado do ícone.
INK_RATIO_RANGE = {"any": (0.62, 0.80), "maskable": (0.40, 0.565)}
# Margem mínima entre a arte e a borda do ícone.
MIN_MARGIN_RATIO = {"any": 0.06, "maskable": 0.18}
# Cores mínimas no PNG: com antialiasing a arte gera dezenas de tons.
MIN_DISTINCT_COLORS = 32
# Fundo precisa dominar o ícone; só a arte ocupa o restante.
MIN_BACKGROUND_RATIO = 0.5
# Zona segura do ícone maskable: círculo com 80% de diâmetro (raio de 40%).
MASKABLE_SAFE_RADIUS_RATIO = 0.4
# Distância mínima (por canal) para considerar um pixel como arte e não como
# fundo: ignora o ruído de arredondamento das bordas antialiased.
INK_THRESHOLD = 32


class PngError(ValueError):
    """PNG inválido ou em formato não suportado pelo validador."""


@dataclass(frozen=True)
class PngImage:
    """Imagem PNG decodificada em pixels sem compressão."""

    width: int
    height: int
    channels: int
    pixels: bytes


@dataclass(frozen=True)
class IconStats:
    """Medidas usadas para validar a qualidade e o enquadramento do ícone."""

    width: int
    height: int
    opaque: bool
    distinct_colors: int
    background: tuple[int, ...]
    background_ratio: float
    ink_bbox: tuple[int, int, int, int] | None
    ink_ratio: float
    unsafe_pixels: int


@dataclass(frozen=True)
class IconSpec:
    """Ícone esperado no manifest."""

    filename: str
    size: int
    purpose: str


APPLE_TOUCH_ICON = IconSpec("apple-touch-icon.png", 180, "any")
MANIFEST_ICONS = (
    IconSpec("icon-192.png", 192, "any"),
    IconSpec("icon-512.png", 512, "any"),
    IconSpec("icon-maskable-512.png", 512, "maskable"),
)
ICONS = (APPLE_TOUCH_ICON, *MANIFEST_ICONS)


def read_tokens(root: Path = ROOT) -> dict[str, str]:
    """Lê as variáveis CSS do design system."""
    path = root / TOKENS_CSS
    if not path.is_file():
        return {}
    text = path.read_text(encoding="utf-8")
    return dict(re.findall(r"(--[a-z0-9-]+)\s*:\s*([^;]+);", text))


def _paeth(a: int, b: int, c: int) -> int:
    """Preditor de Paeth do filtro PNG (tipo 4)."""
    estimate = a + b - c
    distance_a = abs(estimate - a)
    distance_b = abs(estimate - b)
    distance_c = abs(estimate - c)
    if distance_a <= distance_b and distance_a <= distance_c:
        return a
    if distance_b <= distance_c:
        return b
    return c


def _unfilter(raw: bytes, width: int, height: int, bpp: int) -> bytes:
    """Reverte os filtros de linha do PNG."""
    stride = width * bpp
    if len(raw) < height * (stride + 1):
        raise PngError("dados de imagem truncados")
    output = bytearray(stride * height)
    previous = bytearray(stride)
    position = 0
    for row in range(height):
        filter_type = raw[position]
        position += 1
        line = bytearray(raw[position : position + stride])
        position += stride
        if filter_type == 1:
            for index in range(bpp, stride):
                line[index] = (line[index] + line[index - bpp]) & 0xFF
        elif filter_type == 2:
            for index in range(stride):
                line[index] = (line[index] + previous[index]) & 0xFF
        elif filter_type == 3:
            for index in range(stride):
                left = line[index - bpp] if index >= bpp else 0
                line[index] = (line[index] + ((left + previous[index]) >> 1)) & 0xFF
        elif filter_type == 4:
            for index in range(stride):
                left = line[index - bpp] if index >= bpp else 0
                up = previous[index]
                up_left = previous[index - bpp] if index >= bpp else 0
                line[index] = (line[index] + _paeth(left, up, up_left)) & 0xFF
        elif filter_type != 0:
            raise PngError(f"filtro PNG desconhecido: {filter_type}")
        output[row * stride : (row + 1) * stride] = line
        previous = line
    return bytes(output)


def read_png(path: Path) -> PngImage:
    """Decodifica um PNG de 8 bits, sem entrelaçamento, em RGBA/RGB/cinza."""
    data = path.read_bytes()
    if not data.startswith(PNG_SIGNATURE):
        raise PngError("assinatura PNG ausente")

    position = len(PNG_SIGNATURE)
    width = height = bit_depth = color_type = interlace = None
    compressed = bytearray()
    while position + 8 <= len(data):
        length = struct.unpack(">I", data[position : position + 4])[0]
        chunk_type = data[position + 4 : position + 8]
        chunk = data[position + 8 : position + 8 + length]
        if len(chunk) != length:
            raise PngError(f"chunk {chunk_type!r} truncado")
        if chunk_type == b"IHDR":
            if length != 13:
                raise PngError("IHDR inválido")
            width, height, bit_depth, color_type, compression, filtering, interlace = (
                struct.unpack(">IIBBBBB", chunk)
            )
            if compression != 0 or filtering != 0:
                raise PngError("compressão/filtro PNG inválido")
        elif chunk_type == b"IDAT":
            compressed.extend(chunk)
        position += 12 + length

    if width is None or height is None or color_type is None:
        raise PngError("IHDR ausente")
    if bit_depth != 8 or interlace != 0:
        raise PngError("use PNG de 8 bits e sem entrelaçamento")
    channels = CHANNELS_BY_COLOR_TYPE.get(color_type)
    if channels is None:
        raise PngError(f"tipo de cor PNG não suportado: {color_type}")

    try:
        raw = zlib.decompress(bytes(compressed))
    except zlib.error as error:
        raise PngError(f"dados comprimidos inválidos: {error}") from error
    pixels = _unfilter(raw, width, height, channels)
    return PngImage(width=width, height=height, channels=channels, pixels=pixels)


def inspect_png(
    path: Path, safe_zone_ratio: float | None = None
) -> IconStats:
    """Calcula fundo, cores, contorno da arte e violações da zona segura."""
    image = read_png(path)
    channels = image.channels
    pixel_count = image.width * image.height
    colors: dict[tuple[int, ...], int] = {}
    opaque = True
    pixels = image.pixels

    for index in range(0, len(pixels), channels):
        pixel = tuple(pixels[index : index + channels])
        colors[pixel] = colors.get(pixel, 0) + 1
        if channels in (2, 4) and pixel[-1] != 255:
            opaque = False

    background, background_count = max(colors.items(), key=lambda item: item[1])
    background_rgb = background[:3]
    min_x, min_y = image.width, image.height
    max_x = max_y = -1
    ink_count = 0
    unsafe = 0
    center = image.width / 2
    radius = (safe_zone_ratio or 0) * image.width

    for y in range(image.height):
        row_start = y * image.width * channels
        for x in range(image.width):
            offset = row_start + x * channels
            pixel = pixels[offset : offset + channels]
            if (
                max(abs(pixel[channel] - background_rgb[channel]) for channel in range(3))
                <= INK_THRESHOLD
            ):
                continue
            ink_count += 1
            min_x = min(min_x, x)
            min_y = min(min_y, y)
            max_x = max(max_x, x)
            max_y = max(max_y, y)
            if radius:
                dx = x + 0.5 - center
                dy = y + 0.5 - center
                if dx * dx + dy * dy > radius * radius:
                    unsafe += 1

    bbox = None if ink_count == 0 else (min_x, min_y, max_x, max_y)
    return IconStats(
        width=image.width,
        height=image.height,
        opaque=opaque,
        distinct_colors=len(colors),
        background=background_rgb,
        background_ratio=background_count / pixel_count,
        ink_bbox=bbox,
        ink_ratio=ink_count / pixel_count,
        unsafe_pixels=unsafe,
    )


def _hex_to_rgb(value: str) -> tuple[int, int, int] | None:
    """Converte #RGB ou #RRGGBB em uma tripla de canais."""
    value = value.strip()
    if not value.startswith("#"):
        return None
    digits = value[1:]
    if len(digits) == 3:
        digits = "".join(character * 2 for character in digits)
    if len(digits) != 6:
        return None
    try:
        return tuple(int(digits[index : index + 2], 16) for index in (0, 2, 4))  # type: ignore[return-value]
    except ValueError:
        return None


def _normalize_svg_path(value: str) -> str:
    """Normaliza espaços do atributo `d` para comparar caminhos."""
    return re.sub(r"\s+", " ", value).strip()


def _validate_manifest_file(
    root: Path, manifest_path: Path, background: str, *, expected: dict[str, str]
) -> list[str]:
    """Confere a declaração dos ícones e as cores de um manifest."""
    errors: list[str] = []
    path = root / manifest_path
    if not path.is_file():
        return [f"{manifest_path}: arquivo ausente"]
    try:
        manifest = json.loads(path.read_text(encoding="utf-8"))
    except json.JSONDecodeError as error:
        return [f"{manifest_path}: JSON inválido ({error})"]

    for field in ("background_color", "theme_color"):
        value = str(manifest.get(field, "")).strip().upper()
        if value != background.strip().upper():
            errors.append(
                f"{manifest_path}: {field} {value or 'ausente'} diverge do token "
                f"--bg-primary ({background.strip()})"
            )

    for field, want in expected.items():
        if str(manifest.get(field, "")).strip() != want:
            errors.append(f"{manifest_path}: {field} deveria ser {want!r}")

    if str(manifest.get("display", "")).strip() != "standalone":
        errors.append(f"{manifest_path}: display deveria ser standalone")

    declared = manifest.get("icons")
    if not isinstance(declared, list):
        return errors + [f"{manifest_path}: lista `icons` ausente"]

    by_source = {
        str(item.get("src", "")): item
        for item in declared
        if isinstance(item, dict)
    }
    for icon in MANIFEST_ICONS:
        source = f"/icons/{icon.filename}"
        item = by_source.get(source)
        if item is None:
            errors.append(f"{manifest_path}: ícone {source} não declarado")
            continue
        if str(item.get("sizes", "")).strip() != f"{icon.size}x{icon.size}":
            errors.append(
                f"{manifest_path}: {source} deveria declarar sizes "
                f"{icon.size}x{icon.size}"
            )
        if str(item.get("type", "")).strip() != "image/png":
            errors.append(f"{manifest_path}: {source} deveria usar type image/png")
        purpose = str(item.get("purpose", "any")).strip()
        if icon.purpose == "maskable" and purpose != "maskable":
            errors.append(f"{manifest_path}: {source} deveria ter purpose maskable")
        if icon.purpose == "any" and purpose == "maskable":
            errors.append(f"{manifest_path}: {source} não deveria ser maskable")
    return errors


def validate_manifest(root: Path, background: str) -> list[str]:
    """Confere os manifests do cliente e do admin."""
    errors = _validate_manifest_file(
        root,
        MANIFEST,
        background,
        expected={"id": "/", "start_url": "/", "scope": "/"},
    )
    errors.extend(
        _validate_manifest_file(
            root,
            MANIFEST_ADMIN,
            background,
            expected={"id": "/admin", "start_url": "/admin", "scope": "/admin"},
        )
    )
    return errors


def validate_icon(root: Path, icon: IconSpec, background: str) -> list[str]:
    """Valida um PNG: tamanho, opacidade, cor, antialiasing e enquadramento."""
    errors: list[str] = []
    path = root / ICONS_DIR / icon.filename
    relative = path.relative_to(root)
    if not path.is_file() or path.stat().st_size == 0:
        return [f"{relative}: arquivo ausente"]

    try:
        stats = inspect_png(
            path,
            safe_zone_ratio=MASKABLE_SAFE_RADIUS_RATIO
            if icon.purpose == "maskable"
            else None,
        )
    except PngError as error:
        return [f"{relative}: PNG inválido ({error})"]

    if (stats.width, stats.height) != (icon.size, icon.size):
        errors.append(
            f"{relative}: {stats.width}x{stats.height} diverge de "
            f"{icon.size}x{icon.size}"
        )
    if not stats.opaque:
        errors.append(f"{relative}: o ícone precisa ser totalmente opaco")
    if stats.background != _hex_to_rgb(background):
        expected = _hex_to_rgb(background)
        errors.append(
            f"{relative}: fundo {stats.background} diverge do token "
            f"--bg-primary {expected}"
        )
    if stats.background_ratio < MIN_BACKGROUND_RATIO:
        errors.append(
            f"{relative}: fundo cobre apenas "
            f"{stats.background_ratio:.0%} do ícone"
        )
    if stats.distinct_colors < MIN_DISTINCT_COLORS:
        errors.append(
            f"{relative}: apenas {stats.distinct_colors} cores; sem "
            "antialiasing a arte fica serrilhada"
        )
    if stats.ink_bbox is None:
        return errors + [f"{relative}: nenhuma arte encontrada sobre o fundo"]

    min_x, min_y, max_x, max_y = stats.ink_bbox
    art_extent = max(max_x - min_x + 1, max_y - min_y + 1)
    ratio = art_extent / icon.size
    low, high = INK_RATIO_RANGE[icon.purpose]
    if not low <= ratio <= high:
        errors.append(
            f"{relative}: arte ocupa {ratio:.0%} do lado; esperado entre "
            f"{low:.0%} e {high:.0%} ({icon.purpose})"
        )
    margin = MIN_MARGIN_RATIO[icon.purpose]
    if min(min_x, min_y, icon.size - 1 - max_x, icon.size - 1 - max_y) < (
        margin * icon.size
    ):
        errors.append(
            f"{relative}: arte encosta na borda; mantenha ao menos "
            f"{margin:.0%} de margem"
        )
    if icon.purpose == "maskable" and stats.unsafe_pixels:
        errors.append(
            f"{relative}: {stats.unsafe_pixels} pixel(s) da arte fora da zona "
            "segura do ícone maskable"
        )
    return errors


def validate_logo(root: Path, brand_color: str) -> list[str]:
    """Garante que o SVG dos ícones espelha o logo do componente."""
    errors: list[str] = []
    logo_path = root / LOGO
    relative = logo_path.relative_to(root)
    if not logo_path.is_file():
        return [f"{relative}: SVG do logo ausente"]

    svg = logo_path.read_text(encoding="utf-8")
    if 'xmlns="http://www.w3.org/2000/svg"' not in svg:
        errors.append(f"{relative}: namespace SVG ausente")
    if not re.search(r'viewBox="\s*0\s+0\s+24\s+24\s*"', svg):
        errors.append(f"{relative}: viewBox deveria ser '0 0 24 24'")
    match = re.search(r'stroke="([^"]+)"', svg)
    if not match:
        errors.append(f"{relative}: atributo stroke ausente")
    elif match.group(1).strip().upper() != brand_color.strip().upper():
        errors.append(
            f"{relative}: stroke {match.group(1)} diverge do token "
            f"--brand-neon ({brand_color.strip()})"
        )

    component_path = root / BRAND_LOGO_VUE
    if not component_path.is_file():
        errors.append(f"{BRAND_LOGO_VUE}: componente da logo ausente")
        return errors
    component = component_path.read_text(encoding="utf-8")
    component_paths = {
        _normalize_svg_path(value) for value in re.findall(r'\bd="([^"]+)"', component)
    }
    svg_paths = {
        _normalize_svg_path(value) for value in re.findall(r'\bd="([^"]+)"', svg)
    }
    if not component_paths:
        errors.append(f"{BRAND_LOGO_VUE}: nenhum caminho de logo encontrado")
    for path in sorted(component_paths - svg_paths):
        errors.append(
            f"{relative}: caminho do logo em {BRAND_LOGO_VUE} não existe no SVG"
        )
    return errors


def validate_index(root: Path) -> list[str]:
    """Exige o favicon vetorial e metadados mínimos do PWA."""
    errors: list[str] = []
    path = root / INDEX_HTML
    if not path.is_file():
        return [f"{INDEX_HTML}: arquivo ausente"]
    html = path.read_text(encoding="utf-8")
    if not re.search(
        r'<link[^>]+rel="icon"[^>]+href="/icons/logo\.svg"[^>]+type="image/svg\+xml"',
        html,
    ):
        errors.append(f"{INDEX_HTML}: favicon SVG /icons/logo.svg ausente")
    if not re.search(r'<link[^>]+rel="manifest"[^>]+href="/manifest\.webmanifest"', html):
        errors.append(f"{INDEX_HTML}: link do manifest ausente")
    if not re.search(r'<meta[^>]+name="theme-color"[^>]+content="#0A0A0A"', html):
        errors.append(f"{INDEX_HTML}: meta theme-color ausente ou divergente")
    if not re.search(
        r'<meta[^>]+name="apple-mobile-web-app-capable"[^>]+content="yes"',
        html,
    ):
        errors.append(f"{INDEX_HTML}: meta apple-mobile-web-app-capable ausente")
    if not re.search(
        r'<link[^>]+rel="apple-touch-icon"[^>]+href="/icons/apple-touch-icon\.png"',
        html,
    ):
        errors.append(f"{INDEX_HTML}: apple-touch-icon.png ausente")
    return errors


def collect_errors(root: Path = ROOT) -> list[str]:
    """Retorna inconsistências dos ícones do PWA e do logo em SVG."""
    tokens = read_tokens(root)
    background = tokens.get("--bg-primary", "").strip()
    brand_color = tokens.get("--brand-neon", "").strip()
    if not background or not brand_color:
        return [f"{TOKENS_CSS}: tokens --bg-primary/--brand-neon ausentes"]

    errors = validate_manifest(root, background)
    for icon in ICONS:
        errors.extend(validate_icon(root, icon, background))
    errors.extend(validate_logo(root, brand_color))
    errors.extend(validate_index(root))
    return errors


def main() -> int:
    errors = collect_errors()
    if errors:
        print("Ícones do PWA inválidos:", file=sys.stderr)
        for error in errors:
            print(f"  - {error}", file=sys.stderr)
        print("Rode `make icons` para regerar a partir do logo em SVG.", file=sys.stderr)
        return 1

    print("Ícones do PWA OK: manifest, PNGs e logo em SVG consistentes.")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
