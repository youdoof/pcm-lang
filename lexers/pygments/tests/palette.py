"""The shared palette, and the styles of this package that follow it."""

import json

from samples import FOLDER

PALETTE = json.loads((FOLDER.parent / "palette.json").read_text(encoding="utf-8"))

# Each style, and the set of palette.json it follows.
STYLES = {"pcm-light": "light", "pcm-dark": "dark"}
