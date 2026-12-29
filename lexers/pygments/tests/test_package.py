"""Checks that Pygments finds the installed lexer and styles, and what it does with them."""

from __future__ import annotations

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
from pygments.lexers import find_lexer_class_for_filename, get_lexer_by_name, guess_lexer
from pygments.styles import get_all_styles, get_style_by_name

from palette import PALETTE, STYLES
from samples import read_samples

# The version the installed package must have: the placeholder that is committed,
# or the one that tools/release/pygments-wheel.sh stamps into a wheel.
VERSION = os.environ.get("PYGMENTS_PCM_VERSION", "0.0.0")

FILE_NAMES = ["setup.para", "setup_pcm.txt"]
PROSE = ["If the plan is ready, start it.", "Dear colleague,\nthe plan is ready.\n"]

# Each is a statement that prose does not hold, on a line of its own.
KEYWORD_LINES = [
    "if a == 1 then",
    "  if (a <> 1) and b then // comment",
    "else",
    "endif",
    "\tendif // comment",
    "for i = 1 to 3",
    "for row=1 to total step 2",
    "until steps >= 4",
    "caseElse",
    "endSelect",
    "goto packDone",
]

# Lines that start like a statement, or hold its words, and are none.
PROSE_LINES = [
    "if the plan is ready then",
    "if so then",
    "if the width is > 5 then",
    "if you see a value > 5, then stop the run",
    "else you have to start again",
    "endif closes the block.",
    "for the first part, go to the table",
    "for i in 1 to 3",
    "next week",
    "repeat",
    "until the probe has cooled down",
    "case closed",
    "goto packDone is a jump",
    "IF a == 1 THEN",
    "ENDIF",
    "endselect",
]


def lexer_name(file_name: str, text: str | None = None) -> str | None:
    """Returns the name of the lexer Pygments picks for a file, or None."""
    found = find_lexer_class_for_filename(file_name, text)
    return found.name if found else None


def pygmentize(*arguments: str) -> str:
    """Runs the pygmentize command of the environment the tests run in."""
    command = shutil.which("pygmentize", path=str(Path(sys.executable).parent))
    assert command, "pygmentize is not installed"
    result = subprocess.run([command, *arguments], stdout=subprocess.PIPE, check=True)
    return result.stdout.decode("utf-8")


class Lookup(unittest.TestCase):
    def test_the_command_line_finds_the_alias_and_both_file_names(self) -> None:
        with tempfile.TemporaryDirectory() as folder:
            for file_name in FILE_NAMES:
                path = Path(folder, file_name)
                path.write_bytes(b'// setup\r\nwidth = 5\r\nname = "Bore"\r\n')
                want = pygmentize("-l", "pcm", "-f", "html", str(path))
                self.assertIn('<span class="c1">// setup</span>', want)
                with self.subTest(file_name):
                    self.assertEqual(pygmentize("-f", "html", str(path)), want)

    def test_a_file_name_is_enough_without_the_text(self) -> None:
        for file_name in FILE_NAMES:
            with self.subTest(file_name):
                self.assertEqual(lexer_name(file_name), "PCM")

    def test_a_file_name_is_found_with_the_text_of_any_sample(self) -> None:
        for sample in read_samples():
            for file_name in FILE_NAMES:
                with self.subTest(sample=sample.name, file_name=file_name):
                    self.assertEqual(lexer_name(file_name, sample.text), "PCM")

    def test_a_script_of_mostly_keyword_lines_is_found(self) -> None:
        script = "if ready then\r\n  repeat\r\n    if a then\r\n    endif\r\n  until done\r\nendif\r\n"
        self.assertEqual(lexer_name("setup_pcm.txt", script), "PCM")

    def test_one_keyword_line_in_four_is_enough(self) -> None:
        for line in KEYWORD_LINES:
            with self.subTest(line):
                text = f"{line}\n\nDear colleague,\nthe plan is ready.\nGoodbye\n"
                self.assertEqual(lexer_name("setup_pcm.txt", text), "PCM")
                self.assertEqual(lexer_name("setup_pcm.txt", text + "Ann\n"), "Text only")

    def test_prose_with_the_words_of_a_statement_stays_plain(self) -> None:
        for line in PROSE_LINES:
            with self.subTest(line):
                self.assertEqual(lexer_name("setup_pcm.txt", line + "\n"), "Text only")

    def test_file_names_are_matched_as_written(self) -> None:
        for file_name, want in (("SETUP.PARA", None), ("setup_PCM.txt", "Text only"), ("setup_pcm.TXT", None)):
            with self.subTest(file_name):
                self.assertEqual(lexer_name(file_name, "width = 5\n"), want)

    def test_other_text_files_and_prose_are_not_taken_for_pcm(self) -> None:
        self.assertEqual(lexer_name("notes.txt", "width = 5\n"), "Text only")
        for text in PROSE:
            with self.subTest(text):
                self.assertNotEqual(guess_lexer(text).name, "PCM")

    def test_the_package_has_the_expected_version(self) -> None:
        self.assertEqual(version("pygments-pcm"), VERSION)


class CommandLine(unittest.TestCase):
    def test_each_style_colours_a_script(self) -> None:
        with tempfile.TemporaryDirectory() as folder:
            path = Path(folder, "setup.para")
            path.write_bytes(b"// setup\r\nexecuteCode(1)\r\n")
            for style, colours in STYLES.items():
                with self.subTest(style):
                    options = f"style={style},noclasses=True"
                    got = pygmentize("-l", "pcm", "-f", "html", "-O", options, str(path)).upper()
                    comment, undocumented = (
                        PALETTE["classes"][name][colours] for name in ("comment", "undocumented-function")
                    )
                    self.assertIn(f'<SPAN STYLE="COLOR: {comment}">// SETUP</SPAN>', got)
                    self.assertIn(
                        f'<SPAN STYLE="COLOR: {undocumented}; TEXT-DECORATION: UNDERLINE">EXECUTECODE</SPAN>', got
                    )


class OtherStyles(unittest.TestCase):
    def test_a_style_without_a_rule_shows_an_undocumented_function_as_a_function(self) -> None:
        # Only the styles of this package have a rule for undocumented functions.
        for name in set(get_all_styles()) - set(STYLES):
            formatter = HtmlFormatter(style=get_style_by_name(name), noclasses=True, nowrap=True)
            undocumented, ordinary = (
                highlight(f"{function}(1)", get_lexer_by_name("pcm"), formatter)
                for function in ("executeCode", "message")
            )
            with self.subTest(name):
                self.assertEqual(undocumented.replace("executeCode", "message"), ordinary)


if __name__ == "__main__":
    unittest.main()
