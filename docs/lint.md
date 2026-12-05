# PCM linter guide

`pcm-lint` checks PCM scripts for ZEISS CALYPSO 2021 without executing them. [Download and run it](../README.md#pcm-linter) with one or more script paths; add `--external-params` or `--extra-warnings` for the optional analyses. Run `pcm-lint --help` for a one-line summary of every flag and check.

This page answers "what does this check mean" five minutes after the help text told you what the flag does. It describes each check in plain language, with a small example and the evidence behind it, so you never need to reverse-engineer what the tool is doing.

## How to read a finding

Each finding is one line on stdout:

```text
script:2: error: Missing next for this for block.
```

The number is the physical line number — blank lines and comments count. The kinds are:

- **error** — a line or block that PCM 2021 does not evaluate or execute as written. Any error in any file gives exit status `1`.
- **warning** — a suspicious shape that is legal but usually not what the author meant. Warnings never change the exit status.
- **advisory** — a judgment the linter can only guess at, printed when you pass `--external-params`. Advisories never change the exit status.
- **note** — a coverage report after a file's findings, naming each statement the external-parameter analysis could not check. Notes never change the exit status.

Exit statuses: `0` when no file had an error, `1` when any file had an error, `2` for usage or input failures. A clean run is silent.

## Vocabulary

**External parameter** — a parameter the script reads but never assigns. Its value, if any, comes from outside the script text: entered for the measurement plan, supplied by a hook that ran earlier, or imported from a parameter file. The linter cannot see those sources, so a read of such a name may find no value at runtime — or may work because the plan supplied one. That uncertainty is exactly what the `--external-params` advisory reports and why it is advisory.

**Shape check** — a check that inspects the literal form of a line — tokens, signs, and grouping structure — without evaluating values. A shape check looks at how an expression is written, never at what it evaluates to. `step 0` is a shape check: the literal token `step 0` fires it, while a computed step such as `step increment` stays silent even when `increment` holds zero.

**Default versus extra warning** — a check runs on every invocation when its false-positive profile is known and acceptable; it moves behind `--extra-warnings` (`-x`) exactly when it can fire on correct scripts. Opt-in does not mean unfinished or experimental, and the choice is about noise, never about the finding kind: extra checks still emit `warning` findings.

## Evidence labels

Every claim below about what happens in CALYPSO carries one of two labels, used the same way as in the [PCM Language Reference](reference/README.md):

- **Documented** — the CALYPSO 2021 PCM manual describes the behavior; the citation names the manual section and printed page.
- **Observed in CALYPSO** — the behavior was checked on a 2021 build, with the stated entry point and setup.

Where a consequence is not labeled, the message and this guide deliberately do not assert it: the linter reports what it can detect, and only the evidence's consequences on top.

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

**Documented:** the manual reports the incomplete construct and skips it — for example, a missing `next` warns and skips the loop (see "PCM functions: Conditions/Loops", `for_next`, pp. 1-125–1-126; the same sections cover the other blocks). The guide's [control flow](reference/control-flow.md) page spells out each block's rule.

Default because the block pairing is reliable: the check fires only when no closing keyword pairs with the opener, and it stays silent when crossed or ambiguous closers make the pairing uncertain rather than guess.

The `next` and `until` closers match by prefix, not by whole word: any line starting with `next` closes a `for`, and any line starting with `until` closes a `repeat`, even without a space after the keyword. This block is complete and draws no report:

```text
for bin = 1 to 3
    total = total + bin
nextthing
```

That is deliberate: a line like `nextthing` counts as a closer for the linter. Whether the script scanner in CALYPSO closes blocks on the same prefixes when the script runs has not been verified on an installed 2021 build. A "Missing next" report means the block held no line the linter reads as a closer — and a `nextthing` line does count.

### `for`/`next` index mismatch (error)

The name after `next` differs from the index in the `for` header.

```text
for bin = 1 to 3
next otherIndex
```

```text
job:2: error: Expected index bin after next to match this for block.
```

**Documented:** a mismatched `next otherIndex` makes `otherIndex` the index the loop updates (`for_next`, pp. 1-125–1-126) — the body then runs over a different index than the header wrote, which is why the mismatch is worth an error.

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

**Documented** ("PCM functions: Conditions/Loops", pp. 1-126–1-129): these three headers are the documented forms, and the message names the missing completion.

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

**Documented** (`selectCase_endSelect`, pp. 1-128–1-129): cases are tried in order and only the first match runs; `caseElse` runs when no case matched — here, always, since there is no case to match.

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

**Observed in CALYPSO:** a two-name target is rejected as an invalid parameter name. The naming rule itself is **Documented** (p. 1-10, p. 1-60).

Default because both checks recognize the exact written form: a name that starts with a digit, and two space-separated plain names before one `=`.

### Unterminated string literal (error)

A line's quotes do not close. The rest of a line after the first `//` is treated as a comment, so a string that itself contains `//` loses its closing quote the same way.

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

### String literal as index (error)

The brackets of an indexed access hold a quoted string instead of a number.

```text
offsets["4"] = 12
```

```text
job:1: error: The index is a string literal, not a number; this access reports an internal evaluation error and falls back to element 9999. Use the number without quotes.
```

**Documented:** the manual's expression-testing section reports the internal evaluation error and the `9999` fallback for an index that is not a number (p. 1-25). The [parameters page](reference/parameters.md) shows the same behavior for `offsets["4"]`.

### Unbalanced parentheses (error)

The parentheses on the line do not balance.

```text
total = (count + 2 * 3
```

```text
job:1: error: The parentheses on this line do not balance, so the expression is not evaluated. Close the parentheses.
```

**Documented:** the manual reports a missing-parenthesis warning and gives no value (`nil`) for the unclosed form ("PCM syntax", p. 1-60). A line whose parentheses balance is never flagged, and a call's closing parenthesis is counted like any other.

### Comparison with unparenthesized `+` or `-` (warning)

A comparison operator and a binary `+` or `-` share one parenthesis group on the line.

```text
if count + 1 > 3 then
```

```text
job:1: warning: PCM groups the comparison and the unparenthesized + or - on this line at one left-to-right level. Add parentheses around the operands.
```

**Documented** ("PCM syntax", p. 1-60, and "Arithmetic and comparative operators in PCM", p. 1-61): PCM works from left to right within an operator group, so the shape is genuinely ambiguous to read; the [expressions page](reference/expressions.md) advises grouping the arithmetic on each side, as in `(2+1)<(3+1)`.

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
```

```text
job:1: warning: and and or have the same precedence, so PCM groups this condition from left to right. Add inner parentheses to make the grouping explicit.
```

**Documented** ("Logical operators", pp. 1-62–1-63): the two operators have the same precedence, so the grouping follows from reading order, not from the words.

Behind `-x` because mixing the operators is often deliberate and correct. Inner parentheses or a comma boundary make the grouping explicit and keep the line quiet.

### Chained `**` (warning)

Two `**` operators share one parenthesis group, separated only by operands.

```text
area = 2**3**2
```

```text
job:1: warning: PCM groups chained ** from left to right: 2**3**2 is (2**3)**2. Add parentheses to make the grouping explicit.
```

**Documented:** the same left-to-right rule ("Arithmetic and comparative operators in PCM", p. 1-61).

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
- `for`/`next` loops: the header assigns its index from that line on, and the body's assignments do not survive past `next`, because the body may run zero times (documented). Reads in the header's own start/end/step expressions are checked against the state before the loop, so `for i = i to 10` with unassigned `i` is reported on the header line.
- `repeat`/`until` loops: the body runs at least once (documented), so its assignments survive past `until`.
- Names are keyed case-sensitively, matching CALYPSO's exact index binding; on a mismatched `next otherIndex` the advisory follows `otherIndex` and leaves the mismatch itself to the default check.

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

`selectCase` is such a stop for now: the analysis skips it, keeps going, and since the skipped statement's writes are not treated as assignments, the later read of `b` still advisories. A stop never names which construct caused it — no evidence supports per-construct claims — only the line.

Two further note forms exist:

- A `for` loop whose header empties the start value under CALYPSO's own header-splitting rule (an index name containing `to` or `step`, such as `for tool = 2 to 8`, or a `to` inside a quoted start value) is never run by CALYPSO, so the advisory skips its body too. That split rule is not described by the manual's documented loop syntax and has not been verified on an installed 2021 build. A malformed `for` header — trailing text, a second `step`, a blank start value — gets no such claim: the advisory falls back to the ordinary per-stop note above:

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
