"""Testes do gerador dos ícones do PWA."""

from __future__ import annotations

import shutil
import tempfile
import unittest
from pathlib import Path
from unittest import mock

import check_pwa_icons
import generate_icons

REPO_ROOT = Path(__file__).resolve().parent.parent


def image_magick_available() -> bool:
    """Informa se o ImageMagick está disponível para o teste de integração."""
    return bool(shutil.which("magick") or shutil.which("convert"))


class GenerateIconsTest(unittest.TestCase):
    def setUp(self) -> None:
        self.temp_dir = tempfile.TemporaryDirectory()
        self.root = Path(self.temp_dir.name)
        (self.root / "design-system").mkdir()
        shutil.copy(
            REPO_ROOT / "design-system" / "tokens.css",
            self.root / "design-system" / "tokens.css",
        )
        icons_dir = self.root / "frontend" / "public" / "icons"
        icons_dir.mkdir(parents=True)
        shutil.copy(REPO_ROOT / generate_icons.LOGO_PATH, icons_dir / "logo.svg")

    def tearDown(self) -> None:
        self.temp_dir.cleanup()

    def test_reads_tokens_from_design_system(self) -> None:
        tokens = generate_icons.read_tokens(self.root)

        self.assertEqual(tokens["--bg-primary"], "#0A0A0A")
        self.assertEqual(tokens["--brand-neon"], "#FFB703")

    def test_maskable_art_stays_inside_safe_zone(self) -> None:
        maskable = next(
            icon for icon in generate_icons.ICONS if icon.purpose == "maskable"
        )

        ratio = maskable.target_pixels / maskable.size

        # O maior quadrado inscrito no círculo seguro (raio de 40%) tem 56,5%.
        self.assertLessEqual(ratio, 0.565)
        self.assertGreater(ratio, 0.4)

    def test_render_command_flattens_on_brand_background(self) -> None:
        icon = generate_icons.ICONS[0]

        command = generate_icons.render_command(
            ["convert"],
            Path("logo.svg"),
            icon,
            "#0A0A0A",
            Path("out.png"),
        )

        self.assertEqual(command[0], "convert")
        self.assertIn("-background", command)
        self.assertIn("#0A0A0A", command)
        self.assertIn("-flatten", command)
        self.assertIn("-trim", command)
        self.assertIn("-extent", command)
        self.assertEqual(command[-1], "PNG24:out.png")
        self.assertIn(f"{icon.target_pixels}x{icon.target_pixels}", command)

    def test_missing_image_magick_is_reported(self) -> None:
        with mock.patch.object(generate_icons.shutil, "which", return_value=None):
            with self.assertRaises(generate_icons.RendererMissingError):
                generate_icons.resolve_image_magick()

    def test_dry_run_does_not_write_icons(self) -> None:
        generate_icons.generate(self.root, dry_run=True)

        icons_dir = self.root / "frontend" / "public" / "icons"
        self.assertFalse((icons_dir / "icon-192.png").exists())
        self.assertFalse((icons_dir / "icon-512.png").exists())
        self.assertFalse((icons_dir / "icon-maskable-512.png").exists())

    @unittest.skipUnless(
        image_magick_available(), "ImageMagick não está instalado neste ambiente"
    )
    def test_generates_valid_icons_from_logo(self) -> None:
        generate_icons.generate(self.root)

        icons_dir = self.root / "frontend" / "public" / "icons"
        for spec in generate_icons.ICONS:
            with self.subTest(icon=spec.filename):
                stats = check_pwa_icons.inspect_png(
                    icons_dir / spec.filename,
                    safe_zone_ratio=check_pwa_icons.MASKABLE_SAFE_RADIUS_RATIO
                    if spec.purpose == "maskable"
                    else None,
                )
                self.assertEqual((stats.width, stats.height), (spec.size, spec.size))
                self.assertTrue(stats.opaque)
                self.assertEqual(stats.background, (10, 10, 10))
                self.assertGreaterEqual(
                    stats.distinct_colors, check_pwa_icons.MIN_DISTINCT_COLORS
                )
                self.assertIsNotNone(stats.ink_bbox)
                min_x, min_y, max_x, max_y = stats.ink_bbox
                extent = max(max_x - min_x + 1, max_y - min_y + 1) / spec.size
                low, high = check_pwa_icons.INK_RATIO_RANGE[spec.purpose]
                self.assertGreaterEqual(extent, low)
                self.assertLessEqual(extent, high)
                self.assertEqual(stats.unsafe_pixels, 0)


if __name__ == "__main__":
    unittest.main()
