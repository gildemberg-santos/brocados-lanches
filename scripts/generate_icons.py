#!/usr/bin/env python3
"""Gera os ícones do PWA a partir do logo oficial em SVG.

O logo em vetor é a única fonte da arte: `frontend/public/icons/logo.svg`.
Este script rasteriza o SVG com ImageMagick em alta densidade, recorta a arte
e a centraliza sobre o fundo do design system, produzindo os PNGs declarados no
`manifest.webmanifest`.

Uso:
    python3 scripts/generate_icons.py            # grava os três ícones
    python3 scripts/generate_icons.py --dry-run  # mostra os comandos

Depois de regerar, rode `make icons-check` para validar tamanho, opacidade,
antialiasing, cor de fundo e zona segura do ícone maskable.
"""

from __future__ import annotations

import argparse
import re
import shutil
import subprocess
import sys
import tempfile
from dataclasses import dataclass
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
LOGO_PATH = Path("frontend/public/icons/logo.svg")
OUTPUT_DIR = Path("frontend/public/icons")
TOKENS_CSS = Path("design-system/tokens.css")

# Fração do lado do ícone ocupada pela arte. O ícone maskable precisa caber no
# círculo seguro de 80% do artefato: o maior quadrado inscrito nele tem
# sqrt(2) * 40% ≈ 56,5% de lado, por isso a arte é menor.
TARGET_RATIOS = {"any": 0.72, "maskable": 0.54}

# Densidade da leitura do SVG: garante traços suaves antes do recorte e da
# redução final, evitando bordas serrilhadas nos PNGs pequenos.
SVG_DENSITY = "1200"
RENDER_CANVAS = "1024x1024"


class RendererMissingError(RuntimeError):
    """Nenhum rasterizador de SVG compatível foi encontrado."""


@dataclass(frozen=True)
class IconSpec:
    """Ícone gerado, com o tamanho final e o propósito no manifest."""

    filename: str
    size: int
    purpose: str

    @property
    def target_pixels(self) -> int:
        """Lado da caixa onde a arte é encaixada, antes da composição."""
        return round(self.size * TARGET_RATIOS[self.purpose])


ICONS = (
    IconSpec("apple-touch-icon.png", 180, "any"),
    IconSpec("icon-192.png", 192, "any"),
    IconSpec("icon-512.png", 512, "any"),
    IconSpec("icon-maskable-512.png", 512, "maskable"),
)


def read_tokens(root: Path = ROOT) -> dict[str, str]:
    """Lê as variáveis CSS do design system."""
    text = (root / TOKENS_CSS).read_text(encoding="utf-8")
    return dict(re.findall(r"(--[a-z0-9-]+)\s*:\s*([^;]+);", text))


def resolve_image_magick() -> list[str]:
    """Retorna o prefixo do comando do ImageMagick disponível."""
    if shutil.which("magick"):
        return ["magick"]
    if shutil.which("convert"):
        return ["convert"]
    raise RendererMissingError(
        "ImageMagick não encontrado; instale o pacote `imagemagick` para gerar os ícones"
    )


def render_command(
    prefix: list[str],
    logo: Path,
    icon: IconSpec,
    background: str,
    output: Path,
) -> list[str]:
    """Monta o comando que renderiza, recorta e centraliza um ícone."""
    return [
        *prefix,
        # O fundo entra na renderização: assim o antialiasing é calculado
        # contra a cor final, sem halo escuro de pixels transparentes.
        "-background",
        background,
        "-density",
        SVG_DENSITY,
        str(logo),
        "-flatten",
        "-resize",
        RENDER_CANVAS,
        "-trim",
        "+repage",
        "-filter",
        "Lanczos",
        "-resize",
        f"{icon.target_pixels}x{icon.target_pixels}",
        "-background",
        background,
        "-gravity",
        "center",
        "-extent",
        f"{icon.size}x{icon.size}",
        "-depth",
        "8",
        "-strip",
        f"PNG24:{output}",
    ]


def render_icon(
    prefix: list[str],
    logo: Path,
    icon: IconSpec,
    background: str,
    output: Path,
) -> None:
    """Executa o ImageMagick e grava o ícone de forma atômica."""
    output.parent.mkdir(parents=True, exist_ok=True)
    with tempfile.NamedTemporaryFile(
        dir=output.parent, prefix=f".{output.stem}-", suffix=".png", delete=False
    ) as handle:
        temporary = Path(handle.name)
    try:
        command = render_command(prefix, logo, icon, background, temporary)
        subprocess.run(command, check=True, capture_output=True, text=True)
        if not temporary.is_file() or temporary.stat().st_size == 0:
            raise RuntimeError(f"ImageMagick não produziu {icon.filename}")
        temporary.replace(output)
    finally:
        temporary.unlink(missing_ok=True)


def generate(root: Path = ROOT, dry_run: bool = False) -> list[Path]:
    """Gera todos os ícones declarados em ICONS."""
    tokens = read_tokens(root)
    background = tokens.get("--bg-primary")
    if not background:
        raise RuntimeError(f"{TOKENS_CSS}: token --bg-primary ausente")

    logo = root / LOGO_PATH
    if not logo.is_file():
        raise FileNotFoundError(f"{LOGO_PATH}: logo em SVG ausente")

    prefix = resolve_image_magick()
    written: list[Path] = []
    for icon in ICONS:
        output = root / OUTPUT_DIR / icon.filename
        if dry_run:
            print(
                " ".join(
                    render_command(prefix, logo, icon, background.strip(), output)
                )
            )
        else:
            render_icon(prefix, logo, icon, background.strip(), output)
            print(f"{output.relative_to(root)}: {icon.size}x{icon.size} ({icon.purpose})")
        written.append(output)
    return written


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument(
        "--dry-run",
        action="store_true",
        help="imprime os comandos do ImageMagick sem gravar arquivos",
    )
    args = parser.parse_args(argv)
    try:
        generate(dry_run=args.dry_run)
    except (RendererMissingError, FileNotFoundError, RuntimeError) as error:
        print(f"generate_icons: {error}", file=sys.stderr)
        return 1
    except subprocess.CalledProcessError as error:
        detail = (error.stderr or "").strip()
        print(f"generate_icons: ImageMagick falhou: {detail}", file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
