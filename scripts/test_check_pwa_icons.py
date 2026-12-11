"""Testes do validador dos ícones do PWA."""

from __future__ import annotations

import json
import shutil
import struct
import tempfile
import unittest
import zlib
from pathlib import Path

import check_pwa_icons

REPO_ROOT = Path(__file__).resolve().parent.parent


def _chunk(chunk_type: bytes, data: bytes) -> bytes:
    """Monta um chunk PNG com CRC."""
    return (
        struct.pack(">I", len(data))
        + chunk_type
        + data
        + struct.pack(">I", zlib.crc32(chunk_type + data) & 0xFFFFFFFF)
    )


def write_png(path: Path, size: int, pixel_at) -> None:
    """Grava um PNG RGBA de 8 bits gerado pixel a pixel."""
    rows = bytearray()
    for y in range(size):
        rows.append(0)
        for x in range(size):
            rows.extend(pixel_at(x, y))
    header = struct.pack(">IIBBBBB", size, size, 8, 6, 0, 0, 0)
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_bytes(
        check_pwa_icons.PNG_SIGNATURE
        + _chunk(b"IHDR", header)
        + _chunk(b"IDAT", zlib.compress(bytes(rows), 9))
        + _chunk(b"IEND", b"")
    )


class CheckPwaIconsTest(unittest.TestCase):
    def setUp(self) -> None:
        self.temp_dir = tempfile.TemporaryDirectory()
        self.root = Path(self.temp_dir.name)
        tokens = (
            REPO_ROOT / "design-system" / "tokens.css"
        ).read_text(encoding="utf-8")
        (self.root / "design-system").mkdir()
        (self.root / "design-system" / "tokens.css").write_text(
            tokens, encoding="utf-8"
        )
        self.background = (10, 10, 10)
        self.foreground = (255, 183, 3)
        (self.root / "frontend" / "public" / "icons").mkdir(parents=True)
        shutil.copy(
            REPO_ROOT / "frontend" / "public" / "icons" / "logo.svg",
            self.root / "frontend" / "public" / "icons" / "logo.svg",
        )
        (self.root / "frontend" / "src" / "components").mkdir(parents=True)
        shutil.copy(
            REPO_ROOT / "frontend" / "src" / "components" / "BrandLogo.vue",
            self.root / "frontend" / "src" / "components" / "BrandLogo.vue",
        )
        self.write_manifest()
        self.write_index()
        self.write_icons()

    def tearDown(self) -> None:
        self.temp_dir.cleanup()

    def write(self, name: str, content: str) -> Path:
        path = self.root / name
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(content, encoding="utf-8")
        return path

    def write_manifest(self, icons: list[dict] | None = None) -> None:
        if icons is None:
            icons = [
                {
                    "src": f"/icons/{spec.filename}",
                    "sizes": f"{spec.size}x{spec.size}",
                    "type": "image/png",
                    **({"purpose": "maskable"} if spec.purpose == "maskable" else {}),
                }
                for spec in check_pwa_icons.MANIFEST_ICONS
            ]
        manifest = {
            "id": "/",
            "name": "Brocados Lanches",
            "short_name": "Brocados",
            "start_url": "/",
            "scope": "/",
            "display": "standalone",
            "orientation": "portrait-primary",
            "background_color": "#0A0A0A",
            "theme_color": "#0A0A0A",
            "icons": icons,
        }
        admin = {
            **manifest,
            "id": "/admin",
            "name": "Brocados Admin",
            "short_name": "Brocados Admin",
            "start_url": "/admin",
            "scope": "/admin",
        }
        self.write("frontend/public/manifest.webmanifest", json.dumps(manifest))
        self.write("frontend/public/manifest-admin.webmanifest", json.dumps(admin))

    def write_index(self) -> None:
        self.write(
            "frontend/index.html",
            '<meta name="theme-color" content="#0A0A0A" />\n'
            '<meta name="apple-mobile-web-app-capable" content="yes" />\n'
            '<link rel="manifest" href="/manifest.webmanifest" />\n'
            '<link rel="icon" href="/icons/logo.svg" type="image/svg+xml" />\n'
            '<link rel="icon" href="/icons/icon-192.png" type="image/png" />\n'
            '<link rel="apple-touch-icon" href="/icons/apple-touch-icon.png" />\n',
        )

    def write_icons(self, radius_ratio: dict[str, float] | None = None) -> None:
        ratios = radius_ratio or {"any": 0.34, "maskable": 0.26}
        for spec in check_pwa_icons.ICONS:
            self.write_icon(spec, ratios[spec.purpose])

    def write_icon(
        self,
        spec: check_pwa_icons.IconSpec,
        radius_ratio: float,
        alpha: int = 255,
        background: tuple[int, int, int] | None = None,
    ) -> None:
        """Desenha um disco com borda suave, imitando arte antialiased."""
        radius = spec.size * radius_ratio
        center = spec.size / 2
        bg = background or self.background
        # Borda de 2 px: gera dezenas de tons intermediários, como um traço real.
        edge = 2.0

        def pixel_at(x: int, y: int) -> tuple[int, int, int, int]:
            distance = ((x + 0.5 - center) ** 2 + (y + 0.5 - center) ** 2) ** 0.5
            coverage = min(max((radius - distance) / edge + 0.5, 0.0), 1.0)
            color = tuple(
                round(bg[channel] + (self.foreground[channel] - bg[channel]) * coverage)
                for channel in range(3)
            )
            return (*color, alpha)

        write_png(
            self.root / "frontend" / "public" / "icons" / spec.filename,
            spec.size,
            pixel_at,
        )

    def icon_errors(self) -> list[str]:
        return check_pwa_icons.collect_errors(self.root)

    def test_repository_icons_are_valid(self) -> None:
        self.assertEqual(check_pwa_icons.collect_errors(REPO_ROOT), [])

    def test_accepts_valid_fixture(self) -> None:
        self.assertEqual(self.icon_errors(), [])

    def test_detects_missing_icon_file(self) -> None:
        (self.root / "frontend" / "public" / "icons" / "icon-192.png").unlink()

        errors = self.icon_errors()

        self.assertTrue(any("icon-192.png" in error and "ausente" in error for error in errors))

    def test_detects_icon_size_diverging_from_manifest(self) -> None:
        spec = check_pwa_icons.IconSpec("icon-192.png", 192, "any")
        small = check_pwa_icons.IconSpec("icon-64.png", 64, "any")
        self.write_icon(small, 0.34)
        shutil.copy(
            self.root / "frontend" / "public" / "icons" / "icon-64.png",
            self.root / "frontend" / "public" / "icons" / spec.filename,
        )

        errors = self.icon_errors()

        self.assertTrue(any("icon-192.png" in error and "diverge" in error for error in errors))

    def test_detects_icon_without_antialiasing(self) -> None:
        spec = check_pwa_icons.ICONS[0]
        center = spec.size / 2
        radius = spec.size * 0.34

        def pixel_at(x: int, y: int) -> tuple[int, int, int, int]:
            inside = ((x + 0.5 - center) ** 2 + (y + 0.5 - center) ** 2) ** 0.5 <= radius
            return (*(self.foreground if inside else self.background), 255)

        write_png(
            self.root / "frontend" / "public" / "icons" / spec.filename,
            spec.size,
            pixel_at,
        )

        errors = self.icon_errors()

        self.assertTrue(any("antialiasing" in error for error in errors))

    def test_detects_transparent_icon(self) -> None:
        self.write_icon(check_pwa_icons.ICONS[0], 0.34, alpha=200)

        errors = self.icon_errors()

        self.assertTrue(any("opaco" in error for error in errors))

    def test_detects_background_outside_design_system(self) -> None:
        self.write_icon(check_pwa_icons.ICONS[0], 0.34, background=(8, 8, 8))

        errors = self.icon_errors()

        self.assertTrue(any("--bg-primary" in error for error in errors))

    def test_detects_art_outside_maskable_safe_zone(self) -> None:
        maskable = next(
            spec for spec in check_pwa_icons.ICONS if spec.purpose == "maskable"
        )
        self.write_icon(maskable, 0.44)

        errors = self.icon_errors()

        self.assertTrue(any("zona segura" in error for error in errors))

    def test_detects_art_too_small_for_regular_icon(self) -> None:
        self.write_icon(check_pwa_icons.ICONS[0], 0.15)

        errors = self.icon_errors()

        self.assertTrue(any("arte ocupa" in error for error in errors))

    def test_detects_manifest_without_maskable_purpose(self) -> None:
        icons = [
            {
                "src": f"/icons/{spec.filename}",
                "sizes": f"{spec.size}x{spec.size}",
                "type": "image/png",
            }
            for spec in check_pwa_icons.ICONS
        ]
        self.write_manifest(icons)

        errors = self.icon_errors()

        self.assertTrue(any("purpose maskable" in error for error in errors))

    def test_detects_manifest_color_outside_tokens(self) -> None:
        manifest = json.loads(
            (self.root / "frontend/public/manifest.webmanifest").read_text()
        )
        manifest["theme_color"] = "#080808"
        self.write("frontend/public/manifest.webmanifest", json.dumps(manifest))

        errors = self.icon_errors()

        self.assertTrue(any("theme_color" in error for error in errors))

    def test_detects_logo_stroke_outside_palette(self) -> None:
        logo = self.root / "frontend/public/icons/logo.svg"
        logo.write_text(
            logo.read_text(encoding="utf-8").replace("#FFB703", "#080808"),
            encoding="utf-8",
        )

        errors = self.icon_errors()

        self.assertTrue(any("--brand-neon" in error for error in errors))

    def test_detects_logo_path_missing_from_svg(self) -> None:
        component = self.root / "frontend/src/components/BrandLogo.vue"
        component.write_text(
            component.read_text(encoding="utf-8").replace(
                'd="M5 18.8h14v.4A2.8', 'd="M9 18.8h14v.4A2.8'
            ),
            encoding="utf-8",
        )

        errors = self.icon_errors()

        self.assertTrue(any("não existe no SVG" in error for error in errors))

    def test_detects_missing_svg_favicon(self) -> None:
        self.write("frontend/index.html", '<link rel="icon" href="/favicon.ico" />')

        errors = self.icon_errors()

        self.assertTrue(any("favicon SVG" in error for error in errors))

    def test_detects_missing_manifest_icon_entry(self) -> None:
        manifest = json.loads(
            (self.root / "frontend/public/manifest.webmanifest").read_text()
        )
        manifest["icons"] = manifest["icons"][:1]
        self.write("frontend/public/manifest.webmanifest", json.dumps(manifest))

        errors = self.icon_errors()

        self.assertTrue(any("não declarado" in error for error in errors))

    def test_reads_icon_stats(self) -> None:
        stats = check_pwa_icons.inspect_png(
            self.root / "frontend/public/icons/icon-512.png"
        )

        self.assertTrue(stats.opaque)
        self.assertEqual(stats.background, self.background)
        self.assertGreaterEqual(stats.distinct_colors, 32)
        self.assertIsNotNone(stats.ink_bbox)
        # O disco centralizado deixa margem em todos os lados.
        self.assertGreater(stats.ink_bbox[0], 0)
        self.assertLess(stats.ink_bbox[2], stats.width - 1)


if __name__ == "__main__":
    unittest.main()
