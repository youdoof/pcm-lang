"""Checks the styles of the installed package against the shared palette."""

import json
import unittest

from pygments.styles import get_style_by_name
from samples import FOLDER
from test_lexer import CLASS_OF_TYPE

PALETTE = json.loads((FOLDER.parent / "palette.json").read_text(encoding="utf-8"))

# Each style, and the set of palette.json it follows.
STYLES = {"pcm-light": "light", "pcm-dark": "dark"}


class Lookup(unittest.TestCase):
    def test_pygments_finds_each_style_by_name(self):
        for name in STYLES:
            with self.subTest(name):
                self.assertEqual(get_style_by_name(name).name, name)


class Palette(unittest.TestCase):
    def test_every_class_has_the_colour_of_the_palette_and_no_other_mark(self):
        self.assertEqual(set(CLASS_OF_TYPE.values()), set(PALETTE["classes"]))
        for name, colours in STYLES.items():
            style = get_style_by_name(name)
            for token_type, class_name in CLASS_OF_TYPE.items():
                with self.subTest(style=name, token_type=token_type):
                    want = PALETTE["classes"][class_name]
                    got = style.style_for_token(token_type)
                    self.assertEqual("#" + str(got["color"]).upper(), want[colours])
                    self.assertEqual(got["underline"], class_name == "internal-function")
                    self.assertFalse(got["bold"] or got["italic"] or got["bgcolor"] or got["border"])

    def test_each_style_has_the_background_of_the_palette(self):
        for name, colours in STYLES.items():
            with self.subTest(name):
                self.assertEqual(
                    get_style_by_name(name).background_color.upper(), PALETTE["background"][colours]
                )


if __name__ == "__main__":
    unittest.main()
