"""Reads the shared highlighting samples and compares a highlighter with them.

tools/highlight/README.md describes the files.
"""

from __future__ import annotations

from pathlib import Path
from typing import NamedTuple

FOLDER = Path(__file__).resolve().parents[3] / "tools" / "highlight" / "samples"


class Token(NamedTuple):
    line: int
    column: int
    text: str
    class_name: str
    optional: bool


class Sample(NamedTuple):
    name: str
    text: str  # with its CR LF line ends
    tokens: list[Token]

    @property
    def lines(self) -> list[str]:
        return self.text.split("\r\n")[:-1]


class Shortfall(NamedTuple):
    """A place where the lexer cannot follow a list, and the class it gives there."""

    sample: str
    line: int
    column: int
    got: str


def read_samples() -> list[Sample]:
    """Returns every sample. Go tests check the form of the files."""
    return [
        Sample(
            path.stem,
            path.read_bytes().decode("utf-8"),
            parse_tokens(path.with_suffix(".tokens").read_bytes().decode("utf-8")),
        )
        for path in sorted(FOLDER.glob("*.pcm"))
    ]


def parse_tokens(rows: str) -> list[Token]:
    tokens = []
    for row in rows.split("\n"):
        if row and not row.startswith("#"):
            line, column, text, class_name, *optional = row.split("\t")
            tokens.append(Token(int(line), int(column), text, class_name, optional == ["optional"]))
    return tokens


def compare_classes(sample: Sample, classes: list[list[str]], shortfalls: list[Shortfall]) -> list[str]:
    """Returns one message for each difference between a highlighter and a list.

    `classes` holds the class of each character of each line. White space that
    no token covers may have any class. A listed shortfall passes, and one that
    no longer happens is a difference too.
    """
    expected: list[list[tuple[str, ...]]] = [[("plain",)] * len(line) for line in sample.lines]
    for token in sample.tokens:
        want: tuple[str, ...] = (token.class_name, "parameter") if token.optional else (token.class_name,)
        start = token.column - 1
        expected[token.line - 1][start : start + len(token.text)] = [want] * len(token.text)
    unseen = [s for s in shortfalls if s.sample == sample.name]
    differences = []
    for i, line in enumerate(sample.lines):
        if len(classes[i]) != len(line):
            differences.append(f"{sample.name}:{i + 1}: {len(classes[i])} classes for {len(line)} characters")
            continue
        for j, character in enumerate(line):
            want, got = expected[i][j], classes[i][j]
            if got in want or (want == ("plain",) and character.isspace()):
                continue
            shortfall = Shortfall(sample.name, i + 1, j + 1, got)
            if shortfall in unseen:
                unseen.remove(shortfall)
                continue
            differences.append(f"{sample.name}:{i + 1}:{j + 1}: {character!r} is {got}, want {' or '.join(want)}")
    for s in unseen:
        differences.append(f"{s.sample}:{s.line}:{s.column}: the listed shortfall to {s.got} no longer happens")
    return differences
