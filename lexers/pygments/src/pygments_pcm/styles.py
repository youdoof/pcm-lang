"""The styles pcm-light and pcm-dark, in the colours of tools/highlight/palette.json."""

from pygments.style import Style
from pygments.token import (
    Comment,
    Keyword,
    Name,
    Number,
    Operator,
    String,
    Token,
    _TokenType,
)

from pygments_pcm import _colours

__all__ = ["PcmDarkStyle", "PcmLightStyle"]


def _rules(colours: dict[str, str]) -> dict[_TokenType, str]:
    """Returns the rule of each token type the lexer gives, from those of the classes.

    A type without a rule takes that of its parent, so each one has its own.
    """
    return {
        Token: colours["plain"],
        Number: colours["number"],
        Comment: colours["comment"],
        String: colours["string"],
        Keyword.Loop: colours["loop-keyword"],
        Keyword.Condition: colours["condition-keyword"],
        Keyword.Constant: colours["built-in-value"],
        Operator: colours["operator"],
        Operator.Word: colours["word-operator"],
        Name.Builtin: colours["built-in-function"],
        Name.Builtin.Undocumented: colours["undocumented-function"],
        Name.Variable: colours["parameter"],
        Name.Label: colours["jump-label"],
        Name.Attribute: colours["attribute"],
    }


class PcmLightStyle(Style):
    """For PCM on a white background.

    The colours are based on those of the CALYPSO PCM editor. This is not an
    official ZEISS product.
    """

    name = "pcm-light"
    background_color = _colours.LIGHT_BACKGROUND
    styles = _rules(_colours.LIGHT)


class PcmDarkStyle(Style):
    """For PCM on a dark background.

    The colours are based on those of the CALYPSO PCM editor. This is not an
    official ZEISS product.
    """

    name = "pcm-dark"
    background_color = _colours.DARK_BACKGROUND
    styles = _rules(_colours.DARK)
