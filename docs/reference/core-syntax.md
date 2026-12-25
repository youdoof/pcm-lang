# Core syntax

## Comments and whitespace

**Documented:** Start a comment with `//`. Put it on its own line or after code; everything from `//` to the end of that line is ignored. See the CALYPSO 2021 PCM manual, “PCM syntax” (p. 1-60).

**Observed in CALYPSO:** a script skipped empty lines, a line of only spaces and tabs, and comment-only lines. Spaces and tabs at the start of a line changed nothing in nested `for`, `if` and `selectCase` blocks, and neither did spaces and tabs at the end of an assignment, an `if` line and an `endif` line (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-23). That the same holds for every other statement is unverified (not verified on an installed 2021 build). Use one simple statement per line. The manual's rule that `//` starts a comment states no exception for quotes, so the reference treats the first `//` as a comment even inside double quotes: `label = "A//B"` loses the rest of the line. **Observed in CALYPSO:** that assignment warned `Second exclamation mark missed at: A`, the build's wording for a missing closing quote, and `label` held empty text: the cut left the unclosed literal `"A`, and an unclosed literal loses its last character, as `"Trial plate` gave `Trial plat` (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17). Ordinary spaces inside a quoted string are part of the value (not verified on an installed 2021 build).

**Documented:** the manual says blanks are not permitted in names and formulas (“PCM syntax,” p. 1-60). It then shows spaced assignments in “Variables in PCM” (p. 1-60) — an internal contradiction in the manual itself. Keep names together and keep operators like `<=` intact.

Put a space on each side of the assignment `=`, and on each side of an arithmetic or comparison operator between two operands, as in `probe_offset = 7 + 2`. This is for readability; CALYPSO does not require it. **Observed in CALYPSO:** assignments and expressions written with these spaces gave the same results as the same ones written without them (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-23).

In a few places a space changes the result, so leave it out there. **Observed in CALYPSO:** each of these gave a different result with the spaces than without them (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-23):

| With the spaces | What happened | Write instead |
| --- | --- | --- |
| `case n + 1` | The case did not match a value equal to `n + 1`. | `case n+1` |
| `for i = -1 to 1` | The loop never ran. | `for i=-1 to 1` |
| `( 1e-5 )` | The value was `-4`. | `(1e-5)` |

The formatter guide has the full list, under [What it never touches](../fmt.md#what-it-never-touches).

## Names

**Documented:** A parameter name cannot start with a digit, and names are case-sensitive. The naming rule excludes spaces, even though some manual examples contain them. For new names, start with a letter and stick to letters, digits, and underscores, as in `offset`, `Offset2`, and `probe_offset`. See the CALYPSO 2021 PCM manual, “What are variables and parameters in PCM?” (p. 1-10) and “PCM syntax” (p. 1-60).

A name must be referenced with the same capitalization used to define it. The manual's naming rule excludes spaces and a leading digit, so `2offset = 12` and `probe offset = 12` are not valid parameter names. **Observed in CALYPSO:** an assignment to a target that is not one valid parameter name — digit-leading with a space, as in `5 rate=rate*10` — warned on every execution of the statement, showed the evaluated right-hand value beside the rejected name, and assigned nothing, so a later read of that target warned that the parameter was undefined and returned the fallback value `9999` (checked on CALYPSO 2021 with **Compute** on an idle scratch plan, 2026-12-08). Whether the two forms above draw the same warning is unverified (not verified on an installed 2021 build). See [Common mistakes](parameters.md#common-mistakes) for the per-case diagnostics.

## Literals and built-in values

**Documented:** Write values in these forms. See the CALYPSO 2021 PCM manual, “What are variables and parameters in PCM?” (pp. 1-10–1-11) and “PCM syntax” and “Variables in PCM” (p. 1-60).

| Value | Examples | How to write it |
| --- | --- | --- |
| Number | `42`, `2.5`, `-0.125` | Use a period as the decimal separator. |
| String | `"Trial plate"`, `"A7"` | Enclose text in straight double quotes. A bare name such as `A7` refers to a parameter instead. |
| Boolean | `true`, `false` | Use the unquoted built-in values. Quoted `"true"` is text. |

**Documented:** Points, vectors, and lists are values too. Construct them with calls such as `point(1,2,3,0,0,1)`, `vector(1,2,3)`, and `list("A","B")`. See the CALYPSO 2021 PCM manual, “Generating functions” (pp. 1-64–1-65) and “PCM functions: Input and output” (`list`, p. 1-70).

**Observed in CALYPSO:** doubling a quote includes it in a string — `"Plate ""A"""` represents `Plate "A"`. A literal with doubled quotes around an inner word reached the script's value with the inner quotes intact (checked on CALYPSO 2021 with **Compute** on an idle scratch plan, 2026-12-08).

**Observed in CALYPSO:** `pi` is a built-in value too: a read of `pi` gave the number π (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17). An ordinary parameter of the same name takes its place; see [Looking up a parameter](parameters.md#looking-up-a-parameter). [Built-in values](keywords.md#built-in-values) lists all three.

### Common literal mistakes

These outcomes apply to standalone expression selections evaluated with PCM editor **Compute** in an idle measurement plan, and every outcome in the table is unverified (not verified on an installed 2021 build); the exact dialog wording is likewise unconfirmed.

| Input | What to expect | Use instead |
| --- | --- | --- |
| `12,5` | CALYPSO warns about a comma in the number and displays `nil` (no value). | `12.5` |
| `"Trial plate` | CALYPSO warns about the missing closing quote, then displays a string with the last character missing: `Trial plat`. | `"Trial plate"` |

**Observed in CALYPSO:** a line carrying an odd number of double quotes — a stray quote inside a larger expression — drew a warning dialog that located the problem at the end of the line, and the script continued past the line (checked on CALYPSO 2021 with **Compute** on an idle scratch plan, 2026-12-08). The unclosed-literal row above — its warning text and the missing last character — stays unverified (not verified on an installed 2021 build); the observation did not test a literal left unclosed at the end of a line.

**Observed in CALYPSO:** two literal mistakes, each assigned to a name and read back on a later line (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17). An assignment of `12,5` warned `The number 12,5 contains a comma instead of a decimal point` and left its target undefined: the later read warned that the parameter is not defined and returned `9999`, not empty text. An assignment of a lone opening quote, `name = "`, warned that the closing quote is missing at the end of the line, then raised an internal error, and the target read `9999` with no undefined-name warning. The comma row above describes a standalone selection, which that run did not test.

Try the [core syntax example](../../examples/core-syntax.md) to see how a comment, a blank line, spaces, an indented block, and a quoted string fit into a script.
