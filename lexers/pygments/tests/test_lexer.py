"""Checks the lexer of the installed package against the shared samples."""

import unittest

from pygments.lexers import get_lexer_by_name
from pygments.token import (
    Comment,
    Error,
    Keyword,
    Name,
    Number,
    Operator,
    String,
    Text,
    Whitespace,
)

from samples import Shortfall, compare_classes, read_samples

# The Pygments token type of each class of the shared highlighting model.
CLASS_OF_TYPE = {
    Text: "plain",
    Whitespace: "plain",
    Number: "number",
    Comment.Single: "comment",
    String: "string",
    Keyword.Loop: "loop-keyword",
    Keyword.Condition: "condition-keyword",
    Keyword.Constant: "built-in-value",
    Operator.Word: "word-operator",
    Operator: "operator",
    Name.Builtin: "built-in-function",
    Name.Builtin.Undocumented: "undocumented-function",
    Name.Variable: "parameter",
    Name.Label: "jump-label",
    Name.Attribute: "attribute",
}

# The places where the lexer cannot follow the shared samples.
SHORTFALLS: list[Shortfall] = []


# Rules the shared samples leave to each highlighter.
LINES = [
    ("a letter outside ASCII belongs to the name", "fürØ = forØ", ["fürØ parameter", "= operator", "forØ parameter"]),
    ("an indented label with a comment", "  packDone: // ok", ["packDone jump-label", "// ok comment"]),
    ("a keyword is no label", "else:", ["else condition-keyword"]),
    ("a keyword after goto is no label", "goto next", ["goto condition-keyword", "next loop-keyword"]),
    ("goto inside a longer name", "gotoEnd = 1", ["gotoEnd parameter", "= operator", "1 number"]),
    ("a number with two dots is plain", "a = 1.2.3", ["a parameter", "= operator"]),
    ("an unclosed string that ends in a doubled quote", 'a = "b""', ["a parameter", "= operator", '"b"" string']),
    ("a character PCM does not use is plain", "a ? 1", ["a parameter", "1 number"]),
]


def classes_of(text: str) -> list[list[str]]:
    """Returns the class of each character of each line."""
    lines: list[list[str]] = [[]]
    for _, token_type, value in get_lexer_by_name("pcm").get_tokens_unprocessed(text):
        for character in value:
            if character == "\n":
                lines.append([])
            elif character != "\r":
                lines[-1].append(CLASS_OF_TYPE.get(token_type, str(token_type)))
    return lines


def coloured(line: str) -> list[str]:
    """Returns the text and class of each stretch of one class, plain text left out."""
    runs: list[list[str]] = []
    for character, name in zip(line, classes_of(line)[0]):
        if runs and runs[-1][1] == name:
            runs[-1][0] += character
        else:
            runs.append([character, name])
    return [f"{text} {name}" for text, name in runs if name != "plain"]


class Samples(unittest.TestCase):
    def test_the_lexer_follows_every_sample(self) -> None:
        for sample in read_samples():
            with self.subTest(sample.name):
                self.assertEqual(compare_classes(sample, classes_of(sample.text), SHORTFALLS), [])

    def test_the_tokens_joined_equal_the_input(self) -> None:
        lexer = get_lexer_by_name("pcm")
        for sample in read_samples():
            with self.subTest(sample.name):
                tokens = lexer.get_tokens_unprocessed(sample.text)
                self.assertEqual("".join(value for _, _, value in tokens), sample.text)

    def test_no_sample_gives_an_error_token(self) -> None:
        lexer = get_lexer_by_name("pcm")
        for sample in read_samples():
            with self.subTest(sample.name):
                self.assertNotIn(Error, [token_type for token_type, _ in lexer.get_tokens(sample.text)])


class Lines(unittest.TestCase):
    def test_rules_the_samples_leave_open(self) -> None:
        for name, line, want in LINES:
            with self.subTest(name):
                self.assertEqual(coloured(line), want)

    def test_an_open_string_does_not_reach_the_next_line(self) -> None:
        self.assertEqual(classes_of('a = "open\nb')[1], ["parameter"])


if __name__ == "__main__":
    unittest.main()
