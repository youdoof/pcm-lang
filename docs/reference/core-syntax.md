# Core syntax

## Comments and whitespace

**Documented:** Start a comment with `//`. Put it on its own line or after code; everything from `//` to the end of that line is ignored. See the CALYPSO 2021 PCM manual, “PCM syntax” (p. 1-60).

When running a script, CALYPSO skips empty, blank, and comment-only lines and trims leading and trailing spaces on the other lines. Use one simple statement per line. The first `//` starts a comment even inside double quotes: `label = "A//B"` loses the closing quote along with the rest of the line. Ordinary spaces inside a quoted string are part of the value.

Spaces around `=` and around simple arithmetic operators work in script assignments such as `probe_offset = 7 + 2`. The CALYPSO 2021 PCM manual, “PCM syntax” (p. 1-60), broadly disallows blanks in names and formulas, but the same manual shows spaced assignments in “Variables in PCM” (p. 1-60). Keep names together and keep operators like `<=` intact. The spaced assignment in the [core syntax example](../../examples/core-syntax.md) has not been checked on an installed 2021 build.

## Names

**Documented:** A parameter name cannot start with a digit, and names are case-sensitive. The naming rule excludes spaces, even though some manual examples contain them. For new names, start with a letter and stick to letters, digits, and underscores, as in `offset`, `Offset2`, and `probe_offset`. See the CALYPSO 2021 PCM manual, “What are variables and parameters in PCM?” (p. 1-10) and “PCM syntax” (p. 1-60).

A name must be referenced with the same capitalization used to define it. In a PCM editor script in a scratch measurement plan, assignments such as `2offset = 12` and `probe offset = 12` are rejected as invalid parameter names. **Compute** can show an invalid-name warning; the wording has not been confirmed on an installed build.

## Literals and built-in values

**Documented:** Write values in these forms. See the CALYPSO 2021 PCM manual, “What are variables and parameters in PCM?” (pp. 1-10–1-11) and “PCM syntax” and “Variables in PCM” (p. 1-60).

| Value | Examples | How to write it |
| --- | --- | --- |
| Number | `42`, `2.5`, `-0.125` | Use a period as the decimal separator. |
| String | `"Trial plate"`, `"A7"` | Enclose text in straight double quotes. A bare name such as `A7` refers to a parameter instead. |
| Boolean | `true`, `false` | Use the unquoted built-in values. Quoted `"true"` is text. |

Points, vectors, and lists are values too. Use calls such as `point(1,2,3,0,0,1)`, `vector(1,2,3)`, and `list("A","B")` to construct them.

Double a quote to include it in a string: `"Plate ""A"""` represents `Plate "A"`. `pi` is a built-in numeric value rather than a numeric literal.

### Common literal mistakes

These outcomes apply to standalone expression selections evaluated with PCM editor **Compute** in an idle measurement plan. The exact dialog wording has not been confirmed on an installed 2021 build.

| Input | What to expect | Use instead |
| --- | --- | --- |
| `12,5` | CALYPSO warns about a comma in the number and displays `nil` (no value). | `12.5` |
| `"Trial plate` | CALYPSO warns about the missing closing quote, then displays a string with the last character missing: `Trial plat`. | `"Trial plate"` |

Try the [core syntax example](../../examples/core-syntax.md) to see how a comment, a blank line, spaces, and a quoted string fit into a script.
