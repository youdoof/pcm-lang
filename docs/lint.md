# PCM linter guide

`pcm-lint` checks PCM scripts for ZEISS CALYPSO 2021 without executing them. [Download and run it](../README.md#pcm-linter) with one or more script paths; add `--external-params`, `--extra-warnings`, or `--verbose` for the optional analyses. Run `pcm-lint --help` for a one-line summary of every flag and check.

This page answers "what does this check mean" five minutes after the help text told you what the flag does. It describes each check in plain language, with a small example and the evidence behind it, so you never need to reverse-engineer what the tool is doing.

## How to read a finding

Each finding is one line on stdout:

```text
script:2: error: Missing next for this for block.
```

The number is the physical line number — blank lines and comments count. The kinds are:

- **error** — a line or block that is broken against a rule stated in this guide, so it cannot be what the author meant. Any error in any file gives exit status `1`.
- **warning** — a suspicious shape that is legal but usually not what the author meant. Warnings never change the exit status.
- **advisory** — a judgment the linter can only guess at, printed when you pass `--external-params`. Advisories never change the exit status.
- **note** — a coverage report after a file's findings, naming each statement the external-parameter analysis could not check or reporting what the `--verbose` coverage scan recognized. Notes never change the exit status.

Exit statuses: `0` when no file had an error, `1` when any file had an error, `2` for usage or input failures. A clean run is silent. Silence means no check fired; it does not mean the file was recognized as PCM. `pcm-lint` has no PCM parser: it runs shape checks over lines, so a file it does not understand and a file with nothing to report both exit `0` with no output.

## Vocabulary

**External parameter** — a parameter the script reads but never assigns. Its value, if any, comes from outside the script text: entered for the measurement plan, supplied by a hook that ran earlier, or imported from a parameter file. The linter cannot see those sources, so a read of such a name may find no value at runtime — or may work because the plan supplied one. That uncertainty is exactly what the `--external-params` advisory reports and why it is advisory.

**Shape check** — a check that inspects the literal form of a line — tokens, signs, and grouping structure — without evaluating values. A shape check looks at how an expression is written, never at what it evaluates to. `step 0` is a shape check: the literal token `step 0` fires it, while a computed step such as `step increment` stays silent even when `increment` holds zero.

**Default versus extra warning** — a check runs on every invocation when its false-positive profile is known and acceptable; it moves behind `--extra-warnings` (`-x`) exactly when it can fire on correct scripts. Opt-in does not mean unfinished or experimental, and the choice is about noise, never about the finding kind: extra checks still emit `warning` findings.

## Evidence labels

A supported claim about what happens in CALYPSO carries one of two labels, used the same way as in the [PCM Language Reference](reference/README.md):

- **Documented** — the CALYPSO 2021 PCM manual describes the behavior; the citation names the manual section and printed page. A claim derived from several documented facts is also Documented when the derivation is shown and every input is Documented.
- **Observed in CALYPSO** — the behavior was checked on a 2021 build, with the stated entry point and setup. Every claim carrying this label states its check: the build (CALYPSO 2021) and the entry point and plan setup (**Compute** on an idle scratch plan) it was verified on.

Two states carry no label:

- **Unverified** — neither the manual nor a build supports the behavior. It is stated plainly and ends with the inline clause `(not verified on an installed 2021 build)`; it never cites the manual as support.
- **Linter-only** — a statement about `pcm-lint` that is checkable in this repository. Linter prose must not assert CALYPSO runtime behavior unless it also carries one of the CALYPSO states above.

Guide prose may state an outcome at any of the states above, and an unverified outcome stays guide prose: it ends with the inline clause and is never put in a finding message. A message may state a runtime consequence only when that consequence is Documented or Observed in CALYPSO; where the guide can say an outcome only as unverified, the message states the defect and the fix, and the guide carries the outcome.

## Control flow

### Missing block terminator (error)

A recognized block never reaches its closing keyword: an `if` without `endif`, a `for` without `next`, a `repeat` without `until`, a `selectCase` without `endSelect`.

```text
for bin = 1 to 3
    total = total + bin
```

```text
job:1: error: Missing next for this for block.
```

**Documented:** the manual defines each block and its closing keyword — `for` with `next`, `if` with `endif`, and so on (see "PCM functions: Conditions/Loops", `for_next`, pp. 1-125–1-126; the same sections cover the other blocks). What CALYPSO does with an incomplete construct — whether a missing `next` warns and skips the loop — is unverified (not verified on an installed 2021 build). The guide's [control flow](reference/control-flow.md) page spells out each block's rule.

Default because the block pairing is reliable: the check fires only when no closing keyword pairs with the opener, and it stays silent when crossed or ambiguous closers make the pairing uncertain rather than guess.

The `next` and `until` closers match by prefix, not by whole word: any line starting with `next` closes a `for`, and any line starting with `until` closes a `repeat`, even without a space after the keyword. This block is complete and draws no report:

```text
for bin = 1 to 3
    total = total + bin
nextbin
```

That is deliberate: a line like `nextbin` counts as a closer for the linter, and the text glued after the keyword is read as the index name — so the [index-mismatch check](#fornext-index-mismatch-error) judges it, and `nextthing` closing `for bin = 1 to 3` draws that mismatch error for carrying the wrong name. Whether the script scanner in CALYPSO closes blocks on the same prefixes when the script runs inside a loop — the only place where a closer changes which statements execute — is unverified (not verified on an installed 2021 build); outside any block, the equivalent line-initial prefix drew no warning and the run continued, which the [malformed-closer section](#malformed-next-closer-error) records as observed. A "Missing next" report means the block held no line the linter reads as a closer — and a `nextbin` line does count. A `next` line whose tail is not a single index name at all is the malformed-closer check's business, described below.

### `for`/`next` index mismatch (error)

The name after `next` differs from the index in the `for` header.

```text
for bin = 1 to 3
next otherIndex
```

```text
job:2: error: Expected index bin after next to match this for block.
```

**Documented:** with a matching `next i`, CALYPSO increments the loop index `i` (`for_next`, pp. 1-125–1-126). That a mismatched `next otherIndex` makes `otherIndex` the index the loop updates — so the body runs over a different index than the header wrote — is unverified (not verified on an installed 2021 build), which is why the mismatch is worth an error.

### Malformed `next` closer (error)

A `for` block closes with a `next` line that does not name one index: a bare `next`, or a `next` line whose tail after the keyword is not a single index name — glued text, extra names, anything else. The documented closer is `next` followed by the loop's index name (`for_next`, pp. 1-125–1-126), so neither shape is the form the manual defines, and each message names its own fate at run time:

```text
// lint-only fragment: pcm-lint fixture, not a runnable PCM script.
for i = 1 to 2
    total = total + i
next
```

```text
job:4: error: A bare next closes this for block, so the loop variable is lost and the run aborts. Name the loop index after next.
```

```text
// lint-only fragment: pcm-lint fixture, not a runnable PCM script.
for i = 1 to 2
    total = total + i
nextstep=0
```

```text
job:4: error: The text after next is not a single index name, so the index name is broken and the loop body is silently truncated. Name the loop index after next.
```

**Observed in CALYPSO:** closing a `for` block with a bare `next` lost the loop variable — the run warned that the header's index was not defined inside the body — and the loop's index read-back then raised an unhandled-exception error dialog that aborted the whole **Compute**, so the statements after the loop did not run; an armed reproduction of the same closer in a later run drew the dialog repeatedly until the run was cancelled (both checked on CALYPSO 2021 with **Compute** on an idle scratch plan, 2026-12-08). A line that merely begins with the keyword while no block is open — a top-level assignment to a name such as `nextstep=0` — drew no warning and the run continued (checked on the same build and setup).

The two shapes above sit at the tool's boundary, and both sides are recorded: at run time the bare closer is fatal — the dialog repeats and the run stops, as observed above — while the linter reports a `next` line that would close an open `for` with a bare keyword or a glued, non-index tail as an error before anything runs, so the shape is corrected at the desk instead of met as a repeating dialog.

That a non-identifier tail breaks the index name and silently truncates the body the same way is unverified (not verified on an installed 2021 build): the same run never executed a glued-tail closer inside a loop. A bare `next` outside any loop remains an open question: the linter stays silent on it, and whether CALYPSO tolerates that shape is unverified (not verified on an installed 2021 build), so the linter does not speak before runtime evidence does.

A `next` line that does name a single index keeps the [index-mismatch check](#fornext-index-mismatch-error) unchanged: `for i = 1 to 2` closed by `next j` draws that error, not this one. A malformed closer does not cascade, either: the block pairing degrades through the uncertain-block machinery, so the statements after it keep their other checks while the pairing degrades once (the [coverage notes](#coverage-notes---verbose) report it as a dropped block), and the `--external-params` advisory degrades the loop the same way it degrades any statement it cannot check.

Default because the check fires only when the malformed line would close an open for block — the context where the loop variable is lost — and the same line shapes stay silent outside any loop.

### Malformed block header (error)

A header line that starts a block but is not a valid header of that block. Exactly three forms are reported:

- an `if` without `then`:

  ```text
  if pieces >= 3
  ```
  → `job:1: error: The if statement is missing its then.`

- a `selectCase` with no test expression after it:

  ```text
  selectCase
  ```
  → `job:1: error: The selectCase statement is missing its test expression.`

- an `until` on its own line, with nothing after it — the condition lives on the `until` line, and a bare `until` has none:

  ```text
  until
  ```
  → `job:1: error: The until statement is missing its condition.`

**Documented:** the manual defines the complete forms these headers are missing parts of — `if` with `then`, `selectCase` with a test expression, and `until` with a condition ("PCM functions: Conditions/Loops", pp. 1-126–1-129). That CALYPSO draws the message shown for a malformed header is unverified (not verified on an installed 2021 build); the message names the missing completion.

This is the one place where the linter reports a malformed-looking line rather than staying silent: the three forms are unambiguous, so the block scan can distinguish them from headers it cannot be sure about. Anything else malformed — keyword casing, odd quoting, a header that could be something else — stays silent.

### `caseElse` with no `case` (error)

A `caseElse` branch runs but no `case` line precedes it in the same `selectCase` block.

```text
selectCase batchSize
    caseElse
        result = 0
endSelect
```

```text
job:2: error: No case precedes this caseElse, so only the default can run. Add at least one case before caseElse.
```

**Documented:** cases are tried in order and only the first match runs; `caseElse` runs when no case matched (`selectCase_endSelect`, pp. 1-128–1-129) — here, always, since there is no case to match. That CALYPSO warns about a `caseElse` with no preceding `case` is unverified (not verified on an installed 2021 build).

## Assignments and names

### Digit-leading assignment target (error)

An assignment target starts with a digit, which is not a valid parameter name. Both the plain target and the name before indexed-access brackets are checked.

```text
2offset = 4
```

```text
job:1: error: Assignment target 2offset starts with a digit.
```

```text
2offset[i] = 4
```

```text
job:1: error: The assignment target 2offset is not a valid parameter name; parameter names cannot start with a digit. Rename the target.
```

**Documented:** parameter names cannot start with a digit ("What are variables and parameters in PCM?", p. 1-10, and "PCM syntax", p. 1-60).

### Two-name assignment target (error)

Two names stand where one assignment target belongs, so the line assigns nothing.

```text
total count = 3
```

```text
job:1: error: Two names appear where one assignment target belongs, so nothing is assigned. Use a single name as the target.
```

**Documented:** parameter names contain no blanks ("What are variables and parameters in PCM?", p. 1-10, and "PCM syntax", p. 1-60), so `total count` is not one valid name. That CALYPSO rejects the line as an invalid parameter name is unverified (not verified on an installed 2021 build).

Default because both checks recognize the exact written form: a name that starts with a digit, and two space-separated plain names before one `=`.

### Invalid assignment target (error)

An assignment target starts with a digit and carries more tokens after it — for example a digit-leading name with a space and an expression on the right. Such a target is not one valid parameter name, so the line assigns nothing.

```text
// lint-only fragment: pcm-lint fixture, not a runnable PCM script.
for k = 1 to 2
5 KM = K * 10
next k
x = KM
```

```text
job:3: error: The assignment target 5 KM is not a valid parameter name, so nothing is assigned. Use a single name as the target.
```

The defect is the documented naming rule: parameter names cannot start with a digit and contain no blanks ("What are variables and parameters in PCM?", p. 1-10, and "PCM syntax", p. 1-60), so `5 KM` is not one valid name.

**Observed in CALYPSO:** an assignment to a target that is not one valid parameter name — digit-leading with a space, as in `5 rate=rate*10` — warned on every execution of the statement, showed the evaluated right-hand value beside the rejected name, and assigned nothing, so a later read of that name warned that the parameter was undefined and returned the fallback value `9999` (checked on CALYPSO 2021 with **Compute** on an idle scratch plan, 2026-12-08). The jump-label form of the shape has its own observed answer: inside a running `for` loop, the digit-leading line in the label position — `5 KM=K*10` between the body's statements and `next` — did not execute as an assignment. The body's own assignment ran on every iteration, while a read of `KM` after the loop hit the undefined-parameter warning and returned the fallback value `9999`: the line never defined the name, which is the assigns-nothing premise this check's message states (checked on the same build and setup). The [control-flow page](reference/control-flow.md#jump-with-goto) records the same observation under the jump-label reading of this shape.

The single-token digit-leading target and the two plain names keep their own messages above; this check takes the shapes that reach neither, and the jump-label exemptions — a single-token digit line and a `name:` label — stay silent. With `--external-params` the advisory also cannot treat the line as an assignment: it reports its per-statement note for the line, and a later read of the name stays a may-read advisory.

Default because the check recognizes the exact written form: a digit-leading target followed by more tokens before one `=`.

### Unterminated string literal (error)

A line's quotes do not close. The rest of a line after the first `//` is treated as a comment, so the linter sees a string that itself contains `//` as unterminated.

```text
message("ready
```

```text
job:1: error: This string literal has no closing quote.
```

**Documented:** quotes enclose text in PCM ("PCM syntax", p. 1-60).

The message does not say what CALYPSO then does with the line. This check is also what keeps every other line check honest: a line with unclosed quoting cannot be split into tokens reliably, so all other checks skip it. This error points at exactly those lines.

### Quoted Boolean (warning)

The entire assigned value is the quoted word `true` or `false` (any casing), so the parameter holds text, not a Boolean.

```text
done = "true"
```

```text
job:1: warning: The parameter holds the text "true", not a Boolean. Use true or false without quotes.
```

**Documented:** a quoted value is text, not the Boolean ("PCM syntax", p. 1-60). The message does not claim what an `if` on such a parameter does, and shows the content it found rather than assuming a casing.

## Expressions

### Single `=` in a condition (error)

A condition written with a single `=` — between `if` and `then`, or after `until` — does not compare. PCM compares with `<`, `>`, `<>`, `==`, `>=`, and `<=`; equality is `==`, and a single `=` marks assignment, which a condition cannot carry.

```text
if slotsPacked = 4 then
    packed = true
endif
```

```text
job:1: error: This condition uses a single = where PCM compares with ==. Replace = with ==.
```

**Documented:** the comparison table defines the comparison operators and gives equality as `==`; a single `=` is the assignment separator, not a comparison operator ("Arithmetic and comparative operators in PCM", p. 1-61). The [expressions reference](reference/expressions.md) states the same rule for conditions and records that the manual's "Logical operators" examples (p. 1-63) sometimes show `=` inside a comparison — an inconsistency in those examples, not a second equality operator. What CALYPSO does at run time with such a condition — whether the condition fails to compare, so neither branch runs, or the `until` loop ends after one pass — is unverified (not verified on an installed 2021 build).

Default because the shape is unambiguous: the tokenizer reads `==`, `<=`, and `>=` as their own tokens, so the check fires only where a lone `=` operator stands in a condition.

### String literal as index (error)

The brackets of an indexed access hold a quoted string instead of a number.

```text
offsets["4"] = 12
```

```text
job:1: error: The index is a string literal, not a number; this access reports an internal evaluation error and falls back to element 9999. Use the number without quotes.
```

**Documented:** the manual's expression-testing section says that if an error is encountered or parameters for variables have not been defined, messages to that effect are issued (p. 1-25). The `9999` fallback for an index that is not a number is unverified (not verified on an installed 2021 build); the [parameters page](reference/parameters.md) records the same unverified behavior for `offsets["4"]`.

### Unbalanced parentheses (error)

A line ends with unclosed `(` groups: a closing parenthesis is missing.

```text
total = (count + 2 * 3
```

```text
job:1: error: A closing parenthesis is missing on this line. Add it where the expression ends.
```

A `)` that closes nothing is not reported. `count + 3)` draws no report:

```text
total = count + 3)
```

**Linter-only:** the check reports a line that ends with unclosed `(` groups and stays silent when a `)` closes nothing; both are behaviors of `pcm-lint` itself, checkable in this repository.

The manual's "PCM syntax" page (p. 1-60) does not describe an unclosed parenthesis or its result. That CALYPSO gives the unclosed form no value (`nil`) at expression level, stores an empty value through the compile path, keeps the previous value on recalculation, and continues with the rest of the script is unverified (not verified on an installed 2021 build). A call's closing parenthesis is counted like any other, and a line whose quoting is unreliable gets the unterminated-string check alone.

The extra grouping checks skip a line whose parentheses do not close cleanly in either direction, so a surplus `)` draws no warning with `--extra-warnings` either.

### Comparison with unparenthesized `+` or `-` (warning)

A comparison operator and a binary `+` or `-` share one parenthesis group on the line.

```text
if count + 1 > 3 then
endif
```

```text
job:1: warning: PCM groups the comparison and the unparenthesized + or - on this line at one left-to-right level. Add parentheses around the operands.
```

**Documented:** the manual multiplies and divides before adding and subtracting ("PCM syntax", p. 1-60, and "Arithmetic and comparative operators in PCM", p. 1-61), so a comparison sharing one group with an unparenthesized `+` or `-` is ambiguous to read. That PCM then works from left to right within the group is unverified (not verified on an installed 2021 build); the [expressions page](reference/expressions.md) advises grouping the arithmetic on each side, as in `(2+1)<(3+1)`.

This is a shape check: it recognizes the two operators in one group, without evaluating anything. Parenthesized forms such as `(count + 1) > 3` stay quiet, and operands on either side of a comma — the separate arguments of one call — never mix.

## Extra warnings (`--extra-warnings`)

Three checks ship behind `-x` because each can fire on correct scripts. Combine the flag freely with `--external-params`; without it these three stay silent.

### Case-twin names (warning)

A name differs only in case from an earlier one in the script, so the two spellings define separate parameters.

```text
result = 1
RESULT = 2
```

```text
job:2: warning: RESULT defines a separate parameter from result; PCM names are case-sensitive.
```

**Documented:** PCM names are case-sensitive (p. 1-10, p. 1-60).

The message is deliberately neutral: the two spellings are legal, and only the author knows whether two parameters or one was meant. The check reports the later occurrence, against the first spelling it saw, and never says "error" or demands a fix. Behind `-x` because a large script can legitimately hold `Count` and `count` as different parameters; whether that is intended is not decidable from the script alone.

### `and`/`or` mixing (warning)

`and` and `or` share one parenthesis group in a condition.

```text
if ready and count > 0 or pieces > 2 then
endif
```

```text
job:1: warning: and and or have the same precedence, so PCM groups this condition from left to right. Add inner parentheses to make the grouping explicit.
```

The manual's "Logical operators" section (pp. 1-62–1-63) lists `and`, `or`, and `not` and shows them with parenthesized expressions, but states no precedence. The check treats the two binary operators as one precedence level, so the grouping follows from reading order, not from the words; that CALYPSO does the same is unverified (not verified on an installed 2021 build).

Behind `-x` because mixing the operators is often deliberate and correct. Inner parentheses or a comma boundary make the grouping explicit and keep the line quiet.

### Chained `**` (warning)

Two `**` operators share one parenthesis group, separated only by operands.

```text
area = 2**3**2
```

```text
job:1: warning: PCM groups chained ** from left to right: 2**3**2 is (2**3)**2. Add parentheses to make the grouping explicit.
```

**Documented:** the manual lists `**` as power ("Arithmetic and comparative operators in PCM", p. 1-61). The check assumes chained `**` groups left to right; that CALYPSO does the same is unverified (not verified on an installed 2021 build).

Behind `-x` for the same reason: the chain is legal, and only the author knows which grouping was meant. A binary operator between the powers, inner parentheses, or a comma boundary keeps the powers separate and the line quiet.

## The external-parameter advisory (`--external-params`)

Pass `-e` or `--external-params` and the linter also runs the advisory: it reads each line for bare names the script has not yet assigned on the paths reaching that line — external parameters (see [Vocabulary](#vocabulary)) — and reports one **advisory** per read:

```text
total = total + 1
```

```text
job:1: advisory: This script may read total before assigning it. Check that a value is available when this line runs.
```

The advisory follows the documented flow of the script:

- `if` branches: paths through both branches are followed, and a read is reported unless some path reaching the line assigns the name.
- `for`/`next` loops: the header assigns its index from that line on, and the advisory treats the body's assignments as not surviving past `next`, because the body may run zero times. **Observed in CALYPSO:** the zero-run case is real and harmless — a start already past the end, a reversed range such as `for i = 5 to 1` with the default step, skipped the body entirely and assigned nothing, and a forward loop placed after it ran unaffected — and where the body did run, its writes persisted past `next`: an accumulator seeded before the loop and incremented only inside the body still held its incremented value on the first line after the loop (checked on CALYPSO 2021 with **Compute** on an idle scratch plan, 2026-12-08). The [control-flow page](reference/control-flow.md#count-with-for) records the same observation from the runtime side. The advisory keeps its conservative model unchanged: it still treats body assignments as not surviving, so a read after the loop can stay advisory even where the run would have the value — that is the may-read contract reporting the situation, not a wrong answer, and no finding changes. Reads in the header's own start/end/step expressions are checked against the state before the loop, so `for i = i to 10` with unassigned `i` is reported on the header line.
- `repeat`/`until` loops: the body runs at least once (documented), so its assignments survive past `until`.
- Names are keyed case-sensitively, following the documented rule that PCM names are case-sensitive (p. 1-60). On a mismatched `next otherIndex` the advisory follows `otherIndex` and leaves the mismatch itself to the default check; that CALYPSO binds the index the same way is unverified (not verified on an installed 2021 build).
- Indexed names are keyed as written: a write with a literal index registers the full indexed text, and a read with a literal index consults those keys (see [Indexed reads in the advisory](#indexed-reads-in-the-advisory)). A read whose index is an expression cannot be resolved to a key and stops the analysis at that line (see [Reads the advisory cannot resolve](#reads-the-advisory-cannot-resolve)).

### Indexed reads in the advisory

A read with a literal index — `PX[9]` — is checked like any other read, against the indexed names the script has assigned by that line. A write to `PX[2]` registers the full indexed text `PX[2]` as written, and a read of another element under the same base with no matching write draws the ordinary advisory, naming the indexed text exactly as written:

```text
// lint-only fragment: pcm-lint fixture, not a runnable PCM script.
PX[2] = 5
x = PX[9]
y = PX[2]
```

```text
job:3: advisory: This script may read PX[9] before assigning it. Check that a value is available when this line runs.
```

The read of `PX[2]` on the last line stays quiet — the write registered that exact key, case-sensitively, like the plain assignment keys. A write whose index is an expression registers no key, so a later read under a literal index of the same base still advisories.

**Observed in CALYPSO:** reading an element of an indexed base that was never assigned warned in a dialog naming the full indexed form, base and index together, and the read returned the fallback value `9999` (checked on CALYPSO 2021 with **Compute** on an idle scratch plan, 2026-12-08). The advisory keeps its may-read wording and does not predict that warning — reporting the situation, not the outcome, is its contract (see [Vocabulary](#vocabulary)).

### Reads the advisory cannot resolve

When the brackets of a read hold an expression instead of a literal number — `counts[slot]` — the index cannot be resolved to a key, so that read goes unchecked and the analysis records its per-stop note at the line, then keeps covering the statements after it. The statement's own bare reads — `slot` itself here — still advisory:

```text
// lint-only fragment: pcm-lint fixture, not a runnable PCM script.
counts[2] = 1
x = counts[slot]
y = after
```

```text
job:3: advisory: This script may read slot before assigning it. Check that a value is available when this line runs.
job:4: advisory: This script may read after before assigning it. Check that a value is available when this line runs.
job: note: External-parameter analysis did not check the statement at line 3; reads there may be missed.
```

**Linter-only:** the per-stop note and the resumed coverage are behaviors of `pcm-lint` itself, checkable in this repository. The note never names which construct stopped the analysis, only the line; the same note appears for every other statement the advisory cannot check, described next.

### Notes: what the advisory did not check

The advisory is honest about its limits and reports one note per statement it could not check, printed in line order after the file's findings:

```text
a = 1
selectCase a
    b = readInput()
endSelect
if b > 0 then
endif
```

```text
job:5: advisory: This script may read b before assigning it. Check that a value is available when this line runs.
job: note: External-parameter analysis did not check the statement at line 2; reads there may be missed.
```

`selectCase` is such a stop for now: the analysis skips it, keeps going, and since the skipped statement's writes are not treated as assignments, the later read of `b` still advisories. A read whose index is an expression is another stop of the same kind (see [Reads the advisory cannot resolve](#reads-the-advisory-cannot-resolve)). A stop never names which construct caused it — no evidence supports per-construct claims — only the line.

Two further note forms exist:

- A `for` loop whose header empties the start value under the header-splitting rule the linter models (an index name containing `to` or `step`, such as `for tool = 2 to 8`, or a `to` inside a quoted start value) is treated by the advisory as skipped, together with its body. That split rule is not described by the manual's documented loop syntax, and whether CALYPSO skips the loop is unverified (not verified on an installed 2021 build). A malformed `for` header — trailing text, a second `step`, a blank start value — gets no such claim: the advisory falls back to the ordinary per-stop note above:

  ```text
  for tool = 2 to 8
      count = tool + 1
  next tool
  ```
  → `job: note: External-parameter analysis did not check the body of the loop at line 1; its start value is empty and CALYPSO skips it.`

- A `goto` anywhere in the script skips the advisory for the whole file:

  ```text
  goto done
  ...
  done
  ```
  → `job: note: External-parameter analysis was skipped because the script contains goto.`

Behind its own flag because the advisory is an analysis mode, not a noise dial: it switches on a whole class of findings the default checks never emit, and it can report a read that turns out to be supplied by the plan. That tolerance is built into the advisory's claim — "may read before assigning" — so run it when you want the class of question it answers, and ignore it when you do not.

## Coverage notes (`--verbose`)

Pass `-v` or `--verbose` and the linter reports after each file's findings what the scan recognized, so a silent run can be told apart from a run that found nothing. The notes never change a finding, its order, or the exit status; without the flag the output is unchanged, byte for byte. The flag combines freely with `--external-params` and `--extra-warnings`; the advisory's notes come first, the coverage notes after them.

```text
if ready then
    message("unclosed
endif
```

```text
job:2: error: This string literal has no closing quote.
job: note: Coverage: read 3 lines; skipped 1 with unclosed quoting.
job: note: Coverage: paired 1 if, 0 for, 0 repeat, 0 selectCase blocks.
```

- The first note counts the content lines the scan read — blank lines and comments are not read — and how many it skipped because their quoting was unreliable. A line with unreliable quoting gets the unterminated-string check alone, so it is counted where it is seen, not guessed at.
- The second note pairs the blocks the scan recognized, by kind: `if`/`endif`, `for`/`next`, `repeat`/`until`, and `selectCase`/`endSelect`. An opening whose terminator is missing is reported by the default check and is not counted as paired.
- A third note appears only when the scan dropped openings as uncertain — crossed closers, malformed headers, and the openings they poison count once each, because structure the scan could not trust suppressed the findings they would otherwise have produced:

  ```text
  if a then
  for b = 1 to 2
  endif
  next b
  ```
  → `job: note: Coverage: read 4 lines; skipped 0 with unclosed quoting.` plus `job: note: Coverage: paired 0 if, 0 for, 0 repeat, 0 selectCase blocks.` plus `job: note: Coverage: dropped 2 blocks as uncertain.`

On a non-empty file where the scan recognized no block boundary, no jump label, no statement keyword, no assignment target, and nothing that parses as a statement, one further note says so:

```text
Dear colleague,
Please review the attached report.
```
→ `job: note: No PCM block keywords or assignments recognized in this file.`

An empty file gets only its line counts and no such claim: nothing was read, so there is nothing to call not PCM.
