"""Checks that Pygments finds the installed lexer and styles, and what it does with them."""

import json
import os
import shutil
import subprocess
import sys
import tempfile
import unittest
from importlib.metadata import version
from pathlib import Path

from pygments import highlight
from pygments.formatters import HtmlFormatter
from pygments.lexers import find_lexer_class_for_filename, guess_lexer
from pygments.styles import get_all_styles, get_style_by_name
from samples import FOLDER, read_samples

# The styles of this package, which have a rule for internal functions, and the
# set of palette.json that each one follows.
OUR_STYLES = {"pcm-light": "light", "pcm-dark": "dark"}

# The version the installed package must have: the placeholder that is committed,
# or the one that tools/release/pygments-wheel.sh stamps into a wheel.
VERSION = os.environ.get("PYGMENTS_PCM_VERSION", "0.0.0")

FILE_NAMES = ["setup.para", "setup_pcm.txt"]
PROSE = ["If the plan is ready, start it.", "Dear colleague,\nthe plan is ready.\n"]


def pygmentize(*arguments):
    """Runs the pygmentize command of the environment the tests run in."""
    command = shutil.which("pygmentize", path=str(Path(sys.executable).parent))
    result = subprocess.run([command, *arguments], stdout=subprocess.PIPE, check=True)
    return result.stdout.decode("utf-8")


class Lookup(unittest.TestCase):
    def test_the_command_line_finds_the_alias_and_both_file_names(self):
        with tempfile.TemporaryDirectory() as folder:
            for file_name in FILE_NAMES:
                path = Path(folder, file_name)
                path.write_bytes(b'// setup\r\nwidth = 5\r\nname = "Bore"\r\n')
                want = pygmentize("-l", "pcm", "-f", "html", str(path))
                self.assertIn('<span class="c1">// setup</span>', want)
                with self.subTest(file_name):
                    self.assertEqual(pygmentize("-f", "html", str(path)), want)

    def test_a_file_name_is_enough_without_the_text(self):
        for file_name in FILE_NAMES:
            with self.subTest(file_name):
                self.assertEqual(find_lexer_class_for_filename(file_name).name, "PCM")

    def test_a_file_name_is_found_with_the_text_of_any_sample(self):
        for sample in read_samples():
            for file_name in FILE_NAMES:
                with self.subTest(sample=sample.name, file_name=file_name):
                    self.assertEqual(find_lexer_class_for_filename(file_name, sample.text).name, "PCM")

    def test_other_text_files_and_prose_are_not_taken_for_pcm(self):
        self.assertEqual(find_lexer_class_for_filename("notes.txt", "width = 5\n").name, "Text only")
        for text in PROSE:
            with self.subTest(text):
                self.assertNotEqual(guess_lexer(text).name, "PCM")

    def test_the_package_has_the_expected_version(self):
        self.assertEqual(version("pygments-pcm"), VERSION)


class CommandLine(unittest.TestCase):
    def test_each_style_colours_a_script(self):
        palette = json.loads((FOLDER.parent / "palette.json").read_text(encoding="utf-8"))["classes"]
        with tempfile.TemporaryDirectory() as folder:
            path = Path(folder, "setup.para")
            path.write_bytes(b"// setup\r\nexecuteCode(1)\r\n")
            for style, colours in OUR_STYLES.items():
                with self.subTest(style):
                    options = f"style={style},noclasses=True"
                    got = pygmentize("-l", "pcm", "-f", "html", "-O", options, str(path)).upper()
                    comment, internal = (palette[name][colours] for name in ("comment", "internal-function"))
                    self.assertIn(f'<SPAN STYLE="COLOR: {comment}">// SETUP</SPAN>', got)
                    self.assertIn(
                        f'<SPAN STYLE="COLOR: {internal}; TEXT-DECORATION: UNDERLINE">EXECUTECODE</SPAN>', got
                    )


class OtherStyles(unittest.TestCase):
    def test_a_style_without_a_rule_shows_an_internal_function_as_a_function(self):
        for name in set(get_all_styles()) - set(OUR_STYLES):
            formatter = HtmlFormatter(style=get_style_by_name(name), noclasses=True, nowrap=True)
            internal, ordinary = (
                highlight(f"{function}(1)", find_lexer_class_for_filename("a.para")(), formatter)
                for function in ("executeCode", "message")
            )
            with self.subTest(name):
                self.assertEqual(internal.replace("executeCode", "message"), ordinary)


if __name__ == "__main__":
    unittest.main()
