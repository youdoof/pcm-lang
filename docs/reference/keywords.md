# Statement words, operators, and built-in values

This page lists the fixed words and symbols of PCM in ZEISS CALYPSO 2021, apart from the [built-in functions](builtins.md). Names a script author chooses, such as parameter names, are not here.

**Documented:** write every word exactly as listed. PCM is case-sensitive (“PCM syntax,” p. 1-60). Exact case is not the same as lower case: `selectCase`, `caseElse` and `endSelect` each hold a capital letter. **Observed in CALYPSO:** an `IF … ENDIF` block did not close and stopped the run, and `SELECTCASE` and `ENDSELECT` each warned and named the listed spelling (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17). The build tolerates some other spellings, which are not part of the vocabulary; [Control flow](control-flow.md) and [Looking up a parameter](parameters.md#looking-up-a-parameter) record them.

## How to read the tables

- **Evidence status** uses the [evidence labels](README.md#evidence-labels). The check is stated once here for all rows: **Observed in CALYPSO** means the word or symbol worked in its listed role in a run on an installed CALYPSO 2021 build, **Compute** on an idle scratch plan, 2026-12-08, or on build 7.2.20, 2026-12-17. **Documented** means the manual gives it and no such run is recorded here.
- **Manual citation** names the section and printed page of the CALYPSO 2021 PCM manual. A dash means the manual does not describe the word.
- **See** links to the page that explains the behavior.
- **The generator reads this page.** `cmd/catalogen` checks every row and builds the VS Code extension's highlighting grammar and completion data, the Notepad++ language and completion files, and the word table of the Pygments lexer, from the tables. A Go test fails when those files are out of date, and another when the tables and the word lists of the parser and linter disagree. Run `make generate` after editing the page.

## Statement words

**Block** is the word that opens the block. A word used in two blocks has one row for each. **Role** is one of these:

- **opens** and **closes**: the first and last line of the block.
- **branches**: starts another branch of the block.
- **inside a header**: stands within the line that opens the block or a branch of it.
- **stands alone**: belongs to no block.

| Word | Block | Role | Description | Manual citation | Evidence status | See |
| --- | --- | --- | --- | --- | --- | --- |
| `if` | `if` | opens | Runs lines only when a condition is true. | “PCM functions: Conditions/Loops” (p. 1-126) | Observed in CALYPSO | [Branch with `if`](control-flow.md#branch-with-if) |
| `then` | `if` | inside a header | Ends the condition. | “PCM functions: Conditions/Loops” (p. 1-126) | Observed in CALYPSO | [Branch with `if`](control-flow.md#branch-with-if) |
| `else` | `if` | branches | Starts the lines that run when the condition is false. | “PCM functions: Conditions/Loops” (p. 1-126) | Observed in CALYPSO | [Branch with `if`](control-flow.md#branch-with-if) |
| `endif` | `if` | closes | Ends the `if` block. | “PCM functions: Conditions/Loops” (p. 1-126) | Observed in CALYPSO | [Branch with `if`](control-flow.md#branch-with-if) |
| `for` | `for` | opens | Starts a counted loop. | “PCM functions: Conditions/Loops” (p. 1-125) | Observed in CALYPSO | [Count with `for`](control-flow.md#count-with-for) |
| `to` | `for` | inside a header | Stands before the end value. | “PCM functions: Conditions/Loops” (p. 1-125) | Observed in CALYPSO | [Count with `for`](control-flow.md#count-with-for) |
| `step` | `for` | inside a header | Stands before the increment, which is 1 when left out. | “PCM functions: Conditions/Loops” (pp. 1-125–1-126) | Observed in CALYPSO | [Count with `for`](control-flow.md#count-with-for) |
| `next` | `for` | closes | Ends the loop body and names the loop's index. | “PCM functions: Conditions/Loops” (p. 1-125) | Observed in CALYPSO | [Count with `for`](control-flow.md#count-with-for) |
| `repeat` | `repeat` | opens | Starts a loop that runs at least once. | “PCM functions: Conditions/Loops” (p. 1-127) | Observed in CALYPSO | [Run at least once with `repeat`](control-flow.md#run-at-least-once-with-repeat) |
| `until` | `repeat` | closes | Ends the loop body and gives the condition that stops the loop. | “PCM functions: Conditions/Loops” (p. 1-127) | Observed in CALYPSO | [Run at least once with `repeat`](control-flow.md#run-at-least-once-with-repeat) |
| `selectCase` | `selectCase` | opens | Gives the value to compare with each `case`. | “PCM functions: Conditions/Loops” (p. 1-128) | Observed in CALYPSO | [Select a case with `selectCase`](control-flow.md#select-a-case-with-selectcase) |
| `case` | `selectCase` | branches | Starts the lines that run when one of its matches fits. | “PCM functions: Conditions/Loops” (p. 1-128) | Observed in CALYPSO | [Select a case with `selectCase`](control-flow.md#select-a-case-with-selectcase) |
| `to` | `selectCase` | inside a header | Joins the lower and upper end of a `case` range. | “PCM functions: Conditions/Loops” (p. 1-128) | Documented | [Select a case with `selectCase`](control-flow.md#select-a-case-with-selectcase) |
| `is` | `selectCase` | inside a header | Starts a comparison in a `case` match. | “PCM functions: Conditions/Loops” (p. 1-128) | Observed in CALYPSO | [Select a case with `selectCase`](control-flow.md#select-a-case-with-selectcase) |
| `caseElse` | `selectCase` | branches | Starts the lines that run when no `case` fits. | “PCM functions: Conditions/Loops” (p. 1-128) | Observed in CALYPSO | [Select a case with `selectCase`](control-flow.md#select-a-case-with-selectcase) |
| `endSelect` | `selectCase` | closes | Ends the `selectCase` block. | “PCM functions: Conditions/Loops” (p. 1-128) | Observed in CALYPSO | [Select a case with `selectCase`](control-flow.md#select-a-case-with-selectcase) |
| `goto` | — | stands alone | Jumps to a label. | — | Observed in CALYPSO | [Jump with `goto`](control-flow.md#jump-with-goto) |

**Documented:** to test another condition, nest an `if` inside `else` (“PCM functions: Conditions/Loops,” pp. 1-126–1-127). `elseif` is not a documented form, so it has no row; see the linter's [`elseif` check](../lint.md#elseif-line-error).

## Operators

| Operator | Group | Description | Manual citation | Evidence status | See |
| --- | --- | --- | --- | --- | --- |
| `=` | Assignment | Stores the value on its right under the name on its left. | “PCM syntax” (p. 1-60) | Observed in CALYPSO | [Assigning a value](parameters.md#assigning-a-value) |
| `+` | Arithmetic | Sum. | “Arithmetic and comparative operators in PCM” (p. 1-61) | Observed in CALYPSO | [Operator precedence](expressions.md#operator-precedence-and-parentheses) |
| `-` | Arithmetic | Difference. | “Arithmetic and comparative operators in PCM” (p. 1-61) | Documented | [Operator precedence](expressions.md#operator-precedence-and-parentheses) |
| `*` | Arithmetic | Product. | “Arithmetic and comparative operators in PCM” (p. 1-61) | Observed in CALYPSO | [Operator precedence](expressions.md#operator-precedence-and-parentheses) |
| `/` | Arithmetic | Quotient. | “Arithmetic and comparative operators in PCM” (p. 1-61) | Observed in CALYPSO | [Operator precedence](expressions.md#operator-precedence-and-parentheses) |
| `**` | Arithmetic | Power. | “Arithmetic and comparative operators in PCM” (p. 1-61) | Observed in CALYPSO | [Operator precedence](expressions.md#operator-precedence-and-parentheses) |
| `==` | Comparison | True when both sides are equal. | “Arithmetic and comparative operators in PCM” (p. 1-61) | Observed in CALYPSO | [Operator precedence](expressions.md#operator-precedence-and-parentheses) |
| `<>` | Comparison | True when the sides differ. | “Arithmetic and comparative operators in PCM” (p. 1-61) | Documented | [Operator precedence](expressions.md#operator-precedence-and-parentheses) |
| `<` | Comparison | True when the left side is smaller. | “Arithmetic and comparative operators in PCM” (p. 1-61) | Observed in CALYPSO | [Operator precedence](expressions.md#operator-precedence-and-parentheses) |
| `>` | Comparison | True when the left side is larger. | “Arithmetic and comparative operators in PCM” (p. 1-61) | Observed in CALYPSO | [Operator precedence](expressions.md#operator-precedence-and-parentheses) |
| `<=` | Comparison | True when the left side is smaller or equal. | “Arithmetic and comparative operators in PCM” (p. 1-61) | Documented | [Operator precedence](expressions.md#operator-precedence-and-parentheses) |
| `>=` | Comparison | True when the left side is larger or equal. | “Arithmetic and comparative operators in PCM” (p. 1-61) | Observed in CALYPSO | [Operator precedence](expressions.md#operator-precedence-and-parentheses) |
| `and` | Logical | True when both sides are true. | “Logical operators” (p. 1-62) | Observed in CALYPSO | [Operator precedence](expressions.md#operator-precedence-and-parentheses) |
| `or` | Logical | True when at least one side is true. | “Logical operators” (p. 1-63) | Observed in CALYPSO | [Operator precedence](expressions.md#operator-precedence-and-parentheses) |
| `not` | Logical | Turns true into false and false into true. | “Logical operators” (p. 1-63) | Observed in CALYPSO | [Operator precedence](expressions.md#operator-precedence-and-parentheses) |

`and`, `or` and `not` also have rows on the [built-in functions page](builtins.md), which records what the build's function tables hold. They are operators, not functions.

## Built-in values

| Value | Kind | Description | Manual citation | Evidence status | See |
| --- | --- | --- | --- | --- | --- |
| `true` | Boolean | The truth value true. | “What are variables and parameters in PCM?” (p. 1-11) | Observed in CALYPSO | [Literals and built-in values](core-syntax.md#literals-and-built-in-values) |
| `false` | Boolean | The truth value false. | “Variables in PCM” (p. 1-60) | Observed in CALYPSO | [Literals and built-in values](core-syntax.md#literals-and-built-in-values) |
| `pi` | Number | The number π. | — | Observed in CALYPSO | [Looking up a parameter](parameters.md#looking-up-a-parameter) |

**Documented:** the manual's table of value formats prints `True` (p. 1-11), while its assignment examples write `true` (p. 1-11) and `false` (p. 1-60). This page lists the spelling of the examples.
