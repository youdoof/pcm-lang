# The PCM grammar document

This is the **Grammar document** of the [PCM Language Reference](reference/README.md): a formal, evidence-labeled description of PCM's syntax — statement forms, token rules, and expression grammar — serving as the contract the PCM linter's parser checks PCM constructs against. The [pipeline decision record](adr/0002-parser-pipeline.md) fixes its role: the Grammar document is written before the parser code that consumes it, and every **Quirk** the grammar records gets an entry with its per-quirk severity decided here — never silently tolerated.

Two kinds of statements live in this document:

- **The parser's contract** — how the linter's parser reads a script: statement classification, header extraction, grouping, and diagnostics. These are **Linter-only** statements, checkable in this repository.
- **CALYPSO behavior** — stated only where it is **Documented** (the manual section and printed page) or **Observed in CALYPSO** (the build and entry point it was checked on). A runtime consequence that neither source supports is not stated here. It stays in the maintainer's local notes until a build run upgrades it; the pending upgrades are tracked so they can be applied to this document mechanically.

## Evidence labels

The labels are the [reference's labels](reference/README.md#evidence-labels), used the same way:

- **Documented** — the cited printed page states the behavior, in ZEISS's *CALYPSO, Option 02: CALYPSO pcm — Operating Instructions*, version 2021. A claim derived from several documented facts is also Documented when the derivation is shown and every input is Documented.
- **Observed in CALYPSO** — checked on the stated 2021 build, with the stated entry point and setup. Every claim carrying this label states its check; the build attribution recorded once in the reference applies here too.
- **Linter-only** — a statement about the linter's parser that is checkable in this repository. It asserts nothing about CALYPSO's runtime behavior.

## Quirk policy and the severity dial

A **Quirk** — behavior where the installed implementation deviates from what a script author would expect — is a defect to report, never a tolerance ([ADR 0002](adr/0002-parser-pipeline.md)). The dial is the [guide's finding kinds](lint.md#how-to-read-a-finding):

- **error** (default) — the shape is broken against a rule this document or the guide states, so it cannot be what the author meant. Errors set the exit status.
- **warning** (default) — a suspicious shape that is legal but usually not what the author meant.
- **warning behind `--extra-warnings`** — the shape can fire on correct scripts, so it ships opt-in. The choice is about noise, never about truth.
- **a recorded silence** — a shape the grammar decides not to report, stated here with its reason. A silence is a dial decision like any other; what the policy forbids is an *omission*, not a decided, recorded boundary.

A quirk whose runtime consequence has no Documented or Observed support still gets its finding: the message states the defect and the fix, per the [error-is-a-defect decision record](adr/0001-error-is-a-defect-not-a-prediction.md), and the guide — not the finding message — carries any outcome.

## Lexical structure

A script is a sequence of physical lines. The parser cuts the comment, trims the line, and classifies what remains; blank and comment-only lines produce no statement (Linter-only).

**Documented:** a comment starts with `//` and runs to the end of the line ("PCM syntax," p. 1-60). The parser cuts at the first `//` on the line; the manual's rule states no exception for a `//` inside a quoted string. A `//` inside a quoted string therefore ends the literal on that line, and the line draws the unterminated-string error ([Quirk 41](#the-quirk-table)).

### Names

**Documented:** a parameter name cannot start with a digit, names contain no blanks, and names are case-sensitive ("What are variables and parameters in PCM?", p. 1-10, and "PCM syntax," p. 1-60). The parser's name rule follows the conservative reading: a name starts with a letter or underscore and continues with letters, digits, and underscores (Linter-only).

### Numbers, strings, and Booleans

**Documented:** numbers are written with a period as the decimal separator — the manual's examples include a signed form, `-0.125` — strings are enclosed in straight double quotes, and the Boolean values are the unquoted `true` and `false`; a quoted `"true"` is text ("What are variables and parameters in PCM?", pp. 1-10–1-11, and "PCM syntax," p. 1-60).

**Observed in CALYPSO:** doubling a quote includes one quote in the string — `"Plate ""A"""` represents `Plate "A"` (checked on CALYPSO 2021 with **Compute** on an idle scratch plan, 2026-12-08; see [Core syntax](reference/core-syntax.md#literals-and-built-in-values)).

The parser's token rules (Linter-only): a number token is a run of digits with at most one fractional point; a leading sign is the unary `-` operator, so `-0.125` lexes as the operator followed by the number. A digit-led run that is not a plain number — letters after the digits, or a second period — lexes as a name, which no valid assignment target can be. An unterminated string literal consumes the rest of the line and draws one diagnostic for the line ([Quirk 28](#the-quirk-table)).

### Operators and logical words

The operator characters are `+ - * / > < =`. The lexer merges adjacent operator characters one step, so `**`, `==`, `<=`, `>=`, and `<>` are single tokens (Linter-only). The merge is not validated: any other adjacent pair, such as `*-` in `2*-3` or `><`, is also one token, and no operator has that spelling ([Quirk 44](#the-quirk-table)). A run of three reads as a pair and then one character, so `2***3` holds `**` and then `*`. Spaced characters are separate tokens, so `3 - -1` holds no pair (Linter-only). The words `and`, `or`, and `not` are recognized as whole words, case-folded, never as a fragment of a longer name (Linter-only).

**Documented:** the manual defines the arithmetic operators and `**` as power ("PCM syntax," p. 1-60, and "Arithmetic and comparative operators in PCM," p. 1-61), the comparison operators with equality written `==` (p. 1-61), and the logical operators `and`, `or`, and `not` ("Logical operators," pp. 1-62–1-63).

### Grouping tokens

**Documented:** the manual's logical-operator examples show parenthesized expressions (pp. 1-62–1-63), and indexed access is written `name[index]` ("Variables in PCM," pp. 1-60–1-61). The parser pairs each line's `(`…`)` and `[`…`]` groups (Linter-only); an unclosed group and a group that closes nothing are both recognizable shapes ([Quirks 29 and 30](#the-quirk-table)). A bracket inside quoted text is part of the string token and never opens or closes a group (Linter-only); a group that balances only because its quoted characters are skipped is reported ([Quirk 46](#the-quirk-table)).

## Statement forms

Every content line is exactly one statement (Linter-only). The parser classifies a line by its first word, case-folded, followed by a space or the end of the line; a line whose first word is none of the keywords below is a command line: an assignment or a bare expression (Linter-only).

### Assignment

`name = expression`, and the indexed form `name[index-expression] = expression`.

**Documented:** in a script, write `name = value`; the first assignment defines the parameter ("What are variables and parameters in PCM?", pp. 1-10–1-11, and "PCM syntax" and "Variables in PCM," p. 1-60). The indexed form sets one element ("Variables in PCM," pp. 1-60–1-61).

The parser's contract (Linter-only): a command line splits at its first `=` character, not at an operator token. The text before it is the target: one name, optionally followed by one bracketed index. The text after it is the value expression. Two shapes follow from the character cut. A line that begins with a comparison, such as `a == b`, splits inside the `==` and reads as an assignment to `a` whose value starts with `=`. A line such as `x >= 1` splits inside the `>=` and leaves `x >` as its target, which is no name. A quoted literal or an opening parenthesis before the first `=` stops the split: the whole line is one expression, so `count(x) = 1` and `a[f(1)] = 2` are not assignments. A sign written against the first `=` belongs to the value: `a =-1` is the assignment `a = -1`, and `a =+1` reads as `a = +1`. A `==`, `>=`, or `<=` in the value, or in a condition, is an ordinary operator. [Quirk 42](#the-quirk-table) reports each shape where the cut differs from the line's spelling.

### Command line

Any content line whose first word is not a keyword must form one expression — typically a call such as `message("ready")` (Linter-only).

### `if`, `else`, `endif`

**Documented:** write `if` and `then` on the opening line, an optional `else` on its own line, and a closing `endif`; to test another condition in the alternative branch, nest a separate `if` inside `else` ("PCM functions: Conditions/Loops," `if_else_endif` and `if_endif`, pp. 1-126–1-127).

The parser's contract (Linter-only): the condition is the header text between `if` and the first `then` on the line — matched as a substring, not a whole word, so a `then` inside a longer name or a quoted string cuts the condition early ([Quirk 4](#the-quirk-table)). A header without `then` is complete, its condition the rest of the line ([Quirk 38](#the-quirk-table)); text after the `then` is reported ([Quirk 39](#the-quirk-table)). `else` and `endif` close the nearest open `if`; a second `else`, an `else` with no open `if`, and an `endif` closing another block kind are each reported ([Quirk 17](#the-quirk-table)); text after an `else` or `endif` that splits or closes its `if` is reported too ([Quirk 49](#the-quirk-table)).

### `for`, `next`

**Documented:** write `for` with an index and start value, `to` with an end value, an optional `step` with an increment, and a closing `next` with the same index name; the manual gives `(end - start + 1) / step` as the loop count (`for_next`, pp. 1-125–1-126).

The parser's contract (Linter-only): the header is `for index = start to end [step increment]`, with the `to` and `step` separators matched as substrings — the split model the [guide](lint.md#notes-what-the-advisory-did-not-check) already documents. The closer is the word `next` followed by the loop's index name.

### `repeat`, `until`

**Documented:** open with `repeat` and close with `until` followed by the condition; the body runs before the condition is tested, so the body runs at least once (`repeat_until`, p. 1-127).

The parser's contract (Linter-only): the block form spans lines, and `until` closes the loop only at the start of a later line. Text after `repeat` on the opening line, an `until` included, is not part of the body, so there is no one-line form: `repeat pieces = 0 until pieces >= 3` opens a loop whose body starts on the next line ([Quirk 40](#the-quirk-table)), and the text after `repeat` is reported ([Quirk 49](#the-quirk-table)).

### `selectCase`, `case`, `caseElse`, `endSelect`

**Documented:** after `selectCase`, put the test expression. Start each `case` with one or more comma-separated matches: exact values, ranges written with `to` from lower to higher, or comparisons written with `is`. Cases are tried in order and only the first match runs; if no case matches, the optional `caseElse` branch runs (`selectCase_endSelect`, pp. 1-128–1-129).

The parser's contract (Linter-only): the test expression is the header text after the word `selectCase`; a case's match list splits at commas outside quoted strings, and a quoted comma draws a warning ([Quirk 51](#the-quirk-table)); a match that starts with a comparison operator and no `is` is an error ([Quirk 50](#the-quirk-table)). Statements inside a selection must sit in a `case` or `caseElse` branch ([Quirk 16](#the-quirk-table)).

### `goto` and labels

The manual does not describe `goto`; the [control-flow reference](reference/control-flow.md#jump-with-goto) describes the forms. The parser's contract (Linter-only): a jump line is `goto` followed by exactly one destination token; a label is a name followed by `:` — the colon is dropped — or a bare number standing alone on the line. Label matching is by exact text. Label-resolution checks are follow-up work the pipeline enables; this document fixes only the forms.

### Function definition blocks

**Documented:** a script can define its own function between `defineFunctionStart(FunctionName)` and `defineFunctionEnd(ReturnValue)` and call it with `executeFunctionNamed(function name)` ("PCM functions: Measurement-specific and measurement plan-specific functions," pp. 1-85–1-87).

The parser reads these lines as ordinary command lines; the lint pass pairs the definition (Linter-only). An opener is a command line whose value calls `defineFunctionStart`, spelled exactly so, and it pairs with the first later command line whose value calls `defineFunctionEnd` on the opener's own statement level or one that encloses it. While a definition is open, a later opener belongs to its body. An opener with no such end is reported ([Quirks 47 and 48](#the-quirk-table)).

## Expressions

### Operands

An operand is one of (Linter-only): a number, string, or Boolean literal; a name; an indexed access `name[expression]`; a dotted attribute chain `name.attribute…`; a parenthesized group; or a call. A quoted string containing a doubled quote is one literal, per the observed escape rule above.

### Calls

**Documented:** put parentheses after the function name and separate arguments with commas; some commands take no arguments — keep the empty parentheses; use each function's documented spelling and signature ("PCM syntax," p. 1-60, and the function sections pp. 1-62–1-66). The name catalog with per-name evidence is the [built-in functions page](reference/builtins.md).

The parser's contract (Linter-only): a call is a name followed by a parenthesized list of expressions separated at outer commas; commas inside nested calls or quoted strings belong to the inner group. A call's name is looked up exactly as written in the catalog generated from the built-in functions page; a name outside it is an error, and so is a catalog name written in another case ([Quirks 52 and 53](#the-quirk-table)).

### Conditions

The condition slots — after `if`, after `until`, and the `selectCase` test — each take one expression.

**Documented:** PCM compares with `<`, `>`, `<>`, `==`, `>=`, and `<=`; equality is `==`, and a single `=` marks assignment, which a condition cannot carry ("Arithmetic and comparative operators in PCM," p. 1-61).

## Operator inventory

| Group | Operators |
| --- | --- |
| Arithmetic | `+` `-` `*` `/` `**` |
| Comparison | `<` `>` `<>` `==` `>=` `<=` |
| Logical binary | `and` `or` |
| Logical prefix | `not` |

**Documented:** the arithmetic operators and `**` (pp. 1-60–1-61), the comparison table (p. 1-61), and the logical operators (pp. 1-62–1-63). The inventory is complete as written: equality is `==` and inequality is `<>` (p. 1-61) — there is no single-`=` comparison and no `!=` — and there is no `mod` operator; the remainder is the `mod(value1,value2)` function ("Other functions," pp. 1-63–1-64).

The parser recognizes exactly this inventory (Linter-only); a token outside it cannot join two operands or negate one.

## Precedence and grouping

**Documented:** PCM multiplies and divides before adding and subtracting ("PCM syntax," p. 1-60, and "Arithmetic and comparative operators in PCM," p. 1-61); `**` means power (p. 1-61); the manual's logical-operator examples show parenthesized expressions and state no precedence for `and` and `or` (pp. 1-62–1-63).

The parser's grouping model — the contract the [guide's grouping checks](lint.md#expressions) assume — is (Linter-only):

1. `not` and unary `-` apply to the operand that follows them.
2. `**` reduces first.
3. `*` and `/` reduce next.
4. `+`, `-`, `<`, `>`, `<>`, `==`, `>=`, `<=`, `and`, and `or` form one flat tier.

Within each tier the model works from left to right, so `2**3**2` groups as `(2**3)**2` and `a or b and c` groups as `(a or b) and c`. Parentheses override the tiers. Only the multiplication-before-addition rule and the existence of the operators are Documented; the tiering and the left-to-right rule are the model the linter states and checks against, and the [guide](lint.md#expressions) says so where it relies on them.

## The Quirk table

Every quirk the grammar records has a decided severity here. Where a check already ships, the row affirms the shipped kind and links the guide, which owns the evidence; where the severity is newly decided, the rationale is stated. Runtime consequences that neither the manual nor a build run supports are not stated in any row.

| # | Quirk | Shape | Finding and severity | Evidence |
| --- | --- | --- | --- | --- |
| 1 | Lone `=` in a condition | `if slotsPacked = 4 then`, `until done = 1` | **error**, default — shipped | Documented (p. 1-61); see the [guide](lint.md#single--in-a-condition-error) |
| 2 | Bare non-Boolean condition | `if 3 then`, `if "ready" then` | **error**, default — newly decided | Documented value classes (pp. 1-10–1-11, 1-60): a number is a number and quoted text is text, so a condition that is one bare literal cannot be a Boolean test |
| 3 | `elseif` line | `elseif count > 1 then` | **error**, default — newly decided | Documented (pp. 1-126–1-127): the alternative branch tests another condition by nesting an `if` inside `else`; `elseif` is not a documented form |
| 4 | First-`then` cut | `if thenX == 1 then` | empty condition → **error**, default — shipped; the malformed-header check reports the cut that leaves no condition between `if` and `then` (see the [guide](lint.md#malformed-block-header-error)); a cut that leaves a truncated condition draws no separate finding | Documented (pp. 1-126–1-127): the opening line writes the condition between `if` and `then`, so a header that ends at `then` has no condition to test; the truncated cut stays Linter-only (the parser's cut rule), the runtime side not established here |
| 5 | `for`-header split on a mid-name `to`/`step` | `for tool = 2 to 8`, `for stop = 1 to 5` | **warning** behind `--extra-warnings` — newly decided; the advisory keeps its recorded degradation | Linter-only (the guide's split model); an index named `tool` or `stop` is legal, so the shape can fire on correct scripts |
| 6 | Mismatched `next` index | `for bin = 1 to 3` closed by `next otherIndex` | **error**, default — shipped | Documented closer form (pp. 1-125–1-126); see the [guide](lint.md#fornext-index-mismatch-error) |
| 7 | Bare or glued `next` closer | `next` alone, or `nextstep=0`, closing a `for` | **error**, default — shipped | Observed in CALYPSO (2026-12-08); see the [guide](lint.md#malformed-next-closer-error) |
| 8 | Keyword-prefix names | `nextRun = 1`, `iffy = 1`, `gotoLike = 1` | **warning** behind `--extra-warnings` — newly decided | Linter-only; such names are legal (Documented, pp. 1-10, 1-60), so only the coincidence with a keyword's spelling is flagged |
| 9 | `step 0` | `for bin = 2 to 8 step 0` | **warning**, default — shipped | See the [guide](lint.md#step-0-warning) |
| 10 | Bare `next` outside any loop | `next` with no open `for` | recorded silence — no finding | See the [guide](lint.md#malformed-next-closer-error); the runtime question it names is open |
| 11 | A branch after `caseElse` | a `case` or `caseElse` line following the block's `caseElse` | **error**, default — newly decided | Documented (pp. 1-128–1-129): `caseElse` runs when no case matched, so a later branch can never run |
| 12 | Reversed `to` range | `case 6 to 3` | **error**, default — newly decided | Documented (pp. 1-128–1-129): ranges are written with `to` from lower to higher |
| 13 | Duplicate literal case value | `case 1, 2` appearing twice in one selection | **warning**, default — newly decided | Documented (pp. 1-128–1-129): cases are tried in order and only the first match runs, so a later duplicate can never match; it is legal, hence a warning |
| 14 | `caseElse` with trailing text; `case` with no matches | `caseElse extra`, bare `case` | **error**, default — newly decided | Documented form (pp. 1-128–1-129) |
| 15 | `selectCase` with no `case` | a selection with only `caseElse` branches | **error**, default — newly decided | Documented (pp. 1-128–1-129): with no case, only the default can run; cf. the [guide's](lint.md#caseelse-with-no-case-error) shipped check for `caseElse` with no `case` |
| 16 | Statement outside a case branch | a command line directly under `selectCase` | **error**, default — newly decided | Documented structure (pp. 1-128–1-129): the selection's statements sit in case branches |
| 17 | Closer or branch with no open block, or the wrong kind | `endif` closing a `for`; `else` with no open `if`; a second `else`; `until x > 3` with no open `repeat`; `case 1` with no open `selectCase` | **error**, default — newly decided; a closing or branch word followed by a lone `=` while no block of its own kind is open — `until = 3` at the top level, `case = 1` inside an `if` — is an assignment, not a closer, and stays silent here (quirk 25 covers it behind `-x`) | Documented (pp. 1-125–1-129): each block is opened and closed by its own keywords. The assignment reading is Linter-only: the parser gives a closing word its keyword reading only while a block of its kind is open |
| 18 | Missing block terminator | a `for` that never reaches `next`, and the other three blocks likewise | **error**, default — shipped | Documented (pp. 1-125–1-129); see the [guide](lint.md#missing-block-terminator-error) |
| 19 | Empty condition or test | `selectCase` with no test expression; bare `until` | **error**, default — shipped; a bare `until` with no open `repeat` also draws quirk 17's stray-closer error on the same line | Documented forms (pp. 1-126–1-129); see the [guide](lint.md#malformed-block-header-error) |
| 20 | Malformed `for` header | trailing text, a second `step`, a blank start value | recorded silence for the default checks — the parse records the degradation and the advisory falls back to its per-stop note | See the [guide](lint.md#notes-what-the-advisory-did-not-check); the guide keeps default findings to the unambiguous header forms |
| 21 | `goto` without exactly one target | bare `goto`; `goto a b` | **warning**, default — newly decided | Linter-only; the manual does not describe `goto`, so the defect claim cannot yet be stated against the manual and ships as a warning per [ADR 0001](adr/0001-error-is-a-defect-not-a-prediction.md) |
| 22 | Digit-leading label-position assignment | `5 KM = K * 10` | **error**, default — shipped | Observed in CALYPSO (2026-12-08): the line does not execute as an assignment; see the [guide](lint.md#invalid-assignment-target-error) |
| 23 | Digit-leading assignment target | `2offset = 4` | **error**, default — shipped | Documented (pp. 1-10, 1-60); see the [guide](lint.md#digit-leading-assignment-target-error) |
| 24 | Two-name assignment target | `total count = 3` | **error**, default — shipped | Documented (pp. 1-10, 1-60); see the [guide](lint.md#two-name-assignment-target-error) |
| 25 | Keyword used as a name | `goto = 1`, `until = 3` inside its `repeat`; `case = 1` with no open `selectCase` | **warning** behind `--extra-warnings` — newly decided; corrected so that only a line the parser reads as a statement draws the statement reading | Linter-only. Only `if`, `for`, `repeat`, `goto`, and `selectCase` begin a statement; a closing or branch word (`else`, `endif`, `until`, `case`, `caseElse`, `endSelect`) is a keyword only while a block of its own kind is open. A line the parser reads as a statement draws the statement reading; a closing word assigned outside its own block is an ordinary assignment, and the warning names the block in which the same line would read as the keyword. The name is legal by the documented rules (pp. 1-10, 1-60) |
| 26 | Quoted Boolean | `done = "true"` | **warning**, default — shipped | Documented (p. 1-60); see the [guide](lint.md#quoted-boolean-warning) |
| 27 | Case-twin names | `result = 1` then `RESULT = 2` | **warning** behind `--extra-warnings` — shipped | Documented (pp. 1-10, 1-60); see the [guide](lint.md#case-twin-names-warning) |
| 28 | Unterminated string literal | `message("ready` | **error**, default — shipped | Documented (p. 1-60); see the [guide](lint.md#unterminated-string-literal-error) |
| 29 | Unclosed group | `total = (count + 2 * 3`; an unclosed `[` likewise | **error**, default — shipped for `(`; the `[` form is the same rule | Linter-only; see the [guide](lint.md#unbalanced-group-error) |
| 30 | Surplus closer | `total = count + 3)`; a surplus `]` likewise | **warning** behind `--extra-warnings` — decided here, shipped at the deliberate flip; see the [guide](lint.md#surplus-closer-warning) | Linter-only; the manual describes no surplus-closer rule, so the defect claim cannot be stated against the manual and ships as a warning per [ADR 0001](adr/0001-error-is-a-defect-not-a-prediction.md) |
| 31 | Comparison with unparenthesized `+` or `-` | `if count + 1 > 3 then` | **warning**, default — shipped | Documented (pp. 1-60–1-61); see the [guide](lint.md#comparison-with-unparenthesized--or---warning) |
| 32 | `and`/`or` mixing | `if ready and count > 0 or pieces > 2 then` | **warning** behind `--extra-warnings` — shipped | Documented operator list (pp. 1-62–1-63); the grouping is the linter's model |
| 33 | Chained `**` | `area = 2**3**2` | **warning** behind `--extra-warnings` — shipped | Documented (p. 1-61); the grouping is the linter's model |
| 34 | String literal as index | `offsets["4"] = 12` | **error**, default — shipped; a quoted target index also puts a quote before the `=`, so the line is one expression and not an assignment (Linter-only, quirk 42), and this row's finding speaks for it, since dropping the quotes fixes both | Documented (p. 1-25); see the [guide](lint.md#string-literal-as-index-error) |
| 35 | Fractional literal index | `PX[4.9] = 1` | **warning**, default — newly decided | Documented (pp. 1-60–1-61): use an integer literal or a parameter with an integer value for the index; the runtime consequence is not stated here and the kind can rise when build evidence lands |
| 36 | Keyword-shaped operand | `x = a < then + 1` — a statement keyword's spelling standing where an operand name belongs | recorded silence — no separate finding for the spelling itself; the parser reads it as an ordinary name, so the line is judged like any other expression (quirk 31's warning fires on it as written) | Linter-only (the parser reads any name-shaped token as an operand). The condition and header slots still judged over the masked scan keep the scan's own keyword reading for now — a text-slot debt listed under [Known debts](../AGENTS.md#known-debts) |
| 37 | Unparseable value-slot expression | `total = if ready then 2.`, bare `total =`, a command line that forms no expression such as `probe offset` | **error**, default — newly decided | The documented assignment form writes `name = value` (pp. 1-10–1-11, "PCM syntax," p. 1-60) and a command line must form one expression (Linter-only), so a value slot holding nothing, or tokens that are not one expression, cannot be what the author meant. An unbalanced line keeps the group findings (quirks 29 and 30) — a slot failure there is that group shape or arrives with it — an `elseif` line keeps quirk 3, and a rejected target the target findings; a value spelled as one keyword-shaped token reads as an ordinary name (quirk 36), and a bare command word stays silent, catalog validation being a next-spec candidate. The target-index slot's own parse failure stays a recorded limitation until its own row |
| 38 | Then-less `if` header | `if pieces >= 3` followed by its body and `endif` | recorded silence — the header is complete: the condition is the rest of the line, and the block pairs with `endif` like any `if`, so an unclosed one draws the [missing-terminator](lint.md#missing-block-terminator-error) error | Linter-only (the parser's cut rule: the condition runs to the first `then`, or to the end of the line when there is none); the documented form writes `then` (pp. 1-126–1-127), but no documented rule makes a header without it a defect, and real scripts use the shape. That CALYPSO accepts it is not verified on an installed 2021 build |
| 39 | Text after `then` | `if pieces >= 3 then pieces = 0` | **error**, default — newly decided; a comment after `then` is not text, and a `then` inside a longer name or a quoted string is quirk 4's truncated cut, which draws no finding of its own (see the [guide](lint.md#malformed-block-header-error)) | Documented (pp. 1-126–1-127): the opening line ends at `then` and the block's statements follow on their own lines, so text after `then` is outside the documented form. What CALYPSO does with that text is not verified on an installed 2021 build |
| 40 | `until` on the `repeat` line | `repeat pieces = 0 until pieces >= 3` followed by the body lines | the [missing-terminator](lint.md#missing-block-terminator-error) error (quirk 18), default — corrected: the parser no longer reads a one-line form, so the `until` on the opening line closes nothing and the loop's body is the lines that follow. When a later line starting with `until` closes the loop, the pairing is sound; the opening line's text draws [quirk 49](lint.md#text-after-a-block-word-error)'s error either way | Documented (p. 1-127): the manual writes the loop as `repeat DEFINITION until CONDITION`, with the body and the `until` on separate lines, and shows no one-line form. That CALYPSO ignores an `until` on the opening line is not verified on an installed 2021 build |
| 41 | `//` inside a quoted string | `label = "A//B"` | **error**, default — corrected: the parser cuts at the first `//` with no exception for quoted text, so the closing quote is cut away and quirk 28's check reports the line with a message naming the `//`; a string that never closed keeps quirk 28's plain message, and a `//` after the closing quote is an ordinary comment (see the [guide](lint.md#unterminated-string-literal-error)) | Documented (p. 1-60): a comment starts with `//` and runs to the end of the line, and the rule states no exception for a quoted string. That CALYPSO cuts a quoted `//` the same way is not verified on an installed 2021 build |
| 42 | First-`=` split | `pieces == 3`, `pieces >= 3`, `total = pieces = 3`, `count(pieces) = 3` | **error**, default — newly decided; a `==` at statement level reads as an assignment to the target before it, a `>=` or `<=` leaves its `>` or `<` in the target, a second lone `=` leaves the value no expression (this row speaks for the line instead of quirk 37), and a quote or `(` before the `=` makes the line one expression; a quoted target index stays with quirk 34, and an unbalanced line keeps the group findings (see the [guide](lint.md#first--split-error)) | Linter-only: the parser cuts a command line at its first `=` character ([Assignment](#assignment)). The documented forms are `name = value` for assignment (p. 1-60) and `==` for equality in a condition (p. 1-61), so none of these lines is a documented statement as written. What CALYPSO stores for them is unverified (not verified on an installed 2021 build) |
| 43 | Signed assignment target | `offset-1 = 3`, `-offset = 1`, `offset+2 = 2` | **error**, default — newly decided; a `+` or `-` in the target outside its index brackets; a sign inside the index or in the value is silent, a digit-leading target keeps quirk 22's or 23's message, and a line quirk 42 speaks for keeps that finding (see the [guide](lint.md#signed-assignment-target-error)) | Linter-only: the parser reads `+` and `-` in a value or a condition as operators ([Names](#names)), so no expression the linter accepts can read the name. The manual documents both as arithmetic operators (p. 1-61) and its naming rule does not mention them (p. 1-10). What CALYPSO stores for the line is unverified (not verified on an installed 2021 build) |
| 44 | Merged operator characters | `x = 2*-3`, `if a >< b then`, `total += 1`, `total =*2` | **error**, default — newly decided; two adjacent operator characters that spell none of `**`, `==`, `<=`, `>=`, `<>`, in a command line's value or target index, a condition, a `for` header field, or a case part; an operator glued before a command line's first `=` (a compound assignment such as `+=`), and `*`, `/`, `<` or `>` glued after it. The line's quirk 37 or quirk 1 error, and its quirk 31 warning, yield to it; a sign glued after the `=` stays with the [glued-sign correction](lint.md#first--split-error), a first-`=` split line keeps quirk 42, a pair in the target outside its index keeps the target findings, an `elseif` line keeps quirk 3, and a spaced sign (`3 - -1`) or a sign after a two-character operator (`a>=-1`) is not a pair (see the [guide](lint.md#merged-operator-characters-error)) | Linter-only: the lexer merges two adjacent operator characters into one token ([Operators and logical words](#operators-and-logical-words)), and the parser cuts a command line at its first `=` ([Assignment](#assignment)). The manual's operator tables list no other two-character operator ("PCM syntax," p. 1-60, and "Arithmetic and comparative operators in PCM," p. 1-61). What CALYPSO computes or stores for these lines is unverified (not verified on an installed 2021 build) |
| 45 | Decimal comma | `total = 12,5`, `total = 1,000`, `if count == 2,5 then`, `for i = 1 to 2,5` | **error**, default — newly decided; an operand that starts with a digit and holds a comma, in a command line's value or target index, a condition, or a `for` header field. A call's argument commas, a case match list's commas, and a comma in quoted text are not part of a number; a letter-led operand such as `offset,5` keeps quirk 37, and quirk 37 yields to this row (see the [guide](lint.md#decimal-comma-error)) | Documented: a number uses a period as its decimal separator, and a call separates its arguments with commas ("PCM syntax" and "Variables in PCM," p. 1-60). What CALYPSO stores for a number written with a comma is unverified (not verified on an installed 2021 build) |
| 46 | Quoted bracket in a group | `message("a)")`, `total = (("a)"))`, `message("a(b")`, `total = x[("a]")]` | **warning**, default — newly decided; quoted text inside a group holds a `(` or `)` (a `[` or `]` inside brackets) that leaves the group unbalanced when quoted characters are counted, in a command line's value or target index, a condition, a `for` header field, or a case part. A bracket of the other kind, balanced quoted text, and literals whose brackets cancel (`f("(", ")")`) are silent; an unclosed group keeps quirk 29, a quoted index keeps quirk 34, a first-`=` split line keeps quirk 42, and an `elseif` line keeps quirk 3 (see the [guide](lint.md#quoted-bracket-in-a-group-warning)) | Linter-only: the lexer reads quoted text as one token ([Grouping tokens](#grouping-tokens)), so the linter's own reading of the line is well formed, and the manual states no rule for a bracket inside quoted text; the defect claim cannot be stated against the manual, so the row ships as a warning. That CALYPSO counts quoted bracket characters when it finds a group's end is unverified (not verified on an installed 2021 build) |
| 47 | Unclosed function definition | `defineFunctionStart("SUM")` with no later `defineFunctionEnd` | **error**, default — newly decided; an opener with no later `defineFunctionEnd` on its own statement level or one that encloses it, and none inside its body's blocks either. A second opener while one is open belongs to its body, and a `defineFunctionEnd` with no open definition is silent (see the [guide](lint.md#unclosed-function-definition-error)) | Documented (pp. 1-85–1-87): a function is defined between `defineFunctionStart` and `defineFunctionEnd`, so a definition with no end does not have the documented form. What CALYPSO does with the statements after an unclosed opener is unverified (not verified on an installed 2021 build) |
| 48 | Function end inside a block | `defineFunctionStart("HALF")`, then `if A > 0 then` … `defineFunctionEnd(E)` … `endif` | **warning**, default — newly decided; the definition's only later `defineFunctionEnd` sits inside a block its body holds (an `if` or `else` branch, a loop, a case branch); the message names the first such end and the outermost block holding it. An end on the definition's own level after it pairs the definition, and a block that never closes also keeps quirk 18 (see the [guide](lint.md#function-end-inside-a-block-warning)) | Linter-only: the linter pairs a definition only with an end on its own statement level or one that encloses it; the manual's example writes the end on the definition's own level but states no rule for an end inside a block, so the row ships as a warning. Whether CALYPSO takes such a block into the function whole is unverified (not verified on an installed 2021 build) |
| 49 | Text after a block word | `else total = 0`, `endif done`, `repeat pieces = 0` | **error**, default — newly decided; an exact-case `else` that splits an open `if`, an exact-case `endif` that closes an `if`, or a `repeat` opener in any case, with text after the keyword that is not a comment. The text is not judged as an expression, so the line-level checks yield to this row. A stray, second or wrong-kind `else` or `endif` keeps quirk 17, a quote-broken line keeps quirk 28, and an `endif =` or `repeat =` line keeps its keyword reading for block pairing (see the [guide](lint.md#text-after-a-block-word-error)) | Documented (pp. 1-126–1-127): the manual writes `else` on its own line, closes the block with `endif`, and writes the loop's statements on the lines after `repeat`, so text after any of the three keywords is outside the documented form. What CALYPSO does with that text is unverified (not verified on an installed 2021 build) |
| 50 | Case comparison without `is` | `case >= 5`, `case = 3`, `case = 1` inside an open `selectCase` | **error**, default — newly decided; a case match that starts with `<`, `>`, or `=`. The message's fix writes the comparison with `is`, and a lone `=` as `==`; a match whose operator characters spell no operator keeps quirk 44, and an `is` comparison (any case) or an operator in quoted text is silent (see the [guide](lint.md#case-comparison-without-is-error)) | Documented (pp. 1-128–1-129): a case's matches are exact values, ranges written with `to`, or comparisons written with `is`, so a match that starts with a comparison operator has none of the documented forms. What CALYPSO does with such a match is unverified (not verified on an installed 2021 build) |
| 51 | Quoted comma in a case list | `case "a,b"`, `case len("a,b")` | **warning**, default — newly decided; quoted text in a case's match list holds a comma. Quoted matches without a comma and quoted text outside a case list are silent; the warning names the first such literal on the line and follows the line's errors (see the [guide](lint.md#quoted-comma-in-a-case-list-warning)) | Linter-only: the parser splits a match list at commas outside quoted text ([`selectCase`](#selectcase-case-caseelse-endselect)), and the manual separates matches with commas but states no rule for a comma inside quoted text; the defect claim cannot be stated against the manual, so the row ships as a warning. That CALYPSO splits the list at quoted commas too is unverified (not verified on an installed 2021 build) |
| 52 | Unknown function name | `nosuch(1)`, `sqared(2)`, `and(1,2)`, `SUM(1)` after `defineFunctionStart("SUM")` | **error**, default — newly decided; a call whose name, compared exactly, is not in the builtin catalog, on a command line that parses or in an `if`, `until` or `selectCase` condition or a `for` header field. A near miss the [catalog page](reference/builtins.md) records (the manual's spelling, a DMIS preprocessor name, a name outside the function tables, `and`/`or` in any case) and a name the script defines with a quoted literal each get their own message. A bare name, quoted text, a listed name with no handler, a line that starts with `next` or `until`, a case match list and a degraded command line are silent (see the [guide](lint.md#unknown-function-name-error)) | Documented ("PCM syntax," p. 1-60: use each function's documented spelling; pp. 1-85–1-87: a script-defined function is called with `executeFunctionNamed`; pp. 1-62–1-63: `and` and `or` are operators). What CALYPSO shows or stores for the call is unverified (not verified on an installed 2021 build) |
| 53 | Miscased function name | `SIN(0)`, `if Sqrt(x) > 1 then` | **error**, default — newly decided; a call that spells a catalog function with a handler in another case, read in the same slots as quirk 52. A case variant of a handler-less name or of a script-defined name is quirk 52's (see the [guide](lint.md#miscased-function-name-error)) | Documented (pp. 1-10 and 1-60): PCM names are case-sensitive and a call uses the documented spelling. What CALYPSO shows or stores for the call is unverified (not verified on an installed 2021 build) |

## What this document does not state

The grammar fixes the parser's recognition contract and the severity dial. Three things stay out of scope, per the [pipeline decision record](adr/0002-parser-pipeline.md): new checks that merely become possible once the parser exists (label resolution, case-dispatch analysis, built-in catalog validation, loop-visit analysis), changes to shipped finding messages and kinds before the deliberate flip, and any runtime consequence that neither the manual nor a documented build run supports. The last group is recorded in the maintainer's local notes with the pending build probes that would upgrade each claim to Observed.
