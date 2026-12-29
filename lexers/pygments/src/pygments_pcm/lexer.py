"""The PCM lexer. It follows the shared model in tools/highlight/README.md."""

import re
from typing import Any

from pygments.lexer import RegexLexer, bygroups, words
from pygments.token import (
    Comment,
    Keyword,
    Name,
    Number,
    Operator,
    String,
    Text,
    Whitespace,
)

from pygments_pcm import _words

__all__ = ["PcmLexer"]

# The characters of a name, as pcm-lint reads them: every character outside
# ASCII belongs to one.
_NAME_START = r"[A-Za-z_\x80-\U0010ffff]"
_NAME_CHAR = r"[0-9A-Za-z_\x80-\U0010ffff]"
_NAME = _NAME_START + _NAME_CHAR + "*"
_NAME_END = f"(?!{_NAME_CHAR})"

# Words that keep their class where a jump label could stand.
_RESERVED = "|".join(_words.LOOP_KEYWORDS + _words.CONDITION_KEYWORDS + _words.WORD_OPERATORS + _words.BUILT_IN_VALUES)
_LABEL = f"(?!(?:{_RESERVED}){_NAME_END})({_NAME})"

# A line that could be PCM: a comment, an assignment, a call or a label, or a
# keyword line of a form that prose does not have. Prose starts with "if" too,
# and a line of it can be "repeat", so these do not count by themselves. Every
# block still has a line that counts, or a body.
_LINE_END = r"[ \t]*(?://|$)"
_COMPARISON = r"[ \t]+[^\s=<>]+[ \t]*[=<>]"
_STATEMENT = re.compile(
    rf"[ \t]*(?://|{_NAME}(?:[ \t]*=|[(\[]|\.{_NAME_START}|:[ \t]*$)"
    rf"|(?:else|endif|caseElse|endSelect|goto[ \t]+{_NAME}){_LINE_END}"
    rf"|if{_COMPARISON}.*[ \t)]then{_LINE_END}"
    rf"|until{_COMPARISON}"
    rf"|for[ \t]+{_NAME}[ \t]*=.*[ \t)]to[ \t(])"
)

# Pygments' plain text lexer also claims a name ending in _pcm.txt, with a
# priority of 0.01, so ours must be higher.
_PRIORITY = 0.02


def _analyse_text(text: str) -> float:
    """Beats the plain text lexer when a quarter of the lines could be PCM.

    Pygments asks this for a file name that both lexers claim, but also when
    it guesses the language of any text. So the answer stays below that of a
    lexer that knows its language, and is 0 for prose.
    """
    lines = [line for line in text.splitlines() if line.strip()]
    statements = sum(1 for line in lines if _STATEMENT.match(line))
    return _PRIORITY if lines and 4 * statements >= len(lines) else 0


class PcmLexer(RegexLexer):
    """For PCM, the scripting language of ZEISS CALYPSO measurement plans.

    Words count only in their documented spelling, and a function name only
    directly before a parenthesis. Undocumented functions, which CALYPSO knows
    but its manual does not document, are ``Name.Builtin.Undocumented``: a style
    with no rule for that type shows them as ordinary functions.
    """

    name = "PCM"
    url = "https://github.com/youdoof/pcm-lang"
    aliases = ["pcm"]
    filenames = ["*.para", "*_pcm.txt"]

    priority = _PRIORITY

    flags = re.MULTILINE

    # At one position the first rule that matches wins. Every name and number is
    # matched whole, so no rule starts in the middle of one.
    tokens = {
        "root": [
            (r"//[^\r\n]*", Comment.Single),
            # A string ends at a comment, and at the line end when unclosed.
            (r'"(?:[^"/\r\n]|""|/(?!/))*"?', String),
            (words(_words.ATTRIBUTES, prefix=r"(?<=\.)", suffix=_NAME_END), Name.Attribute),
            (rf"(?<=\.){_NAME}", Text),
            (rf"[0-9]+(?:\.[0-9]*)?(?!\.|{_NAME_CHAR})", Number),
            # A name that starts with a digit.
            (rf"[0-9](?:\.|{_NAME_CHAR})*", Text),
            (rf"^([ \t]*){_LABEL}(?=:[ \t]*(?://|[\r\n]|\Z))", bygroups(Whitespace, Name.Label)),
            (rf"(goto)([ \t]+){_LABEL}", bygroups(Keyword.Condition, Whitespace, Name.Label)),
            (words(_words.LOOP_KEYWORDS, suffix=_NAME_END), Keyword.Loop),
            (words(_words.CONDITION_KEYWORDS, suffix=_NAME_END), Keyword.Condition),
            (words(_words.WORD_OPERATORS, suffix=_NAME_END), Operator.Word),
            (words(_words.BUILT_IN_VALUES, suffix=_NAME_END), Keyword.Constant),
            (words(_words.BUILT_IN_FUNCTIONS, suffix=r"(?=\()"), Name.Builtin),
            (words(_words.UNDOCUMENTED_FUNCTIONS, suffix=r"(?=\()"), Name.Builtin.Undocumented),
            (_NAME, Name.Variable),
            (words(_words.OPERATORS), Operator),
            (r"\n", Whitespace),
            (r"[ \t\r\f\v]+", Whitespace),
            (r".", Text),
        ],
    }

    # Pygments calls this without a lexer. On Python 3.9 it cannot call a
    # staticmethod from a class body, and would hide the error, so this is a
    # plain function. Any, because a type checker takes it for a method.
    analyse_text: Any = _analyse_text
