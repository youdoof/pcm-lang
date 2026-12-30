# PCM linter guide

<!--
Maintainers: `make check-docs` runs every example pair on this page against a
fresh build and fails unless stdout matches the output block exactly. A pair
is a column-0 ```pcm block with a script, followed, with only whitespace
between, by a ```text block whose lines start with `job:`; the script runs as a
file named `job`. Flags come from the name of the top-level section; the
mapping lives in topLevelFlags in cmd/docscheck/examples.go. An example that
needs other flags carries a marker line inside its heading section, before its
blocks, such as:

    <!- - docscheck-flags: -x - ->

(written, like the markers below, without the spaces inside the dashes). The
marker sets the flags for the rest of that heading's section. Each script runs
with CR LF line ends; an example that needs bare line feeds carries the marker

    <!- - docscheck-line-ends: lf - ->

in its heading section, which runs the rest of that section's scripts as
written, with LF line ends.

Every script on this page, one in a list too, is tagged ```pcm, all output is
tagged ```text, and commands go in ```sh blocks; any other tag fails. Text that
is none of these, such as a file that is not PCM, goes in a ```text block with
this marker right above it:

    <!- - docscheck-not-a-script: the reason - ->
-->

`pcm-lint` reads PCM scripts for ZEISS CALYPSO 2021 and reports likely mistakes. It never runs a script and never changes one. [Install it](/docs/install.md), then give it one or more scripts:

```sh
pcm-lint script.para
```

Each check has a section below that says what is wrong in your line and how to fix it. To find it, search this page for the name in square brackets at the end of the finding.

Three options turn on more: [`--extra-warnings`](/docs/lint.md#extra-warnings---extra-warnings), [`--external-params`](/docs/lint.md#the-external-parameter-advisory---external-params) and [`--verbose`](/docs/lint.md#coverage-notes---verbose). `pcm-lint --help` lists all options, and `pcm-lint --version` shows which release you have. If you write `-` instead of a path, `pcm-lint` reads standard input.

## How to read a finding

A finding is one line of output:

```text
script:2: error: Missing next for this for block. [unclosed-block]
```

It gives the file, the line number, the kind of finding, the message and the **check name**. Blank lines and comments count as lines. The kinds are:

- `error`: The line or block breaks a rule in this guide, so it can't be what you meant.
- `warning`: The line may be allowed, but it is probably not what you meant.
- `advisory`: `pcm-lint` can only guess here. You get these with `--external-params`.
- `note`: What `pcm-lint` read or could not check, after the findings of a file. You get these with `--external-params` or `--verbose`. A note is not a finding and has no check name.

If `pcm-lint` prints nothing, no check found a problem. That doesn't prove that the script is correct, or that the file is a PCM script at all. The [coverage notes](/docs/lint.md#coverage-notes---verbose) show what it read.

When the run ends, the exit status tells other programs the result:

| Exit status | Meaning |
| --- | --- |
| `0` | No errors. There may be warnings, advisories or notes. |
| `1` | At least one error in at least one file. |
| `2` | An option was wrong, or a file could not be read. The message goes to stderr, the error output. |

## Compatibility

This promise holds from v1.0.0 on. `pcm-lint` shares its version number with [`pcm-fmt`](/docs/fmt.md#compatibility), so a release may change only one of them.

These stay the same until the next major release:

- **Options:** `--external-params` (`-e`), `--extra-warnings` (`-x`), `--verbose` (`-v`), `--help` (`-h`), `--version`, and `--`, which ends the options.
- **Standard input:** A FILE of `-` reads standard input. For a file named `-`, write `./-`. The output shows standard input as `-`, as in `-:2: error: …`. After `--`, a `-` means that file too. `pcm-fmt` differs there: it still reads standard input.
- **Exit statuses:** `0`, `1` and `2`, as [described above](/docs/lint.md#how-to-read-a-finding). If a run finds an error and also can't read a file, the status is `2`.
- **The line of a finding:** `path:line: kind: message [check-name]`.
- **Check names:** No check name is changed or removed. It stays even if the check gets a new severity, or moves to or from `--extra-warnings`.

These can change in any release: the wording of messages, the notes, the `--help` text and the text on stderr. The findings for a script can change too, within the limits below. If your own program reads the output, use the check name and never the message.

The promise doesn't cover the [editor files](/editors/) or the [Pygments lexer](/lexers/). Their settings, snippets, colors and the rest can change in any release. The release notes name a change that would break a setup.

| Release | What it may do |
| --- | --- |
| Major (`v2.0.0`) | Break the list above. The release notes of an earlier minor release say so first. Where the old and the new form can both work, both do from that minor release until the major one. |
| Minor (`v1.1.0`) | Add checks of any kind, change a check's severity, move a check to or from `--extra-warnings`, or split a check in two. After a split, one part keeps the old name. |
| Patch (`v1.0.1`) | Fix false findings, crashes and wording, and nothing else. |

A minor release can therefore report an error in a script that passed before. To get the same result every time, for example in an automated check, stay on one version. `pcm-lint` itself doesn't announce a coming break when it runs. Read the release notes.

## Vocabulary

**External parameter:** a parameter that the script reads but never gives a value. The value may come from outside the script: someone entered it for the measurement plan, pre settings or post settings that ran earlier set it, or a parameter file held it. `pcm-lint` sees only the script, so it can't tell whether the value is there. `--external-params` lists these reads for you to check.

**Shape check:** a check that looks at how a line is written and never works out a value. `step 0` draws a warning. `step foo` doesn't, even if `foo` is 0.

**Extra warning:** a warning that you get only with `--extra-warnings` (`-x`), because it can also appear on a correct script. These checks are finished, not on trial.

## Evidence labels

Each check carries one label, with the meaning the [Reference](/docs/reference/README.md#evidence-labels) gives it. The records are in [the evidence file](/docs/evidence/lint.md).

A message states what happens in CALYPSO only when that is Documented or Observed in CALYPSO. Known from use is not enough. Otherwise the message names the defect and the fix, and this guide says what is not verified.

## Line ends

### Bare line feed (error)

Check name: `bare-line-feed`

The file has the wrong line ends for CALYPSO. Windows ends a line with two characters: a carriage return (CR) and a line feed (LF). Many editors on Linux and macOS write only the LF, and so do many Git checkouts there. To CALYPSO, such lines are one long statement. Save the file with CR LF line ends.

<!-- docscheck-line-ends: lf -->

```pcm
// Wrong: saved with LF line ends
foo = 1
bar = 2
display(foo + bar)
```

```text
job:2: error: Lines 1 to 4 run as one statement: a line feed with no carriage return before it does not end a line. Save the file with CR LF line ends. [bare-line-feed]
```

The script is right as soon as the same lines are saved with CR LF.

**Observed in CALYPSO:** With only an LF between them, `v = 1` and `w = 2` ran as one statement ([record](/docs/evidence/lint.md#two-lines-with-only-a-line-feed-between-them)).

- `v` got a value that is not a *Number*, `w` got none, and no warning appeared.
- With a CR in front of the LF, the two lines ran one after the other.
- Text with only LF between the lines did the same when it was pasted and run with **Compute** ([record](/docs/evidence/lint.md#pasted-lines-with-only-a-line-feed-between-them)).

You get one error for each group of lines that run together, at the first line that CALYPSO would swallow. The other checks still read the file line by line, so their findings appear too.

- An LF alone draws no error if only blank lines or comments follow it.
- **Not verified:** A comment may swallow the next line. In `foo = 1 // note`, an LF alone and `bar = 2`, the comment may go on to the next CR.

## Control flow

### Missing block terminator (error)

Check name: `unclosed-block`

A block has no closing word: `for` needs `next`, `if` needs `endif`, `repeat` needs `until`, and `selectCase` needs `endSelect` (2021 manual, pp. 1-125–1-129). Add the closing word where the block ends.

```pcm
// Wrong: no next
for foo = 1 to 3
    display(foo)
```

```text
job:2: error: Missing next for this for block. [unclosed-block]
```

```pcm
// Right
for foo = 1 to 3
    display(foo)  // 1, then 2, then 3
next foo
```

#### `IF` in capitals

`pcm-lint` reads `if`, `then`, `else` and `endif` only in lowercase. An `ENDIF` doesn't close anything. The words of the other blocks can have capitals.

```pcm
// Wrong
foo = 1
IF foo == 1 THEN
    display(foo)
ENDIF
```

```text
job:3: error: Missing endif for this IF block: an if pairs only when written in lower case, so no endif closes it. Write if, then, else and endif in lower case. [unclosed-block]
job:5: warning: This ENDIF is not read as endif: if, then, else and endif are recognized only in lower case, so it closes no block. Write endif. [miscased-if-word]
```

```pcm
// Right
foo = 1
if foo == 1 then
    display(foo)  // 1
endif
```

The second message comes from another check, [miscased `if` word](/docs/lint.md#miscased-if-word-warning).

#### `repeat` on one line

`pcm-lint` takes `until` as the closing word only at the start of its own line. The manual shows the syntax as `repeat DEFINITION until CONDITION`, but it also says to separate the lines with line breaks (2021 manual, p. 1-127).

```pcm
// Wrong
foo = 0
repeat foo = foo + 1 until foo >= 3
display(foo)
```

```text
job:3: error: Missing until for this repeat block. [unclosed-block]
job:3: error: This repeat line has text after repeat. Move it to its own line inside the loop. [text-after-block-word]
```

```pcm
// Right
foo = 0
repeat
    foo = foo + 1
until foo >= 3
display(foo)  // 3
```

#### When you don't get this error

- `pcm-lint` takes any line that starts with `next` or `until` as the closing word, even `nextfoo`. If the name after `next` is wrong, you get [index mismatch](/docs/lint.md#fornext-index-mismatch-error) or [malformed `next`](/docs/lint.md#malformed-next-closer-error) instead.
- If a `for` is inside an `if` and the `endif` comes before any `next`, you get [stray closer](/docs/lint.md#stray-or-wrong-kind-closer-error) instead. A `next` below that `endif` is then reported too.

#### What CALYPSO does

**Observed in CALYPSO:** How much gets skipped depends on where the block is.

- An `IF` block in capitals, outside any other block, stopped the run with `The if condition cannot be calculated without the 'endif' expression.` The lines above it had run, and nothing after it did ([record](/docs/evidence/lint.md#an-if-block-in-capitals)).
- A `repeat` with `until` on the same line, also outside any other block and with no later `until`, stopped the run in the same way, with `The repeat loop cannot be calculated without the 'until' expression.` ([record](/docs/evidence/lint.md#repeat-and-until-on-one-line)).
- A `for` with no `next` inside an `if` gave the warning `The for loop cannot be calculated without the 'next' expression.` CALYPSO skipped the rest of that `if`, and the script went on after `endif` ([record](/docs/evidence/lint.md#a-for-with-no-next-inside-an-if)).
- `FOR`, `REPEAT` and `SELECTCASE` blocks in capitals do close. The `SELECTCASE` and `ENDSELECT` lines each warn `Incorrect syntax`, and the run goes on ([record](/docs/evidence/lint.md#for-repeat-and-selectcase-in-capitals)).

**Not verified:**

- A lowercase `if` with no `endif`, a `selectCase` with no `endSelect`, or a `for` with no `next` outside any other block may not be skipped the same way.
- If an `if` or `repeat` with no closing word is inside another block, CALYPSO may skip more than the rest of that block.
- If a later line has the `until`, CALYPSO may skip the text after `repeat`.
- CALYPSO may not read `nextfoo` as `next foo`, and may not take `untilfoo` as the closing word.

### `for`/`next` index mismatch (error)

Check name: `next-index-mismatch`

The name after `next` is not the index of the loop. The index is the name after `for`. Write the same name in both places, with the same capitals.

```pcm
// Wrong: the loop counts with foo
for foo = 1 to 3
    display(foo)
next bar
```

```text
job:4: error: Expected index foo after next to match this for block. [next-index-mismatch]
```

```pcm
// Right
for foo = 1 to 3
    display(foo)  // 1, then 2, then 3
next foo
```

If one loop is inside another, close the inner one first. If the two `next` lines are swapped, you get this error twice.

**Documented:** `next` with the loop's index adds the step to it after each pass (2021 manual, pp. 1-125–1-126).

**Not verified:** With a different name after `next`, CALYPSO may count with that name instead of the index.

### Malformed `next` closer (error)

Check name: `malformed-next`

The line that closes the `for` loop must be `next` and the index, and nothing else (2021 manual, pp. 1-125–1-126). Yours has no index, or has more or other text after `next`.

```pcm
// Wrong: no index
for foo = 1 to 3
    display(foo)
next
```

```text
job:4: error: A bare next closes this for block, so the loop variable is lost and the run aborts. Name the loop index after next. [malformed-next]
```

```pcm
// Right
for foo = 1 to 3
    display(foo)  // 1, then 2, then 3
next foo
```

#### A name that starts with `next`

Inside a `for` loop, `pcm-lint` takes every line that starts with `next` as the closing line, even a line that sets a parameter such as `nextValue`. Use another name.

```pcm
// Wrong
for foo = 1 to 3
    nextValue = foo * 2
next foo
```

```text
job:3: error: The text after next is not a single index name, so the index name is broken. Name the loop index after next. [malformed-next]
```

```pcm
// Right
for foo = 1 to 3
    bar = foo * 2
next foo
display(bar)  // 6
```

#### What CALYPSO does

**Observed in CALYPSO:** A `next` without the index ends the whole run, not only the loop.

- CALYPSO warned that the index is not defined, and then showed an unhandled-exception error. The lines after the loop did not run. In a second run, the message came back until the run was canceled ([record](/docs/evidence/lint.md#a-bare-next)).
- `nextstep=0` closed a `for` loop, and all passes ran. The index was lost: reading it after the loop gave a warning that it is not defined, and the value `9999` ([record](/docs/evidence/lint.md#text-stuck-to-next)).
- Outside any loop, `nextstep=0` gave no warning, and the run went on ([record](/docs/evidence/lint.md#a-name-that-starts-with-next-outside-a-loop)).

**Not verified:** What CALYPSO does with more text after a space, as in `next foo bar`.

### `step 0` (warning)

Check name: `zero-step`

With `step 0`, the index never gets any closer to the end value. Use another step, or leave `step` out to count up by 1.

```pcm
// Wrong
for foo = 2 to 8 step 0
    display(foo)
next foo
```

```text
job:2: warning: step 0 adds nothing to the index. Use a nonzero step. [zero-step]
```

```pcm
// Right
for foo = 2 to 8 step 3
    display(foo)  // 2, then 5, then 8
next foo
```

**Documented:** The step is what CALYPSO adds to the index each time, so a step of 0 adds nothing (2021 manual, pp. 1-125–1-126).

- `pcm-lint` looks only for a written `0`. It doesn't warn about `step 0.0`, or about `step foo` when `foo` is 0. Check such a step yourself.
- **Not verified:** The loop may never end.

### Reversed `for` range (warning)

Check name: `reversed-for-range`

The loop starts above its end value and counts up, so its lines never run. To count down, add a negative step. If you meant to count up, swap the two values.

```pcm
// Wrong
for foo = 3 to 1
    display(foo)
next foo
```

```text
job:2: warning: This for range 3 to 1 starts above its end and has no step, so the index counts up and the loop body never runs. Swap the start and end values, or count down with a negative step. [reversed-for-range]
```

```pcm
// Right
for foo = 3 to 1 step -1
    display(foo)  // 3, then 2, then 1
next foo
```

If you wrote a positive step, as in `for foo = 10 to 2 step 2`, the message names it.

**Observed in CALYPSO:** With the start above the end, the lines in the loop ran only when the step was negative.

- `for i=5 to 1` ran no pass, and the script went on after `next` ([record](/docs/evidence/lint.md#a-start-above-the-end-without-a-step)).
- `for i = 5 to 1 step 2` ran none either, and no warning appeared ([record](/docs/evidence/lint.md#a-start-above-the-end-with-a-positive-step)).
- `for i = 8 to 2 step -3` counted down and ran three passes ([record](/docs/evidence/lint.md#counting-down)).

`pcm-lint` compares only plain numbers, with or without a sign. If the start, end or step is a name, a call or in parentheses, you get no warning.

### `next` with no open `for` (error)

Check name: `next-without-for`

This `next` has no `for` loop to close. Remove it, or add the `for` line that it belongs to.

```pcm
// Wrong: no for above it
foo = 1
if foo == 1 then
    display(foo)
    next foo
endif
```

```text
job:5: error: This next closes no open for loop. Remove it or add the loop it should close. [next-without-for]
```

```pcm
// Right
foo = 1
if foo == 1 then
    display(foo)  // 1
endif
```

`pcm-lint` ignores the extra `next` and still pairs the `endif` with its `if`.

- If the `if` is itself inside a `for` loop, the `next` gets a [stray closer](/docs/lint.md#stray-or-wrong-kind-closer-error) error instead.
- `pcm-lint` reads `next = 1` outside a loop as setting a parameter called `next`, so it draws no error. With `--extra-warnings` you get [keyword used as a name](/docs/lint.md#keyword-used-as-a-name-warning).

**Observed in CALYPSO:** Outside any block, CALYPSO reads such a line as the name of a parameter and goes on with the next line ([record](/docs/evidence/lint.md#next-with-no-for)). A `next` alone gives the warning `Parameter: next is not defined.` With a name after it, the warning names the whole line.

### Loop index reassigned (warning)

Check name: `loop-index-reassigned`

A line inside the loop changes the loop's index, so the number of passes can change. Use another name for your calculation.

```pcm
// Wrong
for foo = 1 to 5
    foo = foo + 1
    display(foo)
next foo
```

```text
job:3: warning: The loop index foo is reassigned in the body; the linter cannot verify how that changes the iteration. Use a different variable for calculations in the body. [loop-index-reassigned]
```

```pcm
// Right
for foo = 1 to 5
    bar = foo + 1
    display(bar)  // 2, then 3, 4, 5 and 6
next foo
```

If you meant to skip values, use `step`.

**Observed in CALYPSO:** Changing the index changes how often the loop runs.

- With a line that added 1 to the index, `for i = 1 to 5` ran three times instead of five ([record](/docs/evidence/lint.md#an-index-that-changes-in-the-loop)).
- With a loop from 1 to 3 inside a loop from 1 to 2, and the same index in both, the outer loop ran once instead of twice ([record](/docs/evidence/lint.md#two-loops-with-the-same-index)). `pcm-lint` doesn't warn about that, so give each loop its own index.

These lines draw no warning:

- `Foo = 1` in a loop over `foo`, because a different capital makes a different name (2021 manual, p. 1-60).
- `foo[2] = 1`, because it sets an element and not the index.

### `for`-header split (warning)

Check name: `for-header-split`

`pcm-lint` cuts a `for` line at the first `to` and the first `step`, in small letters or capitals. In your line, one of them is inside a name or a quoted *String*. The loop doesn't get the index, start, end or step you wrote. Use a name without `to` or `step` in it.

```pcm
// Wrong: maxSteps has "Step" in it
maxSteps = 3
for foo = 1 to maxSteps
    display(foo)
next foo
```

```text
job:3: warning: This for header's split at the first to and the first step anywhere in the line lands inside a name or quoted text, so the loop does not get the index, start, end and step as written. Rename the name or text that holds the keyword's spelling. [for-header-split]
```

```pcm
// Right
bar = 3
for foo = 1 to bar
    display(foo)  // 1, then 2, then 3
next foo
```

**Observed in CALYPSO:** CALYPSO cuts the first two lines below in the middle of a name too ([record](/docs/evidence/lint.md#for-line-cut-inside-a-name)). It reads the third one as you would expect, although it has no spaces ([record](/docs/evidence/lint.md#for-line-without-spaces)).

- With `for foo = 1 to maxSteps`, it warns that `max` and `s` are not defined. The loop runs once instead of three times.
- With `for total = 1 to 3`, it warns `Parameter: tal is not defined.` and `Error in 'for' loop: incorrect start value  .` The loop never runs.
- `for i=1to5step2` runs three times, the same as with spaces.

These lines draw the `pcm-lint` warning too:

<!-- docscheck-not-a-script: single for lines, without their next -->
```text
for tool = 2 to 8
for stop = 1 to 5
for i = auto to 5
for stepLimit = 1 to 5
for i = "to" to 5
```

- A name that starts with `to` right after the real `to` draws no warning, as in `to total`. The same goes for `step stepSize`.
- `pcm-lint` doesn't need a space between `to` or `step` and a number, bracket, quote or sign. `for i=1to5step2` draws no warning.
- A letter right next to `to` or `step` makes it part of a name. `for i=1ton` draws the warning, so write `for i = 1 to n`.
- While a line has this warning, `pcm-lint` doesn't check what else is in that `for` line. Run it again after you fix the name.

**Not verified:**

- CALYPSO may treat the five lines in the list above differently from the two it was seen to cut.
- CALYPSO may not read `to` or `step` without a space beside a quote, a square bracket, a plus sign, or a number such as `1.5`, `.5` or `1e-5`.

### Malformed `for` header (error)

Check name: `malformed-for-header`

Something is missing in the `for` line, or there is too much in it. Write it as `for index = start to end`, with `step` and a number after it if you need one.

```pcm
// Wrong: no =
for foo 1 to 5
    display(foo)
next foo
```

```text
job:2: error: This for header does not start with an index name and =. Write the header as for index = start to end, with an optional step increment. [malformed-for-header]
```

```pcm
// Right
for foo = 1 to 5
    display(foo)  // 1, then 2, 3, 4 and 5
next foo
```

**Documented:** The manual gives this one form: `for index=start to end [step]` (2021 manual, pp. 1-125–1-126).

These lines draw the error too:

<!-- docscheck-not-a-script: single for lines, without their next -->
```text
for foo = to 5                   no start value
for foo = 1 to                   no end value
for foo = 1 5                    no to
for foo = 1 to 5 bar             text after the end value
for foo = 1 to 5 step 1 step 2   a second step
```

- The message names only the first fault in the line. Run `pcm-lint` again after you fix it.
- If a bracket is missing, a number has a comma, or [`to` or `step` is inside a name](/docs/lint.md#for-header-split-warning), you get the finding for that instead.
- **Not verified:** With a `for` line like these, the loop may not run at all.

### Malformed condition (error)

Check name: `malformed-condition`

CALYPSO needs one complete expression after `if`, `until` or `selectCase` (2021 manual, pp. 1-126–1-129). In yours, a value or an operator is missing, or there is text that doesn't belong there. Look at both sides of each operator.

```pcm
// Wrong: nothing between > and then
foo = 4
if foo > then
    display(foo)
endif
```

```text
job:3: error: The condition of this if header, foo >, is not one expression. Write the condition as one expression, such as count > 0. [malformed-condition]
```

```pcm
// Right
foo = 4
if foo > 3 then
    display(foo)  // 4
endif
```

These lines draw the error too:

<!-- docscheck-not-a-script: single first or last lines of blocks -->
```text
if > 0 then                  nothing before >
if foo > 0 foo < 3 then      no operator between the two comparisons
if foo > 0 & foo < 3 then    & instead of and
if not then                  nothing after not
selectCase foo bar           two names
```

#### `until = 3` inside a `repeat`

Inside a `repeat` loop, a line that starts with `until` closes the loop. It can't set a parameter called `until`. If you meant to compare, write what you compare: `until foo == 3`.

```pcm
// Wrong
repeat
    foo = 3
until = 3
```

```text
job:4: error: The condition of this until line, = 3, is not one expression. Write the condition as one expression, such as count > 0. Inside a repeat this line closes the loop; to assign a value, use a name other than until. [malformed-condition]
```

```pcm
// Right
repeat
    foo = 3
until foo == 3
```

#### What CALYPSO does

**Observed in CALYPSO:** It does not always warn you.

- `if > 0 then` gave no warning, and the lines after `else` ran ([record](/docs/evidence/lint.md#if-with-nothing-before-the-operator)).
- `until = 3` gave the warning `Error in repeat loop: PCM condition = 3 does not supply a boolean value.` The loop ended after one pass ([record](/docs/evidence/lint.md#until-with-nothing-before-the-equals-sign)).

**Not verified:** What CALYPSO does with the other lines above.

#### When you get another finding instead

- One `=` where `==` belongs, as in `if foo = 1 then`: [single `=` in a condition](/docs/lint.md#single--in-a-condition-error).
- Two operators written together, as in `><`: [merged operator characters](/docs/lint.md#merged-operator-characters-error).
- A number with a comma: [decimal comma](/docs/lint.md#decimal-comma-error).
- A missing bracket: [unbalanced group](/docs/lint.md#unbalanced-group-error).
- A closing bracket too many: [surplus closer](/docs/lint.md#surplus-closer-warning), only with `--extra-warnings`.
- `THEN` in capitals: [miscased `if` word](/docs/lint.md#miscased-if-word-warning).
- No condition at all: [malformed block header](/docs/lint.md#malformed-block-header-error).

### Malformed block header (error)

Check name: `malformed-block-header`

The line has text after `then`, or `if`, `until` or `selectCase` stands there with nothing to test.

**Documented:** An `if` line has the condition between `if` and `then`, and the lines to run follow below it. `until` needs a condition, and `selectCase` needs a value to test (2021 manual, pp. 1-126–1-129).

#### Text after `then`

Move the text to its own line. A comment after `then` is fine.

```pcm
// Wrong
foo = 4
if foo >= 3 then foo = 0
endif
```

```text
job:3: error: This if line has text after then. Move it to its own line inside the block. [malformed-block-header]
```

```pcm
// Right
foo = 4
if foo >= 3 then
    foo = 0
endif
display(foo)  // 0
```

Put `endif` on its own line too. In `if foo >= 3 then foo = 0 endif`, the `endif` closes nothing, so you also get [missing block terminator](/docs/lint.md#missing-block-terminator-error).

#### Nothing to test

Write the condition or the value on the same line as the word.

```pcm
// Wrong
foo = 0
repeat
    foo = foo + 1
until
```

```text
job:5: error: The until statement is missing its condition. [malformed-block-header]
```

```pcm
// Right
foo = 0
repeat
    foo = foo + 1
until foo >= 3
display(foo)  // 3
```

The messages for the other two are `The if statement is missing its condition.` and `The selectCase statement is missing its test expression.`

`pcm-lint` ends the condition at the first `then`, even inside a name. That is why `if thenFoo == 1 then` draws this error. If `then` comes later in the name, as in `if strengthen == 1 then`, you get no warning, and `pcm-lint` checks only the part before it. Keep `then` out of the names in an `if` line.

**Not verified:** What CALYPSO does with any of these lines.

### Text after a block word (error)

Check name: `text-after-block-word`

`else`, `endif` and `repeat` must stand alone on their line. Move the text after them to a line of its own. A comment can stay.

The manual has no `else if`. To test a second condition, put a whole `if` with its own `endif` below `else`, as the manual's example does (2021 manual, pp. 1-126–1-127).

```pcm
// Wrong
foo = 2
if foo == 1 then
    display("one")
else if foo == 2 then
    display("two")
endif
```

```text
job:5: error: This else line has text after else. Move it to its own line inside the else branch. [text-after-block-word]
```

```pcm
// Right
foo = 2
if foo == 1 then
    display("one")
else
    if foo == 2 then
        display("two")  // two
    endif
endif
```

The other two words work the same way:

```pcm
// Wrong
foo = 0
repeat foo = foo + 1
until foo >= 3
if foo == 3 then
    display(foo)
endif foo = 0
```

```text
job:3: error: This repeat line has text after repeat. Move it to its own line inside the loop. [text-after-block-word]
job:7: error: This endif line has text after endif. Move it to its own line after the block, or remove it. [text-after-block-word]
```

```pcm
// Right
foo = 0
repeat
    foo = foo + 1
until foo >= 3
if foo == 3 then
    display(foo)  // 3
endif
foo = 0
```

**Observed in CALYPSO:** The text after `else` did not run. In an `if` with a false condition, the line `else v039 = 0` left `v039` at 7, and no warning appeared ([record](/docs/evidence/lint.md#text-after-else)).

- If the `until` is on the `repeat` line, and no later line has one, the loop is never closed, and you also get [missing block terminator](/docs/lint.md#missing-block-terminator-error).
- `pcm-lint` doesn't look for other mistakes in the text after the word. Run it again after you move the text.
- If an `else` or `endif` doesn't belong to an open `if`, you get [stray closer](/docs/lint.md#stray-or-wrong-kind-closer-error) instead. With capitals, as in `Else`, you get [miscased `if` word](/docs/lint.md#miscased-if-word-warning).
- **Not verified:** CALYPSO may ignore the text after `endif` and `repeat` too.

### `caseElse` with no `case` (error)

Check name: `case-else-without-case`

The `selectCase` block has a `caseElse` but no `case` before it, so there is nothing to choose from. Add at least one `case` above the `caseElse`. If you don't need one, take the lines out of the `selectCase` block.

```pcm
// Wrong
foo = 4
selectCase foo
    caseElse
        display("other")
endSelect
```

```text
job:3: error: This selection has no case branch, so only its caseElse can run. Add at least one case. [case-structure]
job:4: error: No case precedes this caseElse, so only the default can run. Add at least one case before caseElse. [case-else-without-case]
```

```pcm
// Right
foo = 4
selectCase foo
    case 1, 2
        display("low")
    caseElse
        display("other")  // other
endSelect
```

The first message comes from the next check, [case structure](/docs/lint.md#case-structure-error). Both go away when you add a `case`.

**Documented:** `caseElse` is for values that no `case` matches (2021 manual, p. 1-128). Without a `case`, that is every value.

**Not verified:** CALYPSO may warn about such a block.

### Case structure (error)

Check name: `case-structure`

The lines of a `selectCase` block are in the wrong order, or one of them has too little or too much in it. The order is `selectCase`, then each `case` with its lines, then `caseElse` with its lines if you need it, then `endSelect` (2021 manual, pp. 1-128–1-129).

#### A `case` after `caseElse`

`caseElse` must be the last branch. Move the other branches above it.

```pcm
// Wrong
foo = 5
selectCase foo
    case 1, 2
        display("low")
    caseElse
        display("other")
    case 3 to 6
        display("middle")
endSelect
```

```text
job:8: error: This branch follows caseElse, so it never runs as a branch; caseElse runs when no case matched. Move it before caseElse. [case-structure]
```

```pcm
// Right
foo = 5
selectCase foo
    case 1, 2
        display("low")
    case 3 to 6
        display("middle")  // middle
    caseElse
        display("other")
endSelect
```

#### Text after `caseElse`, or nothing after `case`

`caseElse` stands alone. `case` needs at least one value, range or comparison.

```pcm
// Wrong
foo = 5
selectCase foo
    case
        display("low")
    caseElse foo
        display("other")
endSelect
```

```text
job:4: error: This case line has no match list. Write at least one value, range, or is-comparison to match. [case-structure]
job:6: error: This caseElse carries text after it; the documented form is caseElse alone. Remove the text. [case-structure]
```

#### A line above the first `case`

Every line in the block belongs to a `case` or to `caseElse`. Move this one into a branch, or above `selectCase`.

```pcm
// Wrong
foo = 5
selectCase foo
    bar = 0
    case 3 to 6
        bar = 1
endSelect
```

```text
job:4: error: This statement sits directly in a selectCase block, outside every case branch. Move it into a case or caseElse branch. [case-structure]
```

#### No `case` at all

Add at least one `case`, or remove the block.

```pcm
// Wrong
foo = 5
selectCase foo
endSelect
```

```text
job:3: error: This selection has no case branch, so only its caseElse can run. Add at least one case. [case-structure]
```

#### What CALYPSO does

**Observed in CALYPSO:** A `case` after `caseElse` was not a branch any more ([record](/docs/evidence/lint.md#a-case-after-caseelse)). The value was 1, so the lines of `caseElse` ran. Then CALYPSO went on into the `case 2` line, warned `Parameter: case 2 is not defined.` and ran the line below it too.

**Not verified:** What CALYPSO does with the other mistakes in this section.

A `case` or `caseElse` outside any `selectCase` block is a [stray closer](/docs/lint.md#stray-or-wrong-kind-closer-error).

### Reversed case range (error)

Check name: `reversed-case-range`

The range in this `case` starts with the higher value. Swap the two values.

```pcm
// Wrong
foo = 5
selectCase foo
    case 6 to 3
        display("middle")
endSelect
```

```text
job:4: error: This case range 6 to 3 runs from the higher value to the lower one; ranges are written from lower to higher. Swap the two values. [reversed-case-range]
```

```pcm
// Right
foo = 5
selectCase foo
    case 3 to 6
        display("middle")  // middle
endSelect
```

**Documented:** The smaller value must be on the left of `to` (2021 manual, p. 1-128).

- `pcm-lint` compares only plain numbers. It doesn't check a range with names, parentheses or *Strings*, such as `case "Part5" to "Part1"`.
- **Not verified:** What CALYPSO does with a range written the wrong way around.

### Duplicate case value (warning)

Check name: `duplicate-case-value`

A literal value an earlier case in the same selection already matches:

```pcm
selectCase size
case 1, 2
    result = 1
case 2, 3
    result = 2
endSelect
```

```text
job:4: warning: The case value 2 is already matched by an earlier case in this selection, and only the first match runs. Remove the duplicate. [duplicate-case-value]
```

**Documented:** cases are tried in order and only the first match runs (`selectCase_endSelect`, pp. 1-128–1-129), so the later duplicate can never match — it is legal, hence a warning.

The values are compared as written: plain numbers and quoted strings, exactly, case-sensitively for text. A nested selection keeps its own value set.

### Case comparison without `is` (error)

Check name: `case-comparison-without-is`

A `case` match starts with a comparison operator, `<`, `>`, or `=`, but has no `is` before it:

```pcm
selectCase weight
case >= 5
    result = 1
case = 3
    result = 2
endSelect
```

```text
job:2: error: This case match >= 5 starts with a comparison operator but has no is, so it is not written as a comparison. Write it as is >= 5. [case-comparison-without-is]
job:4: error: This case match = 3 starts with a comparison operator but has no is, so it is not written as a comparison. Write it as is == 3. [case-comparison-without-is]
```

**Documented:** a case's matches are exact values, ranges written with `to`, or comparisons written with `is`, such as `is >= 5` (`selectCase_endSelect`, pp. 1-128–1-129). A match that starts with a comparison operator is none of the three. A run showed that such a match never matches: in `selectCase 7`, the branch under `case >= 5` did not run, and the run warned `'case  >= 5' has been used incorrectly.` (two blanks, as shown), while the same block written `case is >= 5` ran its branch (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17). What CALYPSO does with a match that starts with `<` or `=` is unverified (not verified on an installed 2021 build).

The fix writes the comparison with `is`. A lone `=` becomes `==`, the equality operator, so `case = 3` is fixed to `is == 3`; writing the value alone, `case 3`, matches the same way. Inside an open `selectCase`, `case = 1` is a case line with the match `= 1`, so it draws this error; outside one, it is an assignment (see [keyword used as a name](#keyword-used-as-a-name-warning)). The check reports the first such match on a case line. An `is` comparison is silent in any case of `is`, and so is an operator inside quoted text, as in `case "<5"`. A match whose operator characters spell no operator, such as `case >< 3`, keeps the [merged-operator](#merged-operator-characters-error) error alone.

Default because the written characters decide it: the documented comparison form is written with `is`.

### Quoted comma in a case list (warning)

Check name: `quoted-comma-in-case`

Quoted text in a `case` match list holds a comma:

```pcm
selectCase code
case "a,b"
    result = 1
endSelect
```

```text
job:2: warning: The quoted text "a,b" in this case's match list holds a comma, which separates two matches when quoted characters are counted. Put the text in a parameter before the selectCase, as in text = "a,b", and match the parameter. [quoted-comma-in-case]
```

**Linter-only:** the parser splits a case's match list at commas outside quoted text ([selectCase](grammar.md#selectcase-case-caseelse-endselect)), so `"a,b"` is one match here. The check reports a list that has that reading only because its quoted commas are skipped, and that is checkable in this repository. The manual separates a case's matches with commas but states no rule for a comma inside quoted text, so the defect claim cannot be stated against it, and the check ships as a warning. A run showed that CALYPSO splits the list at the quoted comma too: in `selectCase "a,b"`, the branch under `case "a,b"` did not run, and the run warned twice that a closing quote is missing (once at `a`, once at the end of the line) and once that a parameter named `b"` is not defined. The same block written with `"ab"` ran its branch (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17).

Quoted matches without a comma, such as `case "a", "b"`, are silent, and so is quoted text with a comma outside a case list, such as `label = "a,b"`: that is the shape the message's fix writes. A quoted comma inside a call in the list, as in `case len("a,b")`, is reported too. The check reports the first such literal on a case line, after the line's errors.

Default because the written characters decide it, and quoted text without a comma stays silent.

### Stray or wrong-kind closer (error)

Check name: `stray-closer`

A closer or branch keyword that closes no open block, or closes a block of another kind. The parsed nesting names both sides:

```pcm
if ready then
for bin = 1 to 2
endif
next bin
```

```text
job:3: error: This endif closes the for block opened at line 2. Close each block with its own closing keyword. [stray-closer]
job:4: error: This next closes no open for loop. Remove it or add the loop it should close. [next-without-for]
```

Once the `endif` has closed the `for`, no `for` is open, so the `next` closes nothing and draws the [`next` with no open `for` error](#next-with-no-open-for-error), wherever it falls in the script. It never closes the `if` around it.

A closer with nothing open at all names itself instead:

```pcm
endif
```

```text
job:1: error: This endif closes no open block. Remove it or add the block it should close. [stray-closer]
```

The same check covers an `else` with no open `if`, a second `else` for one `if`, an `endSelect` or `until` with no open block of their own kind, and a `case` or `caseElse` with no open `selectCase`.

A closing or branch word followed by a lone `=` is a closer only while a block of its own kind is open. Otherwise the line is an ordinary assignment, and this check stays silent on it:

```pcm
until = 3
if ready then
    case = 1
endif
```

Neither line is a stray closer: no `repeat` is open at line 1 and no `selectCase` at line 3, so the linter reads both as assignments to parameters named `until` and `case`. CALYPSO read such lines the same way at the top level of a script: with no block open, `until = 3` stored `3`, and `case = 1`, `next = 1`, `else = 1`, `endif = 1`, `then = 1`, `caseElse = 1` and `endSelect = 1` each stored `1`, with no dialog (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17). A closing word assigned inside a block of another kind, such as `case = 1` inside an `if`, was not part of that run. The [keyword-used-as-a-name](#keyword-used-as-a-name-warning) warning flags such names behind `-x`. A bare stray closer, or one carrying a condition or a match list (`endif`, `until x > 3`, `case 1`), is still reported here.

An `until` with no open `repeat` closes no open block whether it is bare or carries a condition, and the bare shape is also the [malformed-header check](#malformed-block-header-error)'s fourth form — so that one line draws both findings:

```pcm
until
```

```text
job:1: error: The until statement is missing its condition. [malformed-block-header]
job:1: error: This until closes no open block. Remove it or add the block it should close. [stray-closer]
```

An `until` that pairs with its own `repeat` — even bare — draws the missing-condition error alone, and an `until` closing a block of another kind is named as the wrong-kind closer. A `next` with no open `for` has [its own check](#next-with-no-open-for-error).

**Documented:** each block is opened and closed by its own keywords ("PCM functions: Conditions/Loops", pp. 1-125–1-129). That CALYPSO reports a crossed closer is unverified (not verified on an installed 2021 build); the message names the block the closer consumed, which the linter's own parse determines.

Default because the parsed nesting decides it: the tree records which closer consumed which block.

### `elseif` line (error)

Check name: `elseif-line`

A line that leads with `elseif`:

```pcm
if ready then
    pack = true
elseif count > 1 then
    pack = false
endif
```

```text
job:3: error: PCM has no elseif; nest an if inside else to test another condition in the alternative branch. [elseif-line]
```

**Documented:** to test another condition in the alternative branch, nest a separate `if` inside `else` (`if_else_endif`, pp. 1-126–1-127); `elseif` is not a documented form.

Default because the shape cannot be what the author meant under the documented control flow.

### Miscased `if` word (warning)

Check name: `miscased-if-word`

A word of the `if` block written in another case: an `EndIf` or `ENDIF`, an `Else` or `ELSE`, or a `Then` or `THEN` in an `if` header. The linter reads `if`, `then`, `else` and `endif` only in exact lower case, so each spelling misses what its author meant:

```pcm
if ready Then
    total = 1
ELSE
    total = 2
EndIf
endif
```

```text
job:1: warning: This Then is not read as then: if, then, else and endif are recognized only in lower case, so the condition runs on to the end of the line. Write then. [miscased-if-word]
job:3: warning: This ELSE is not read as else: if, then, else and endif are recognized only in lower case, so it starts no else branch. Write else. [miscased-if-word]
job:5: warning: This EndIf is not read as endif: if, then, else and endif are recognized only in lower case, so it closes no block. Write endif. [miscased-if-word]
```

The `ELSE` line starts no branch, so `total = 2` stays in the first branch. The `EndIf` closes nothing, so the `endif` on line 6 closes the `if`. A miscased `then` is reported only when it is a whole word outside quoted text: `if a == "THEN"` and `if Thenceforth` are silent.

**Linter-only:** the parser reads the four words only in exact lower case and every other block word in any casing ([Statement forms](grammar.md#statement-forms)), and that is checkable in this repository. The manual describes PCM syntax as case-sensitive ("PCM syntax", p. 1-60) but states no rule for these spellings, so the check ships as a warning.

A run showed what three of the spellings do (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17). An `ELSE` between `if 1 == 1 then` and `endif` started no branch: the line under it ran as part of the true branch, and the `ELSE` line warned that a parameter named `ELSE` is not defined. An `IF true THEN` block closed by `ENDIF` stopped the run when the block was reached, with the dialog `The if condition cannot be calculated without the 'endif' expression.`, after the lines before the block had run. And `if 1 == 1 Then` ran its body after one warning that a parameter with an empty name is not defined, so a miscased `then` does not by itself make the condition false. What CALYPSO does with a `Then` after a false condition, or with an `EndIf` closing a lower-case `if`, is unverified (not verified on an installed 2021 build).

A miscased `else` or `endif` line is a command line to the parser, so it draws this warning alone: `ENDIF extra` and `Else total = 0` are not also judged as expressions or assignments. A miscased `if` opener draws the [missing-terminator](#missing-block-terminator-error) error instead, because it never pairs. A miscased word followed by a lone `=`, such as `ENDIF = 1`, is an assignment to a name and stays silent here. The `-x` [keyword-prefix](#keyword-prefix-name-warning) warning names the overlap.

Default because the written spelling decides it, and the lower-case words stay silent.

### `goto` without one destination (warning)

Check name: `malformed-goto`

A `goto` line that carries no destination, or more than one token after the keyword:

```pcm
goto
```

```text
job:1: warning: A goto needs exactly one destination: a label name or a number. Write the destination after goto. [malformed-goto]
```

**Linter-only:** the manual does not describe `goto`; the [control-flow reference](reference/control-flow.md#jump-with-goto) describes the forms, and the defect claim cannot yet be stated against the manual, so the check ships as a warning.

The destination is label text, never an expression: any one token with no blank in it, punctuation included. A `goto` with more than one such token draws this warning alone. A one-token destination such as `goto list(1` or `goto list["x"]` is never read for grouping, index, or call-name findings; when no label spells it, it draws [`goto` with no label](#goto-with-no-label-error) instead.

Default-on because the shape is unambiguous; the warning kind follows the missing manual rule, not the certainty of the shape.

### `goto` with no label (error)

Check name: `unknown-label`

A `goto` names a destination that no label in the script spells exactly. Matching includes case and leading zeros, so `goto Done` does not find `done:`, and `goto 020` does not find `20`:

```pcm
state = "Ready"
goto packdone
state = "Waiting"
packDone:
message(state)
```

```text
job:2: error: This goto names packdone, but the label at line 4 is packDone, and a jump matches label text exactly, case included. Write goto packDone, or rename the label. [unknown-label]
```

Labels take the reference's two forms (see the [grammar](grammar.md#goto-and-labels)), so `goto 5KM` finds the label `5KM` and `goto i=5` finds `i=5:`. When no label differs only in case, the message says that no label has the text: `This goto names done, but no label in the script has that text. Add the label at the top level, or correct the destination.`

**Linter-only:** the [control-flow reference](reference/control-flow.md#jump-with-goto) defines a jump's target as a label with exactly the destination's text, so a destination that no label spells is outside that form. The finding rests on the text alone and makes no claim about the run. What CALYPSO does with such a jump is unverified (not verified on an installed 2021 build).

Labels are searched at every depth: a destination whose label exists only inside a block draws the [label-in-a-block](#goto-to-a-label-in-a-block-warning) warning instead. A `goto` with no destination or more than one draws only [`goto` without one destination](#goto-without-one-destination-warning).

Default because the written destination and labels decide it.

### Label that looks like an assignment (error)

Check name: `assignment-shaped-label`

A jump label whose text holds an `=`. The line reads like an assignment, but it is a label, so it runs nothing and stores nothing. Both label forms count: one word before a final colon, as in `i=5:`, which is the label `i=5`, and one token with no blank in it that starts with a digit, as in `5KM=K*10`, which is one label kept whole:

```pcm
i=5:
5KM=K*10
goto j=2
j=2:
```

```text
job:1: error: This line is the jump label i=5, so it assigns nothing. To assign, drop the colon. [assignment-shaped-label]
job:2: error: This line is the jump label 5KM=K*10, so it assigns nothing: a parameter name cannot start with a digit. To assign, use a target name that starts with a letter. [assignment-shaped-label]
```

A `goto` anywhere in the script that spells the label exactly, as `goto j=2` does on line 3, shows the label is meant, and the check yields. A `goto` that differs in case does not: it draws [`goto` with no label](#goto-with-no-label-error), and the label still draws this error. Labels with other punctuation, such as `a[1]:` or `x.y:`, stay silent (see the [grammar](grammar.md#goto-and-labels)). A digit-led line with a blank in it, such as `5 KM = K * 10`, is an assignment, and takes the [invalid assignment target](#invalid-assignment-target-error) error instead.

**Observed in CALYPSO:** `u2i=5:` ran without a dialog and left no parameter `u2i` defined, and `5KM=addToFile(…)` wrote nothing, while `5 KM=addToFile(…)` ran its value and warned (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17).

Default because the line cannot store what it spells however the script runs, and the fix is one character or one name.

### `goto` to a label in a block (warning)

Check name: `goto-into-block`

A `goto` names a label that exists, but every label with that text sits inside a block the jump cannot reach:

```pcm
goto retry
for i = 1 to 3
    retry:
    x = i
next i
```

```text
job:1: warning: The label retry at line 3 is inside the for at line 2, so this goto cannot reach it: a jump finds a label after it in its own block or an enclosing one, or at the top level. Move the label to the top level, or put the jump before it in the same block. [goto-into-block]
```

A pending jump skips statements until a label with its text, and it does not enter a block it skips. It finds the first such label after it in its own block or in a block that encloses it, then on a later pass an earlier label in the loop body it runs in, and otherwise the first top-level label, by starting the script again. A label in the other branch of the jump's `if`, in another `case` branch, or in a sibling block cannot catch it. The message names the first label with the destination's text, and the outermost block holding it that the `goto` is not inside.

**Linter-only:** the linter's jump model follows the [control-flow reference](reference/control-flow.md#jump-with-goto). A run confirmed one part of it: a `goto` inside an `if` body landed on the label after it in that same body, not on a label with the same text after the `endif` (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17). That a pending jump does not enter a block to look for a label is stated there as unverified. The manual does not describe jumps, so the check ships as a warning (not verified on an installed 2021 build).

A forward jump to a label later in the same branch, and a jump back to a label earlier in the same loop body, are silent. When a block holding the label never reaches its closer, the [missing-terminator error](#missing-block-terminator-error) reports that block and this warning stays silent, because the nesting is not the one the author wrote.

Default because the written nesting decides it.

### `goto` misread by a repeated label (warning)

Check name: `goto-repeated-label`

A `goto` jumps back to a label written more than once at the top level, and the copy it lands on is not the nearest one:

```pcm
count = 0
loop:
count = count + 1
if count > 2 then
    goto finish
endif
loop:
goto loop
finish:
```

```text
job:8: warning: This goto lands on the label loop at line 2, not the nearer one at line 7: a jump back finds the first label with that text. Give the two labels different names. [goto-repeated-label]
```

A jump with no matching label after it starts the script again and stops at the first label with its text, so a copy written between that label and the `goto` is passed over. The message names the copy nearest the `goto`.

**Linter-only:** the restart from the top is the [control-flow reference](reference/control-flow.md#jump-with-goto)'s account of a jump to an earlier label. A run confirmed the restart: a jump back to a top-level label ran the lines from that label again, and the lines before the label did not run again (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17). That the jump stops at the first of two copies is unverified (not verified on an installed 2021 build), and the manual does not describe jumps, so the check ships as a warning.

A repeated label that only forward jumps use is silent: each forward jump finds the next copy. A nearer copy inside a block is not counted, because a jump from outside the block does not reach it.

Default because the order of the written labels decides it.

### Backward `goto` with no way out (warning)

Check name: `goto-back-without-exit`

A top-level `goto` jumps back to an earlier top-level label, and no other `goto` sits anywhere between the label and the jump:

```pcm
n = 0
ready:
n = n + 1
message(n)
goto ready
```

```text
job:5: warning: This goto jumps back to the label ready at line 2 with no other goto between them, so nothing can leave the lines between them. Add a conditional goto between them that leaves the loop, or remove the jump. [goto-back-without-exit]
```

The usual loop written with jumps has a conditional `goto` between the label and the jump back, such as `if n > 3 then` / `goto done` / `endif`. Any `goto` with a destination, at any depth between the two lines, counts as a way out, because conditions are not evaluated.

**Linter-only:** the [control-flow reference](reference/control-flow.md#jump-with-goto) says that a jump to an earlier label starts a new pass and skips statements until that label. A run confirmed that with a way out: a conditional `goto` back to a top-level label ran the lines from the label three times, while the lines before it ran once (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17). A run that never ends is no safe check on an installed build, so that the loop without a way out never ends is unverified (not verified on an installed 2021 build), and the check ships as a warning.

A backward `goto` inside an `if`, a loop body, or a `case` branch is silent, and so is one that no path reaches. A call that runs a function the script defines with `defineFunctionStart` is the one way out the check cannot see, if that function's body holds a jump.

Default because the written lines between the label and the jump decide it.

### `goto` out of a `repeat` body (warning)

Check name: `goto-out-of-repeat`

A `goto` inside a `repeat` body names a label that no line of that body can catch:

```pcm
n = 0
repeat
    n = n + 1
    goto out
until n > 3
out:
```

```text
job:4: warning: This goto leaves the repeat at line 2: every later pass skips the body, but the until condition is still tested after each pass, so the loop never ends unless that condition is already true. Put the label after the goto inside the repeat body, or end the loop with its until condition. [goto-out-of-repeat]
```

A pending jump skips the rest of the body, but the `until` condition is still tested at the end of the pass. If the condition is false, the next pass starts with the jump still pending, so the whole body is skipped again and nothing it would change can change. Whether the condition is already true at that test is decided at run time, so the warning names the risk, not a certain hang. The message names the innermost `repeat` the jump leaves.

**Linter-only:** the manual says that a `repeat` loop tests its condition after the definition runs and ends when the condition is fulfilled ("PCM functions: Conditions/Loops," `repeat_until`, p. 1-127). That the test still runs while a jump skips the body is not verified on an installed 2021 build. A run that never ends is no safe check, so the check ships as a warning.

A label later in the same body, or inside a block of the body after the `goto`, catches the jump and is silent. A label earlier in the same body keeps the jump inside the loop, so this check is silent and [`goto` back inside a loop body](#goto-back-inside-a-loop-body-warning) speaks instead. A jump out of a `for` body is silent, and so is a `goto` that no path reaches. A `goto` whose destination no label spells draws [`goto` with no label](#goto-with-no-label-error) alone.

Default because the written nesting of the jump and its labels decides it.

### `goto` back inside a loop body (warning)

Check name: `goto-back-in-loop-body`

A `goto` inside a `for` or `repeat` body names a label that sits earlier in a loop body around it, and no label later in the same pass catches it:

```pcm
n = 0
for i = 1 to 3
again:
    n = n + 1
    if n < 2 then
        goto again
    endif
next i
```

```text
job:6: warning: This goto lands on the label again at line 3 only on the next pass of the for at line 2: the rest of this pass is skipped, and the index steps before the label runs. On the last pass the jump leaves the loop, and no label outside the loop can catch it, so the script starts again with the jump still pending, skips every line, and may never end. To stay in this pass, put the label after the goto, and add a label after the loop to catch the last pass. [goto-back-in-loop-body]
```

A pending jump only looks forward through the running lines, so it never goes back within the pass. The rest of the body is skipped, the loop advances (a `for` steps its index; a `repeat` tests its `until` condition), and the next pass starts at the label. That happens on every pass that runs the jump. On the last pass no pass is left, so the jump leaves the loop still pending. The message names the loop whose body holds the label, and adds the last-pass sentences only when no label outside that loop body can catch the jump. A label with the same text at the top level, before or after the loop, counts as a catch:

```pcm
for i = 1 to 3
again:
    goto again
next i
again:
```

```text
job:3: warning: This goto lands on the label again at line 2 only on the next pass of the for at line 1: the rest of this pass is skipped, and the index steps before the label runs. To stay in this pass, put the label after the goto. [goto-back-in-loop-body]
```

**Linter-only:** the manual describes `for` and `repeat` loops ("PCM functions: Conditions/Loops," `for_next` and `repeat_until`, pp. 1-125–1-127) but not jumps, and the [control-flow reference](reference/control-flow.md#jump-with-goto) says that a pending jump skips statements until a label with its text. A run showed both (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17). In `for i = 1 to 3`, a jump back to a label at the top of the body, taken once on the first pass, left the body running three times in all, not four: the jump resumed on the next pass. In `for i = 1 to 2`, the same jump taken on the last pass left the loop and landed on a top-level label after it, skipping the line between the loop and that label. That the last pass's jump never ends when no label catches it is unverified (not verified on an installed 2021 build). Whether the jump runs on the last pass is decided at run time, and a run that never ends is no safe check, so the check ships as a warning.

A label later in the same body, or in a block of the body after the `goto`, catches the jump in the same pass and is silent. So is a jump back to a top-level label only, a `goto` that no path reaches, and a `goto` inside a `repeat` that leaves that `repeat` for an earlier label in a loop around it, which [`goto` out of a `repeat` body](#goto-out-of-a-repeat-body-warning) reports alone.

Default because the written nesting of the jump and its labels decides it.

### Unclosed function definition (error)

Check name: `unclosed-function`

A `defineFunctionStart` line opens a function definition that no later `defineFunctionEnd` line closes:

```pcm
defineFunctionStart("SUM")
C = A + B
```

```text
job:1: error: Missing defineFunctionEnd for this function definition; close it with defineFunctionEnd(value) on a line after the function body. [unclosed-function]
```

**Documented:** a script defines its own function between `defineFunctionStart(FunctionName)` and `defineFunctionEnd(ReturnValue)` ("PCM functions: Measurement-specific and measurement plan-specific functions," pp. 1-85–1-87), so a definition with no end does not have the documented form. A run showed that CALYPSO collects them, and for longer than the script: after an unclosed `defineFunctionStart("F37")`, the assignment and file write that followed it never ran, and no dialog appeared. The first line of the next script computed in the same plan was collected too, until that script's `defineFunctionEnd` line closed the definition (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17).

The linter reads an opener as a command line whose value calls `defineFunctionStart`, spelled exactly so, and pairs it with the first later command line whose value calls `defineFunctionEnd` on the opener's own statement level or a level that encloses it. A definition opened inside an `if` and ended after its `endif` is paired. While a definition is open, a second `defineFunctionStart` belongs to its body and is not reported on its own. A `defineFunctionEnd` with no open definition is silent, and so is quoted text that spells either name.

Default because the written lines decide the pairing.

### Function end inside a block (error)

Check name: `function-end-in-block`

A function definition's only later `defineFunctionEnd` sits inside a block the definition's body holds, such as an `if` or its `else` branch, a loop, or a case branch, instead of on the definition's own level:

```pcm
defineFunctionStart("HALF")
if A > 0 then
    E = A / 2
    defineFunctionEnd(E)
endif
```

```text
job:1: error: The defineFunctionEnd at line 4 is inside the if at line 2, so it never closes the function definition opened here, and the lines after it are collected into the function instead of running. Write defineFunctionEnd(value) on the definition's own level instead. [function-end-in-block]
```

**Observed in CALYPSO:** a `defineFunctionEnd` inside a block never closed the definition, and every later line was collected instead of run (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17). After `defineFunctionStart("F26b")` and an `if 1 == 1 then` block holding `defineFunctionEnd(0)`, the assignment and file write after the `endif` never ran, with no dialog, and the first line of the next script computed in the same plan was collected too, so the definition stayed open after the run. The same definition with its end after the `endif` closed, and the lines after it ran. The manual's example writes the end after the body on the definition's own level (pp. 1-85–1-87) but states no rule for an end inside a block. That is why the message states what the run showed: no line after the opener runs, the same outcome as an [unclosed definition](#unclosed-function-definition-error).

The message names the first such end and the outermost block holding it that the opener does not share: an opener in an `if` whose end sits in the `else` branch draws "the else branch of the if", and an end in another case branch names that `case`. An end on the definition's own level after a nested one pairs the definition, and nothing is reported. When the block holding the end never reaches its own closer, the [missing-terminator error](#missing-block-terminator-error) reports that block as well.

Default because the written nesting decides it.

## Assignments and names

### Digit-leading assignment target (error)

Check name: `digit-led-target`

An assignment target starts with a digit, which is not a valid parameter name. Both the plain target and the name before indexed-access brackets are checked. Whatever follows the first digit, the target is reported as written: letters as in `2offset`, a comma as in `2,5`, a period as in `2.5`, or a sign as in `2-offset`.

```pcm
2offset = 4
```

```text
job:1: error: The assignment target 2offset is not a valid parameter name; parameter names cannot start with a digit. Rename the target. [digit-led-target]
```

```pcm
2offset[i] = 4
```

```text
job:1: error: The assignment target 2offset is not a valid parameter name; parameter names cannot start with a digit. Rename the target. [digit-led-target]
```

```pcm
2,5 = 3
```

```text
job:1: error: The assignment target 2,5 is not a valid parameter name; parameter names cannot start with a digit. Rename the target. [digit-led-target]
```

A digit-led line with no blank in it, such as `2,5=3`, is a jump label, not an assignment, so it draws no target error; when it holds an `=`, it draws the [assignment-shaped label](#label-that-looks-like-an-assignment-error) error instead. A digit-led target followed by more tokens, such as `2,5 KM = 1`, takes the [invalid assignment target](#invalid-assignment-target-error) error, and a line that the [first-`=` split](#first--split-error) speaks for, such as `2,5 == 3`, keeps that error alone.

**Documented:** parameter names cannot start with a digit ("What are variables and parameters in PCM?", p. 1-10, and "PCM syntax", p. 1-60).

### Digit-leading operand (error)

Check name: `digit-led-operand`

An operand starts with a number that runs straight into a letter or an underscore, as in `2offset`, `2.5abc`, or `3_a`. A parameter name cannot start with a digit, and a number is digits with at most one decimal point, so the operand is neither. The check reads the same slots as the [second bracket pair](#second-bracket-pair-on-a-name-error) check, case parts included, and reports the first such operand on each line.

```pcm
total = 2offset + 1
scale = 1e5
if count > 3_a then
endif
```

```text
job:1: error: The operand 2offset starts with a digit, so it is not a parameter name. Write a number as digits with at most one decimal point, and start a parameter name with a letter. [digit-led-operand]
job:3: error: The operand 3_a starts with a digit, so it is not a parameter name. Write a number as digits with at most one decimal point, and start a parameter name with a letter. [digit-led-operand]
```

An `e` or `d` between a number and exponent digits is a [number spelling](#number-spelling-inside-an-expression-error), not this shape: `1e5`, as on line 2, and a whole `1e-5` are silent, and a `1e-5` inside a longer expression draws the number-spelling error. Without the exponent digits the letter is like any other, so a bare `1e`, and the `1e` before the spaced sign in `1e - 5`, are digit-leading operands. A number with a comma, such as `2,5abc`, keeps the [decimal-comma](#decimal-comma-error) error, and a second period, as in `2.5.3`, is not this shape. The target outside its index is never evaluated, so a digit-led target such as `2offset = 4` draws the [digit-leading target](#digit-leading-assignment-target-error) error instead. A call's name, as in `2abc(1)`, keeps the [unknown function name](#unknown-function-name-error) error, and a `goto` destination is never read.

**Documented:** parameter names cannot start with a digit ("What are variables and parameters in PCM?", p. 1-10, and "PCM syntax", p. 1-60). The message makes no claim about the value such an operand reads as. A run showed it for a whole value: an assignment of `2offset` stored `2`, dropping the letters without a warning (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17).

Default because the written characters decide it: a number that runs into a letter or an underscore.

### Two-name assignment target (error)

Check name: `two-name-target`

Two names stand where one assignment target belongs, so the line assigns nothing.

```pcm
total count = 3
```

```text
job:1: error: Two names appear where one assignment target belongs, so nothing is assigned. Use a single name as the target. [two-name-target]
```

**Documented:** parameter names contain no blanks ("What are variables and parameters in PCM?", p. 1-10, and "PCM syntax", p. 1-60), so `total count` is not one valid name. That CALYPSO rejects the line as an invalid parameter name is unverified (not verified on an installed 2021 build).

Default because both checks recognize the exact written form: a name that starts with a digit, and two space-separated plain names before one `=`.

### Invalid assignment target (error)

Check name: `multi-token-target`

An assignment target starts with a digit and carries more tokens after it — for example a digit-leading name with a space and an expression on the right. Such a target is not one valid parameter name, so the line assigns nothing.

```pcm
// lint-only fragment: pcm-lint fixture, not a runnable PCM script.
for k = 1 to 2
5 KM = K * 10
next k
x = KM
```

```text
job:3: error: The assignment target 5 KM is not a valid parameter name, so nothing is assigned. Use a single name as the target. [multi-token-target]
```

The defect is the documented naming rule: parameter names cannot start with a digit and contain no blanks ("What are variables and parameters in PCM?", p. 1-10, and "PCM syntax", p. 1-60), so `5 KM` is not one valid name.

**Observed in CALYPSO:** an assignment to a target that is not one valid parameter name — digit-leading with a space, as in `5 rate=rate*10` — warned on every execution of the statement, showed the evaluated right-hand value beside the rejected name, and assigned nothing, so a later read of that name warned that the parameter was undefined and returned the fallback value `9999` (checked on CALYPSO 2021 with **Compute** on an idle scratch plan, 2026-12-08). The same shape inside a running `for` loop has its own observed answer: the line `5 KM=K*10`, between the body's statements and `next`, assigned nothing. The body's own assignment ran on every iteration, while a read of `KM` after the loop hit the undefined-parameter warning and returned the fallback value `9999`: the line never defined the name, which is the assigns-nothing premise this check's message states (checked on the same build and setup). A later run showed that the right-hand side still runs: `5 KM=addToFile(…)` wrote its line to the file and warned `Invalid parameter name! 5 KM  ->  0`, while the same line written `5KM=addToFile(…)`, one token, wrote nothing (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17). The [control-flow page](reference/control-flow.md#jump-with-goto) records the same observation beside the label form it is easy to mistake for: the line has a blank after its digit, so it is not one token and not a label.

The single-token digit-leading target and the two plain names keep their own messages above; this check takes the shapes that reach neither, and the jump-label exemptions — a single-token digit line and a `name:` label — draw no target finding; one that holds an `=` draws the [assignment-shaped label](#label-that-looks-like-an-assignment-error) error. With `--external-params` the advisory also cannot treat the line as an assignment: it reports its per-statement note for the line, and a later read of the name stays a may-read advisory.

Default because the check recognizes the exact written form: a digit-leading target followed by more tokens before one `=`.

### Signed assignment target (error)

Check name: `signed-target`

An assignment target carries a `+` or a `-` outside its index brackets, as in `offset-1 = 3` or `-offset = 1`. In a value or a condition both characters are operators, so no later line can spell that name to read it back: `total = offset-1` reads `offset` minus `1`.

```pcm
offset-1 = 3
-offset = 1
```

```text
job:1: error: The assignment target offset-1 contains -, which an expression always reads as an operator, so no line can read a parameter by that name. Use a name of letters, digits, and underscores. [signed-target]
job:2: error: The assignment target -offset contains -, which an expression always reads as an operator, so no line can read a parameter by that name. Use a name of letters, digits, and underscores. [signed-target]
```

**Linter-only:** the parser reads every `+` and `-` in a value or a condition as an operator, never as part of a name ([Names](grammar.md#names)), so no line the linter accepts can read a name that contains one. The manual documents `+` and `-` as arithmetic operators ("Arithmetic and comparative operators in PCM," p. 1-61), and its naming rule does not mention either character ("What are variables and parameters in PCM?", p. 1-10). Whether CALYPSO stores the value under the written target is unverified (not verified on an installed 2021 build).

A sign inside the index, as in `offsets[i-1] = 2`, belongs to the index expression and stays silent, and so does a sign in the value, including a minus written against the `=` (`offset =-1`). A digit-leading target keeps its own message above when it reaches one, and a line that the [first-`=` split](#first--split-error) speaks for, such as `offset-1 == 3`, keeps that error alone.

Default because the written characters decide it: a `+` or `-` before the `=` and outside the brackets.

### First-`=` split (error)

Check name: `first-equals-split`

The linter splits a command line at its first `=` character, not at an operator token. A quote or an opening parenthesis before that `=` stops the split, and the whole line is one expression. The check reports each line where that cut differs from what the line spells:

```pcm
// lint-only fragment: pcm-lint fixture, not a runnable PCM script.
pieces == 3
pieces >= 3
total = pieces = 3
count(pieces) = 3
```

```text
job:2: error: This line reads as a comparison, but the linter splits a command line at its first =, so it reads as an assignment to pieces. Use == only in a condition; write a single = to assign. [first-equals-split]
job:3: error: The linter splits this line at its first =, inside >=, so the assignment target is pieces >, which is not a parameter name. Use >= only in a condition. [first-equals-split]
job:4: error: This line has a second =. The linter splits an assignment at its first =, so the value pieces = 3 is not one expression. Assign each parameter on its own line. [first-equals-split]
job:5: error: A quote or an opening parenthesis comes before the = on this line, so the linter reads it as one expression, not an assignment. Write the target as a name, or a name with an index, with no quote or parenthesis before the =. [first-equals-split]
```

**Linter-only:** the cut is the [parser's assignment contract](grammar.md#assignment), checkable in this repository. None of these lines is a documented statement as written: the documented assignment form is `name = value` ("PCM syntax," p. 1-60), and equality is written `==` inside a condition, where a single `=` marks assignment ("Arithmetic and comparative operators in PCM," p. 1-61). That `count(pieces) = 3` and an index written with a parenthesis, such as `offsets[abs(pieces)] = 3`, assign nothing in CALYPSO is unverified (not verified on an installed 2021 build).

A run showed that CALYPSO does not read the other two shapes the way the split does. With `pieces` set to `1`, the line `pieces == 2` changed nothing: `pieces` still read `1`, and no dialog appeared. With `total` set to `1` and `pieces` to `2`, the line `total = pieces = 3` stored a non-numeric object description in `total` and left `pieces` at `2`, also without a dialog (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17). So a comparison at statement level is silently dead, and a chained assignment silently stores a wrong value in its first name.

A `==`, `>=`, or `<=` in a value, as in `full = pieces >= 3`, or in a condition is an ordinary operator and stays silent. A minus written against the first `=`, as in `offset =-1`, is the sign of the value: the line is the plain assignment `offset = -1` and stays silent. The check yields a line to the check that already speaks for it. A quoted target index such as `offsets["4"] = 12` keeps the [string-literal-index](#string-literal-as-index-error) error, because dropping the quotes fixes both. An unbalanced line keeps the [unbalanced-group](#unbalanced-group-error) error. The line's other assignment checks stand down, because the target they would read is not the line's target.

Default because the written characters decide it: the position of the first `=`, and whether a quote or `(` comes before it.

### Unterminated string literal (error)

Check name: `unterminated-string`

A line's quotes do not close once its comment is cut.

```pcm
message("ready
label = "A//B"
```

```text
job:1: error: This string literal has no closing quote. [unterminated-string]
job:2: error: The // inside this string starts a comment, so the string has no closing quote. Keep // out of string literals. [unterminated-string]
```

**Documented:** quotes enclose text, and a comment starts with `//` and runs to the end of the line ("PCM syntax", p. 1-60).

The message does not say what CALYPSO then does with the line. The manual's comment rule states no exception for a quoted string, so the linter cuts each line at its first `//`, quoted text included: a `//` inside a string ends the literal on that line, and the line will not mean what it says. When the string's closing quote was written and only the cut removed it, the second message names the `//` as the cause; a `//` after the closing quote is an ordinary comment, and a string that never closes keeps the first message. A run showed that CALYPSO cuts a quoted `//` the same way: `name = "A//B"` warned `Second exclamation mark missed at: A`, the build's wording for a missing closing quote, and stored empty text, which is the literal `"A` with its last character lost. A string that never closes loses its last character too: `name = "Trial plate` stored `Trial plat`, after the same warning shown twice (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17). This check is also what keeps every other line check honest: a line with unclosed quoting cannot be split into tokens reliably, so all other checks skip it. This error points at exactly those lines.

A run showed that a line with a lone opening quote is not skipped. The assignment `name = "`, with nothing after the quote, warned that the closing quote is missing at the end of the line and then raised an internal error. A later read of `name` returned `9999` with no undefined-name warning, so the line stored the error fallback (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17).

### Quoted Boolean (warning)

Check name: `quoted-boolean`

The entire assigned value is the quoted word `true` or `false` (any casing), so the parameter holds text, not a Boolean.

```pcm
done = "true"
```

```text
job:1: warning: The parameter holds the text "true", not a Boolean. Use true or false without quotes. [quoted-boolean]
```

**Documented:** a quoted value is text, not the Boolean ("PCM syntax", p. 1-60). The message does not claim what an `if` on such a parameter does, and shows the content it found rather than assuming a casing.

## Expressions

### Single `=` in a condition (error)

Check name: `single-equals-in-condition`

A condition written with a single `=` — between `if` and `then`, or after `until` — does not compare. PCM compares with `<`, `>`, `<>`, `==`, `>=`, and `<=`; equality is `==`, and a single `=` marks assignment, which a condition cannot carry.

```pcm
if slotsPacked = 4 then
    packed = true
endif
```

```text
job:1: error: This condition uses a single = where PCM compares with ==. Replace = with ==. [single-equals-in-condition]
```

**Documented:** the comparison table defines the comparison operators and gives equality as `==`; a single `=` is the assignment separator, not a comparison operator ("Arithmetic and comparative operators in PCM", p. 1-61). The [expressions reference](reference/core-syntax.md#expressions-and-function-calls) states the same rule for conditions and records that the manual's "Logical operators" examples (p. 1-63) sometimes show `=` inside a comparison — an inconsistency in those examples, not a second equality operator. A run showed what CALYPSO does with it in an `if` (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17): `if x = 1 then`, with `x` set to 1, ran neither branch and warned `Error in if condition: PCM condition  x = 1  does not supply a boolean value` (blanks as shown). The same lone `=` in an `until` condition is unverified (not verified on an installed 2021 build).

Default because the shape is unambiguous: the tokenizer reads `==`, `<=`, and `>=` as their own tokens, so the check fires only where a lone `=` operator stands in a condition. A `=` written against another operator character, as in `a =< b` or `a=-1`, is a merged pair, and the [merged-operator](#merged-operator-characters-error) error reports it instead.

### Bare non-Boolean condition (error)

Check name: `non-boolean-condition`

A condition that is one bare literal — a plain number or one quoted string — cannot be a Boolean test:

```pcm
if 3 then
endif
if "ready" then
endif
```

```text
job:1: error: This condition is a single literal, which cannot be a Boolean test. Compare it with a comparison operator, or use a Boolean expression. [non-boolean-condition]
job:3: error: This condition is a single literal, which cannot be a Boolean test. Compare it with a comparison operator, or use a Boolean expression. [non-boolean-condition]
```

**Documented:** the manual's value classes are fixed — a number is a number and quoted text is text ("What are variables and parameters in PCM?", pp. 1-10–1-11, and "PCM syntax", p. 1-60) — so a condition that is one bare literal cannot be a Boolean test; the derivation is the value classes alone. A run showed what CALYPSO does with it (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17). `if 1 then` ran neither branch and warned `PCM condition  1  does not supply a boolean value`. In a `repeat`, an `until` whose name held the number 1 warned `Error in repeat loop: PCM condition … does not supply a boolean value.` and ended the loop after one pass. A bare quoted string as the condition is unverified (not verified on an installed 2021 build).

A condition that is one name stays silent, because a name may hold a Boolean at run time; so do a signed number (the sign is the unary operator, making it an expression) and a parenthesized literal (a group). The check reads the parsed condition slot — the text between `if` and `then`, or after `until` — so a value written after `then` is not part of any condition.

Default because the shape is one bare literal, decided by the written tokens alone.

### String literal as index (error)

Check name: `string-index`

The brackets of an indexed access hold a quoted string instead of a number.

```pcm
offsets["4"] = 12
```

```text
job:1: error: The index is a string literal, not a number; this access reports an internal evaluation error. Use the number without quotes. [string-index]
```

**Documented:** the manual's expression-testing section says that if an error is encountered or parameters for variables have not been defined, messages to that effect are issued (p. 1-25). The `9999` fallback for an index that is not a number is unverified (not verified on an installed 2021 build); the [parameters page](reference/parameters.md) records the same unverified behavior for `offsets["4"]`.

### Fractional literal index (warning)

Check name: `fractional-index`

The brackets of an indexed access hold a fractional number:

```pcm
PX[4.9] = 1
```

```text
job:1: warning: The index is the fractional number 4.9; use an integer literal or a parameter with an integer value for the index. [fractional-index]
```

**Documented:** the manual's indexed-access rule is to use an integer literal or a parameter with an integer value for the index ("Variables in PCM," pp. 1-60–1-61). What a fractional index does at run time is not stated here; the kind can rise when build evidence lands ([the Quirk table](grammar.md#the-quirk-table), quirk 35).

Default because the written token decides it: one number literal with a decimal point inside brackets.

### Malformed value expression (error)

Check name: `malformed-value`

An assignment's value slot holds nothing, or holds tokens that do not form one well-formed expression; a command line — a content line whose first word is no keyword — forms no expression at all:

```pcm
total = if ready then 2.
```

```text
job:1: error: The value after the = is not a well-formed PCM expression, so nothing is assigned. Write the value as one expression. [malformed-value]
```

```pcm
total =
```

```text
job:1: error: This assignment has no value after the =, so nothing is assigned. Write the value to assign. [malformed-value]
```

```pcm
probe offset
```

```text
job:1: error: This command line does not form one expression. Write one expression, such as a call like message("ready"). [malformed-value]
```

**Linter-only:** the check reports the parse's own verdict on the value slot — the parser either reads the slot as one expression or degrades the line — so the defect is the [parser's contract](grammar.md#statement-forms) itself, checkable in this repository. The assignment half leans on the documented form: in a script, write `name = value` ("What are variables and parameters in PCM?", pp. 1-10–1-11, and "PCM syntax", p. 1-60), so an assignment with nothing after the `=` assigns nothing as written. A run bore that out for the empty slot: after `total =` on a name with no earlier value, a read of `total` warned that the parameter was not defined and returned the fallback value `9999`, so the line left the name undefined rather than holding empty text (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17). What CALYPSO does with a value it cannot parse at run time is not stated here.

The check yields the line to the check that already speaks for it: an unbalanced line keeps the [unbalanced-group](#unbalanced-group-error) error or the [surplus-closer](#surplus-closer-warning) warning, because a slot failure there is that group shape or arrives with it; an `elseif` line keeps the [elseif](#elseif-line-error) error; a line whose quotes do not close keeps the [unterminated-string](#unterminated-string-literal-error) check alone; an assignment the parser rejected at the target keeps the [target checks](#invalid-assignment-target-error), since the parse stopped before the value; a value that holds a second `=` keeps the [first-`=` split](#first--split-error) error; a slot holding operator characters written together, such as `2*-3`, keeps the [merged-operator](#merged-operator-characters-error) error; and a number written with a comma, such as `12,5`, keeps the [decimal-comma](#decimal-comma-error) error. Three shapes stay silent by decision: an operand that starts with a letter and holds `$`, `:`, or a comma between two name characters reads as one parameter name (see below), a value spelled as one keyword-shaped token — `total = then` — reads as an ordinary parameter name ([the Quirk table](grammar.md#the-quirk-table), quirk 36), and a bare command word such as `gadget` is one expression as written, so whether the word names a built-in function is catalog validation, which stays out of scope ([What this document does not state](grammar.md#what-this-document-does-not-state)).

A run showed the first of those shapes: `x = a$b`, `x = a:b`, and `x = a,5` each read back the value stored under that name, with no dialog (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17), so these reads draw nothing. The run read whole values only. The linter reads the same names in a longer expression, a command line, a condition, a `for` header field, and an index, because it reads one expression grammar in all of them. A comma still separates the arguments of a call, so `max(a,5)` has two. A comma inside an index does not separate two indexes: `x = p[i,2]` reads one element, whose index is the name `i,2`, and draws nothing, so the linter does not catch a two-index access written that way. A digit-led index such as `p[1,2]` keeps the [decimal-comma](#decimal-comma-error) error. A mark at the end of a name, two marks together, any other character, as in `x = a#b`, and such a name written as a call's name keep the error; what CALYPSO does with them is unverified (not verified on an installed 2021 build). The checks that need the parsed expression do not judge a line that holds such a name, and `--external-params` reports its [note](#notes-what-the-advisory-did-not-check) for the line.

Default because the parser's verdict decides it: the check fires only where the parser could not read the slot as one expression.

### Merged operator characters (error)

Check name: `merged-operator`

Two operator characters written together, with no space between them, read as one token, and only `**`, `==`, `<=`, `>=`, and `<>` are operators. Any other pair, such as `*-` in `2*-3`, `+-`, or a reversed `><`, `=<`, or `=>`, is a token that names no operator. The check reads the expression slots of every line: a command line's value and target index, an `if`, `until`, or `selectCase` condition, the `for` header's start, end, and step, and each part of a case match list.

```pcm
x = 2*-3
if count >< limit then
endif
x = 2*+3
```

```text
job:1: error: The operator characters *- are written together, and PCM has no *- operator. Put the signed operand in parentheses, as in a * (-1). [merged-operator]
job:2: error: The operator characters >< are written together, and PCM has no >< operator. To test that two values differ, write <>. [merged-operator]
job:4: error: The operator characters *+ are written together, and PCM has no *+ operator. Drop the plus, as in a * 1. [merged-operator]
```

A pair that ends in a minus asks for the signed operand in parentheses. A pair that ends in a plus asks for the plus to be dropped, since a plus sign changes no value.

On a command line, the `=` that separates the target from the value is not part of either expression, so a character written against it pairs with nothing. The check names the two shapes glued to that `=` instead: a compound assignment, which PCM does not have, and a value that starts with an operator.

```pcm
total += 1
total =*2
```

```text
job:1: error: PCM has no += assignment: the linter splits the line at the =, so + is left at the end of the target. Write the full form, such as total = total + 1. [merged-operator]
job:2: error: The linter splits this line at its first =, so the value starts with *, an operator with no operand before it. Write the value as one expression. [merged-operator]
```

**Linter-only:** the lexer merges two adjacent operator characters into one token and never a third ([Operators and logical words](grammar.md#operators-and-logical-words)), and the parser cuts a command line at its first `=` ([Assignment](grammar.md#assignment)). The manual lists `**`, `==`, `<=`, `>=`, and `<>` as its only two-character operators ("PCM syntax", p. 1-60, and "Arithmetic and comparative operators in PCM", p. 1-61), and it writes a negative operand as one value, such as `-0.125`. A run showed four of the shapes, none of them storing what the line seems to write (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17). A spaced `t += 1`, with `t` at 5, warned `Invalid parameter name! t +  ->  1` and left `t` at 5: the target `t +` was rejected, and nothing was stored. With no dialog, `t =*2` stored 0, `t =<1` stored true, and `x = 2*-1` stored a non-numeric object description, not a number. What CALYPSO computes for the other pairs, and what a glued `t+= 1` stores, is unverified (not verified on an installed 2021 build).

The pairs are read from the left, two characters at most, the way the lexer reads them: `2***3` holds `**` and then `*`, and `a>=-1` holds `>=` and then `-`, so neither has a merged pair, and a spaced sign such as `3 - -1` is not one either. A sign glued after the assignment `=` is the value's sign: `total =-1` and `total =+1` are silent (see [First-`=` split](#first--split-error)). The check yields to the findings that already speak for a line: a line the first-`=` split reads otherwise keeps that error, a pair in the target outside its index keeps the [target checks](#signed-assignment-target-error), and an `elseif` line keeps the [elseif](#elseif-line-error) error. A `goto` destination is never evaluated, so it is not read. A line this check reports does not also draw the malformed-value or single-`=` error, or the [comparison-grouping](#comparison-with-unparenthesized--or---warning) warning, whose scan would split the pair the lexer reads as one token.

Default because the written characters decide it: two adjacent operator characters that spell no operator, read the way the lexer reads them.

### Sign after an operator (error)

Check name: `sign-after-operator`

A minus or a plus that follows an operator has no operand before it. PCM reads a sign only at the start of a value, a condition, a `for` field, a case part, a group, or an argument, so a minus written after `>=`, after `**`, or after a spaced `-`, `*`, or `==` is a subtraction with nothing on its left, and a plus there is an addition with nothing on its left. The check reads the same expression slots as the [merged-operator](#merged-operator-characters-error) check, and reports the first such sign written on each line. The sign need not be the whole operand after the operator: in `total = 3 - -1 * 2` it starts the `*` run that the `-` takes, and it is reported the same way.

```pcm
x = a >= -1
total = 2**-3
if offset == -1 then
endif
total = offset * +1
total = 3 - -1 * 2
```

```text
job:1: error: The minus after the operator >= is not a sign here: it has no operand before it. Put the signed operand in parentheses, as in a >= (-1). [sign-after-operator]
job:2: error: The minus after the operator ** is not a sign here: it has no operand before it. Put the signed operand in parentheses, as in a ** (-1). [sign-after-operator]
job:3: error: The minus after the operator == is not a sign here: it has no operand before it. Put the signed operand in parentheses, as in a == (-1). [sign-after-operator]
job:5: error: The plus after the operator * is not a sign here: it has no operand before it. Drop the plus, as in a * 1. [sign-after-operator]
job:6: error: The minus after the operator - is not a sign here: it has no operand before it. Put the signed operand in parentheses, as in a - (-1). [sign-after-operator]
```

A sign at the start of a value, a group, or an argument is silent, so `x = -1`, `x = -2**2`, `x = a * (-1)`, and `message(sin(-1))` draw nothing. A leading plus is a sign the same way: it adds its operand to zero, so `x = +1`, `x =+1`, `x = +offset`, and `if +offset > 0 then` draw nothing. A sign glued after a one-character operator, such as `*-` in `2*-3` or `*+` in `2*+3`, lexes as one invalid pair and is the [merged-operator](#merged-operator-characters-error) error alone.

**Linter-only:** the parser's grouping model reads a sign only at the start of a slot, a group, or an argument, so the minus after an operator has no operand before it ([Precedence and grouping](grammar.md#precedence-and-grouping)). The lexer reads `>=` and then `-` in `a>=-1`, and `*` and then `-` in `a * -1`, so the pair is never one token here. A run showed that CALYPSO does not read the minus as a sign either (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17). `x = 2 * -1` stored 19997, which is 2 times the fallback value `9999`, minus 1, after a warning that a parameter with a blank name is not defined. `x = 2>=-1` stored `9999`, after an internal error dialog. A leading plus read as a sign: `x =+1`, `x = +1`, and `x = + 1` each stored 1, and `x = +n` stored the value of `n`, with no dialog (checked on the same build and setup). The other operators, and a plus after any operator, are unverified (not verified on an installed 2021 build).

Default because the written characters decide it: a minus or a plus that follows a binary operator in an evaluated expression.

### Decimal comma (error)

Check name: `decimal-comma`

A number is written with a comma, such as `12,5` or `1,000`. An expression is cut into operands only at operator characters and at the logical words `and`, `or`, and `not`, so a comma stays inside the operand it is written in, unless it separates the arguments of a call. An operand that starts with a digit is a number, so one that holds a comma, even with a space after it as in `1, 5`, is a number written with a comma. The check reads the same slots as the [merged-operator](#merged-operator-characters-error) check: a command line's value and target index, an `if`, `until`, or `selectCase` condition, and the `for` header's start, end, and step.

```pcm
total = 12,5
if count == 2,5 then
endif
```

```text
job:1: error: The number 12,5 is written with a comma, and a PCM number takes a period as its decimal separator. Write the decimal point as a period, as in 12.5, and leave out any thousands separator. [decimal-comma]
job:2: error: The number 2,5 is written with a comma, and a PCM number takes a period as its decimal separator. Write the decimal point as a period, as in 12.5, and leave out any thousands separator. [decimal-comma]
```

**Documented:** a number uses a period as its decimal separator, as in `2.5` and `-0.125` ("PCM syntax" and "Variables in PCM", p. 1-60), and a call separates its arguments with commas, as in `mod(17,5)` ("PCM syntax", p. 1-60). A run showed what CALYPSO does with such a number: an assignment of `12,5` warned `The number 12,5 contains a comma instead of a decimal point` and left its target undefined, so a later read of the target warned that the parameter is not defined and returned `9999` (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17). See [Common literal mistakes](reference/core-syntax.md#common-literal-mistakes).

A comma between a call's arguments is not part of a number: `max(1,5)` is silent, and so is a comma inside quoted text, such as `val("3,75")`. A parenthesized group is one expression, so `(1,5)` is a number with a comma, and so is the `1,5` in `max((1,5), 2)`. A case match list splits at its commas before any part is read, so `case 1,5` lists two values and is silent. An operand that starts with a letter, such as `offset,5`, is not a number: it reads as one parameter name and is silent ([malformed-value](#malformed-value-expression-error)). The target outside its index is never evaluated, so it is not read, and neither is a `goto` destination; a digit-led target such as `2,5 = 3` draws the [digit-leading target](#digit-leading-assignment-target-error) error instead. A line the first-`=` split reads otherwise keeps that error, and an `elseif` line keeps the [elseif](#elseif-line-error) error. The check reports the first number with a comma on a line. A line it reports does not also draw the malformed-value error; a separate defect on the same line, such as a single `=` in the condition or a merged operator pair, keeps its own finding.

Default because the written characters decide it: a digit-led operand that holds a comma.

### Unbalanced group (error)

Check name: `unbalanced-group`

A line ends with unclosed `(` or `[` groups: a closing parenthesis or bracket is missing.

```pcm
total = (count + 2 * 3
```

```text
job:1: error: A closing parenthesis or bracket is missing on this line. Add it where the expression ends. [unbalanced-group]
```

A `)` or `]` that closes nothing is not an error. `count + 3)` draws no report by default; with `--extra-warnings` it is the [surplus-closer warning](#surplus-closer-warning):

```pcm
total = count + 3)
```

**Linter-only:** the check reports a line that ends with unclosed `(` or `[` groups and stays silent when a closer closes nothing; both are behaviors of `pcm-lint` itself, checkable in this repository.

The manual's "PCM syntax" page (p. 1-60) does not describe an unclosed parenthesis or its result. That CALYPSO warns that a bracket is missing, evaluates nothing from an unclosed `(` on, and continues with the rest of the script is unverified (not verified on an installed 2021 build). Under that reading, the result depends on what comes before the group. When the `(` opens the expression's first operand, as in the example above or `sin(0`, the expression has no value (`nil`), and recalculation keeps the previous one. Such a value never stores empty text: a call that a quoted `(` left open, as in `len("a(b")`, left its target undefined in a run, so a later read returned `9999` (see [Quoted opening parenthesis in a group](#quoted-opening-parenthesis-in-a-group-error)). When an operator comes before it, as in `1 + (2`, the expression ends with that operator and yields 9999 with an error message. A run showed this branch: `x = 1 + (2` warned `Second bracket missid at:  (2` (the build's spelling, two blanks), then showed an internal error dialog, and stored `9999` (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17). An unclosed `[` works differently: the rest of the operand becomes one name, so `a[1 + 2` reads an undefined name and yields 9999. A call's closing parenthesis is counted like any other, and a line whose quoting is unreliable gets the unterminated-string check alone.

The extra grouping checks skip a line whose groups do not close cleanly in either direction, so an unclosed group draws no grouping warning with `--extra-warnings` either; a surplus closer draws the surplus-closer warning there.

### Quoted opening parenthesis in a group (error)

Check name: `quoted-open-parenthesis`

Quoted text inside a parenthesis group or a call holds a `(` that the group never closes when the quoted characters are counted. The written line balances, because the linter reads quoted text as one token, but counted with the quoted `(`, the group's parentheses stay open to the end of the expression:

```pcm
message("a(b")
x = 1 + len("(", "x")
message(")(")
```

```text
job:1: error: The quoted text "a(b" holds a ( that the parentheses around it never close when quoted characters are counted, so the group gives no value. Put the text in a parameter on its own line, as in text = "a(b", and use the parameter inside the parentheses. [quoted-open-parenthesis]
job:2: error: The quoted text "(" holds a ( that the parentheses around it never close when quoted characters are counted, so the group gives no value. Put the text in a parameter on its own line, as in text = "(", and use the parameter inside the parentheses. [quoted-open-parenthesis]
job:3: warning: The quoted text ")(" holds a ) that leaves the parentheses around it unbalanced when quoted characters are counted. Put the text in a parameter on its own line, as in text = ")(", and use the parameter inside the parentheses. [quoted-bracket-in-group]
```

Line 3 is not this shape: counted with the quoted characters, the quoted `)` closes the call early, and the call's own `)` then closes the quoted `(`, so nothing stays open. A group that closes early is the [quoted-bracket warning](#quoted-bracket-in-a-group-warning), and a line can draw both checks, as in `x = len("a)") + len("b(")`. The check names the first literal in the group that holds a `(` with no `)` after it inside the literal. A quoted `[` or `]` leaves the parentheses' count alone, and a quoted `(` outside any group, as in `label = "a("`, is silent: that is the shape the message's fix writes. The check reads the same slots as the quoted-bracket check and yields to the same findings: an unclosed written group, a quoted index, a line the first-`=` split reads otherwise, and an `elseif` line. It reports once per line, at the first such group; a group nested inside it is part of the same finding.

**Observed in CALYPSO:** an assignment of `len("a(b")` warned that a bracket is missing, and the call gave no value: a later read of the target warned that the parameter is not defined and returned `9999` (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17). The other shapes the check reports leave a parenthesis open in the same count, and the [unclosed group](#unbalanced-group-error) section shows how an open parenthesis is evaluated: the expression has no value, or `9999` when an operator comes before the group. The manual states no rule for a bracket inside quoted text.

Default because the line cannot give the value it spells however the script runs, and the fix is one more line that puts the text in a parameter.

### Quoted bracket in a group (warning)

Check name: `quoted-bracket-in-group`

Quoted text inside a parenthesis group, a call, or an index holds a bracket character of the group's own kind that the group does not pair. Counted with the quoted characters, the group closes somewhere else. A parenthesis group that the count never closes is the [quoted opening parenthesis](#quoted-opening-parenthesis-in-a-group-error) error instead; a square-bracket group stays here whether the count closes it early or never.

```pcm
message("a)")
total = x[("a]")]
```

```text
job:1: warning: The quoted text "a)" holds a ) that leaves the parentheses around it unbalanced when quoted characters are counted. Put the text in a parameter on its own line, as in text = "a)", and use the parameter inside the parentheses. [quoted-bracket-in-group]
job:2: warning: The quoted text "a]" holds a ] that leaves the brackets around it unbalanced when quoted characters are counted. Put the text in a parameter on its own line, as in text = "a]", and use the parameter inside the brackets. [quoted-bracket-in-group]
```

**Linter-only:** the lexer reads quoted text as one token, so a bracket inside it never opens or closes a group ([Grouping tokens](grammar.md#grouping-tokens)). The check reports a group that balances only because its quoted characters are skipped, and that is checkable in this repository. The manual states no rule for a bracket inside quoted text, so the defect claim cannot be stated against it, and the check ships as a warning. A run showed that CALYPSO counts a quoted parenthesis (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17). A quoted `)` warned that a closing quote is missing, but the call still read the text whole: an assignment of `len("a)")` stored `2`, and `message("a)")` showed `a)`. A quoted `]` inside parentheses drew no dialog, and `len("a]")` stored `2`. What CALYPSO does with a quoted `[` or `]` inside square brackets is unverified (not verified on an installed 2021 build).

Only the group's own kind counts: a quoted `]` inside parentheses, as in `message("a]")`, is silent. Balanced quoted text such as `message("Result (mm)")` is silent, and so are literals whose brackets pair with each other, such as the two in `message("(", ")")`. Quoted text outside any group, such as `label = "a)"`, is silent: that is the shape the message's fix writes. The check reads the same slots as the [merged-operator](#merged-operator-characters-error) check: a command line's value and target index, an `if`, `until`, or `selectCase` condition, the `for` header's start, end, and step, and each part of a case match list. It reports the first such group on a line, naming the first literal in it whose brackets do not pair; a group nested in it of its own kind is part of the same finding. An unclosed group keeps the [unbalanced-group](#unbalanced-group-error) error, a quoted index keeps the [string-literal index](#string-literal-as-index-error) error, a line the first-`=` split reads otherwise keeps that error, and an `elseif` line keeps the [elseif](#elseif-line-error) error.

Default because the written characters decide it, and quoted text that is balanced or stands outside any group stays silent.

### Surplus closer (warning)

Check name: `surplus-closer`

<!-- docscheck-flags: -x -->

A closing parenthesis or bracket on the line closes nothing:

```pcm
total = count + 3)
```

```text
job:1: warning: A closing parenthesis or bracket on this line closes nothing. Remove it or add the opening it matches. [surplus-closer]
```

**Linter-only:** the shape is judged against the [grouping model](reference/core-syntax.md#expressions-and-function-calls) the linter states and checks against; the manual describes no surplus-closer rule, so the defect claim cannot be stated against the manual and the check ships as a warning.

Behind `--extra-warnings` because a surplus closer can be a typo's visible half — the missing opening may be on another line the linter cannot see — so the shape can fire on scripts whose defect is elsewhere.

### Comparison with unparenthesized `+` or `-` (warning)

Check name: `arithmetic-in-comparison`

A comparison operator and a binary `+` or `-` share one parenthesis group on the line, with the arithmetic on the comparison's left. The left order is the one the manual's arithmetic reads, so it is only ambiguous to read:

```pcm
if count + 1 > 3 then
endif
```

```text
job:1: warning: The comparison and the unparenthesized + or - on this line share one group, so the grouping is ambiguous. Add parentheses around the operands. [arithmetic-in-comparison]
```

**Documented:** the manual multiplies and divides before adding and subtracting ("PCM syntax", p. 1-60, and "Arithmetic and comparative operators in PCM", p. 1-61), so `count + 1 > 3` compares the sum, and the warning is about reading the line. A run showed both orders (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17): `0 + 1 > 0` stored true, and `1 > 0 + 1` stored `9999` after an internal error dialog, because PCM works from left to right within the group and added 1 to a truth value. The [expressions page](reference/core-syntax.md#expressions-and-function-calls) advises grouping the arithmetic on each side, as in `(2+1)<(3+1)`.

Arithmetic on the comparison's right is the other order, `3 < count + 1`, which groups as `(3 < count) + 1`. That line draws the [truth-grouping error](#comparison-with-a-truth-value-on-its-left-error) instead, and not this warning.

This is a shape check: it recognizes the two operators in one group, without evaluating anything. Parenthesized forms such as `(count + 1) > 3` stay quiet, and operands on either side of a comma — the separate arguments of one call — never mix.

### Comparison with a truth value on its left (error)

Check name: `operator-after-comparison`

An operator takes a comparison's truth value, or an `and` or `or` result, on its left with no parentheses around it. The line reads from left to right, so the outer operator tests or adds that truth value. The check covers a comparison after a comparison, `and`, or `or`, and a `+` or `-` after a comparison, `and`, or `or`:

```pcm
if offset > 0 and ready > 0 then
endif
total = offset < limit + 1
total = offset == 1 or limit == 2
total = 0 <= limit <= 10
```

```text
job:1: error: The > on this line takes the unparenthesized and on its left, so the line groups from left to right. Add parentheses so each comparison groups on its own. [operator-after-comparison]
job:3: error: The + on this line takes the unparenthesized < on its left, so the line groups from left to right. Add parentheses so each comparison groups on its own. [operator-after-comparison]
job:4: error: The == on this line takes the unparenthesized or on its left, so the line groups from left to right. Add parentheses so each comparison groups on its own. [operator-after-comparison]
job:5: error: The <= on this line takes the unparenthesized <= on its left, so the line groups from left to right. Add parentheses so each comparison groups on its own. [operator-after-comparison]
```

The check reads the same expression slots as the [sign-after-an-operator](#sign-after-an-operator-error) check, and reports the outermost such operator on each line. Some shapes read as written and stay silent: `count > 0 and ready`, a parenthesized comparison such as `(offset > 0) and (ready > 0)`, and a chain of `and` and `or` alone, which the [`and`/`or` mixing](#andor-mixing-warning) warning reads under `--extra-warnings`. Arithmetic on the left of a comparison is the [warning above](#comparison-with-unparenthesized--or---warning), and a line with this error does not draw that warning too. Case lines are not checked by this rule: a case bound with this shape is the [case-bound error](#case-bound-with-an-unparenthesized-operator-error)'s instead.

**Documented:** the manual writes the operands of `and` and `or` in parentheses, `(Expression1) and (Expression2)`, and states no precedence between comparisons and logical operators ("Logical operators," pp. 1-62–1-63); each comparison operator yields the truth value of its comparison ("Arithmetic and comparative operators in PCM," p. 1-61). The linter reads the line from left to right, so `offset > 0 and ready > 0` is not `(offset > 0) and (ready > 0)`. A run showed that PCM takes the same left-to-right reading (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17). `1 == 1 or 2 == 3` stored false, where comparing each side first gives true. `1 > 2 and 2 > 1` and `1 > 0 + 1` each stored `9999` after an internal error dialog.

Default because the written line misgroups under the linter's own left-to-right grouping, and the fix costs only parentheses.

### Case bound with an unparenthesized operator (error)

Check name: `case-bound-operator`

A case range's upper bound, and the text after `is`, go into the comparison the selection builds on the test, with no parentheses around them. A bound that holds an unparenthesized `+`, `-`, comparison, `and`, or `or` is read from left to right with that comparison, and a range's upper bound that starts with a minus follows the comparison's operator with no operand before it. The check reads each case part and reports the first such part on a line:

```pcm
selectCase r
case 1 to n - 1
  r = 1
case -10 to -5
  r = 2
case is > n - 1
  r = 3
case is >8 and number < 11
  r = 4
endSelect
```

```text
job:2: error: The upper bound of this case range is not parenthesized, so the case compares the test with the start of the bound and then applies the rest to that result. Put the bound in parentheses, as in case 1 to (n - 1). [case-bound-operator]
job:4: error: The minus that starts this case range's upper bound follows the comparison the case builds, so it has no operand before it. Put the bound in parentheses, as in case -10 to (-5). [case-bound-operator]
job:6: error: The is comparison in this case has an unparenthesized operator after its bound, so the case compares the test with the start of the bound and then applies the rest to that result. Put the bound in parentheses, as in case is > (n - 1). [case-bound-operator]
job:8: error: The is comparison in this case has an unparenthesized operator after its bound, so the case compares the test with the start of the bound and then applies the rest to that result. Put the bound in parentheses, as in case is > (n - 1). [case-bound-operator]
```

**Linter-only:** the parser's grouping model reads an unparenthesized bound the way it reads any unparenthesized expression, from left to right, so the test is compared with the start of the bound and the rest applies to that result ([Precedence and grouping](grammar.md#precedence-and-grouping)). A run showed one shape (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17): in `selectCase 2`, with `n` at 5, the branch under `case 1 to n - 1` did not run. An internal error dialog came first, then the warning that the case `1 to n - 1` has been used incorrectly. The other shapes are unverified (not verified on an installed 2021 build). The message states the defect and the fix.

A lower bound and an exact value stay silent, and so does a bound in parentheses, such as `case 1 to (n - 1)` or `case is > (n - 1)`, or a bound with only `*` or `/`, such as `case 1 to 2*n`. A minus that follows an `is` comparison's operator, as in `case is < -5`, is the [sign-after-an-operator](#sign-after-an-operator-error) error instead. An exact value part keeps the [arithmetic warning](#comparison-with-unparenthesized--or---warning), and a line this error reports loses that warning. The selection also tests its test again for each part it tries; that is recorded as a silence in the grammar, quirk 78.

Default because the written line misgroups under the linter's own left-to-right grouping, and the fix costs only parentheses.

### `not` after an operator (error)

Check name: `not-after-operator`

A `not` that follows a binary operator, `and`, or `or` does not start an operand. Negation reads only at the start of an expression or of a parenthesized group, so the `not` after an operator has nothing to negate. The check reads the same expression slots as the [comparison with a truth value](#comparison-with-a-truth-value-on-its-left-error) check, and reports the first such `not` on each line:

```pcm
if ready and not done then
endif
x = ready == not y
total = a + not b
```

```text
job:1: error: The not after the operator and is not the start of an operand here: negation reads only at the start of an expression or a group. Put the negation in parentheses, as in a and (not b). [not-after-operator]
job:3: error: The not after the operator == is not the start of an operand here: negation reads only at the start of an expression or a group. Put the negation in parentheses, as in a == (not b). [not-after-operator]
job:4: error: The not after the operator + is not the start of an operand here: negation reads only at the start of an expression or a group. Put the negation in parentheses, as in a + (not b). [not-after-operator]
```

The parenthesized form, `a and (not b)`, is silent, and so is a `not` inside a call argument, as in `sin(a, not b)`. A doubled `not` after an operator, as in `a and not not b`, is one finding. A line can draw this error and the [comparison error](#comparison-with-a-truth-value-on-its-left-error) together: `x = a and not b > 0` does both. Case lines are checked too, so a case part such as `case is > not n` draws this error.

**Documented:** the manual writes negation as `not (expression)` ("Logical operators," p. 1-63). The linter reads a `not` after an operator as outside the grouping model, so it reports the line rather than guess at its meaning. A run showed one shape (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17): `x = true and not false` stored `9999`, after a warning that a parameter with a blank name is not defined and an internal error dialog. The other operators are unverified (not verified on an installed 2021 build).

Default because the line is outside the grouping the linter reads, and the fix costs only one pair of parentheses.

### `not` before an ordering comparison or arithmetic (error)

Check name: `not-before-operator`

An ordering comparison or an arithmetic operator takes a `not` on its left with no parentheses around it. A `not` writes its negation onto the one operand after it, so `not offset > 0` negates `offset` first, and the `>` then compares that truth value with `0`. The check covers a `not` whose operand is the left side of `<`, `>`, `<=`, `>=`, `+`, `-`, `*`, `/`, or `**`:

```pcm
x = not offset > 0
total = not count + 1
x = not (offset > 0)
x = (not ready) and (count > 0)
```

```text
job:1: error: The > on this line takes the not on its left, so it works on the negated operand, not on the whole expression. Write the negation around the whole expression, as in not (x > 0). [not-before-operator]
job:2: error: The + on this line takes the not on its left, so it works on the negated operand, not on the whole expression. Write the negation around the whole expression, as in not (x + 0). [not-before-operator]
```

The check reads the same expression slots as the [`not` after an operator](#not-after-an-operator-error) check, case parts included, and reports the first such operator on each line. The parenthesized negation `not (offset > 0)` is silent, and so is a parenthesized `not` on the left, `(not offset) > 0`. A `not` before `and` or `or` is silent, because the logical operators take the negated truth value as written. A `not` before `==` or `<>` is the [warning below](#not-before-an-equality-warning) instead, and a line with both shapes reports both.

**Observed in CALYPSO:** `x = not 1 > 2` stored `9999` after an internal error dialog, where comparing first and then negating gives true (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17). So PCM negates the one operand after the `not`, as the linter's [precedence and grouping](grammar.md#precedence-and-grouping) model does, and the line never computes the negated comparison it spells. The same run showed that arithmetic on a truth value gives no number: `1 > 0 + 1` stored `9999` after an internal error dialog (see the [truth-grouping error](#comparison-with-a-truth-value-on-its-left-error)). What happens when the operand after the `not` and the other side of the ordering are both truth values is unverified (not verified on an installed 2021 build). The manual writes the negation of a whole expression as `not (expression)` ("Logical operators," p. 1-63).

Default because the written line works on a negated operand, never the whole expression it spells, and the fix costs only parentheses.

### `not` before an equality (warning)

Check name: `not-before-comparison`

A `not` writes its negation onto the one operand after it, so `not count == 1` negates `count` first and then tests the result for equality. The check reads the same slots and reports a `not` whose operand is the left side of `==` or `<>`:

```pcm
if not count == 1 then
endif
x = not offset <> limit
x = not (count == 1)
```

```text
job:1: warning: The not on this line negates only the operand after it, so the == then works on that result. Write the negation around the whole expression, as in not (x == 0). [not-before-comparison]
job:3: warning: The not on this line negates only the operand after it, so the <> then works on that result. Write the negation around the whole expression, as in not (x <> 0). [not-before-comparison]
```

The parenthesized negation `not (count == 1)` is silent, and so is a parenthesized `not` on the left, `(not ready) == done`. A `not` before an ordering comparison or arithmetic is the [error above](#not-before-an-ordering-comparison-or-arithmetic-error). A line with this warning and [quirk 76's error](#comparison-with-a-truth-value-on-its-left-error) reports both.

**Linter-only:** the grouping model applies a unary `not` to the single operand after it, as the [precedence and grouping](grammar.md#precedence-and-grouping) section states, and a run showed that CALYPSO binds it the same way (see the [error above](#not-before-an-ordering-comparison-or-arithmetic-error)). The manual writes the negation of a whole expression as `not (expression)` ("Logical operators," p. 1-63), so the parenthesized form is the documented one. What an equality does with the negated operand is unverified (not verified on an installed 2021 build).

Default because the shape is a common way to misplace a negation and the fix is one pair of parentheses. It is a warning rather than an error because `(not ready) == done` is a valid test when `ready` and `done` hold truth values, so the line can be what the author meant.

### Logical word glued on its left (error)

Check name: `glued-logical-word`

An `and` or `or` is an operator only when a space comes before it. A word glued to the text on its left, such as a closing parenthesis, a closing bracket, a closing quote, or a tab, is not read as a logical word, so the text around it is not two operands. The check reads the same expression slots as the [`not` after an operator](#not-after-an-operator-error) check, and reports the first glued word on each line:

```pcm
if (a > 0)and(b > 0) then
endif
x = (a > 0) and(b > 0)
total = (a)or b
```

```text
job:1: error: The and is glued to the ) on its left, so it is not a logical word: and and or are operators only after a space. Put a space before the and. [glued-logical-word]
job:4: error: The or is glued to the ) on its left, so it is not a logical word: and and or are operators only after a space. Put a space before the or. [glued-logical-word]
```

A word glued only on its right, as on line 3, is silent, and so is a spaced word in any case, such as `a AND b`. A name that holds a logical word, such as `sand`, is one name. The message names the word as written, so `(a)OR(b)` names `OR`. A `not` glued to an operator, as in `a ==not b`, draws the [`not` after an operator](#not-after-an-operator-error) error instead.

**Documented:** the manual writes the logical operators as separate words between parenthesized expressions, `(Expression1) and (Expression2)` ("Logical operators," pp. 1-62–1-63). The linter reads `and` and `or` as operators only after a space ([Operators and logical words](grammar.md#operators-and-logical-words)), so it reports a glued word rather than guess at its meaning. A run showed one shape (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17): `x = (1>0)and(2>0)` warned `Second bracket missid at:  (2>0` (the build's spelling, two blanks), showed an internal error dialog, and stored `9999`. The other shapes are unverified (not verified on an installed 2021 build).

Default because the line is outside the grouping the linter reads, and the fix costs one space.

### Second bracket pair on a name (error)

Check name: `second-index`

A name takes one index in square brackets. A second bracket pair, as in `grid[1][2]`, does not make a two-level element. The check reads the same expression slots as the [glued logical word](#logical-word-glued-on-its-left-error) check, plus the assignment target, and reports the first such name on each line:

```pcm
grid[1][2] = 5
x = grid[1][2] + 1
x = grid[1] + grid[2]
x = offsets[grid[3]]
```

```text
job:1: error: The name grid has a second bracket pair, so it is not a two-level element: a name takes one index in square brackets. Write the element with one index. [second-index]
job:2: error: The name grid has a second bracket pair, so it is not a two-level element: a name takes one index in square brackets. Write the element with one index. [second-index]
```

One bracket pair is silent, and so is an index that holds an indexed name, as on line 4. Three pairs, as in `grid[1][2][3]`, are one finding. A target is written first, so `grid[1][2] = cell[3][4]` names `grid`. A comparison line such as `grid[1][2] == 3` keeps the [first-`=` split](#first--split-error) error alone. Two pairs after a call draw the [bracket pair after a call](#bracket-pair-after-a-call-error) error instead.

**Documented:** the manual's indexed parameters take one index in square brackets, `name[index]` ("Variables in PCM," pp. 1-60–1-61). The linter reads one index per name ([Operands](grammar.md#operands)), so it reports a second pair rather than guess at an element. A run showed that CALYPSO does not build a two-level element either (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17). `m[1][2] = 5` warned that a bracket is missing at `[2` and that `m[1]` is not defined, and a later read of `m[1][2]` gave the same two warnings and returned 5: the write and the read made the same garbled key. What it keys for other shapes is unverified (not verified on an installed 2021 build).

Default because the line is outside the indexing the linter reads, and a second dimension has no documented form.

### Bracket pair after a call (error)

Check name: `index-after-call`

An index applies to a name, not to the result of a call. A bracket pair written right after a call's closing parenthesis, as in `max(a, b)[1]`, is not an index into what the call returns. The check reads the same slots as the [second bracket pair](#second-bracket-pair-on-a-name-error) check, and reports the first such call on each line:

```pcm
x = max(a, b)[1]
if list(5, 6)[1] > 0 then
endif
x = offsets[max(a, b)]
best = max(a, b)
```

```text
job:1: error: The bracket pair after the call to max is not an index into the call's result: only a name takes an index. Assign the result to a name first, then index that name. [index-after-call]
job:2: error: The bracket pair after the call to list is not an index into the call's result: only a name takes an index. Assign the result to a name first, then index that name. [index-after-call]
```

A call inside an index, as on line 4, is silent, and so is an indexed name passed to a call, such as `message(offsets[1])`. A case match list splits at every comma, so in a case part only a call with one argument, such as `case abs(n)[1]`, can carry this shape.

**Documented:** a function's arguments are written in parentheses after its name ("PCM syntax," p. 1-60), and an indexed access is written `name[index]` ("Variables in PCM," pp. 1-60–1-61). The linter reads an index only on a name ([Operands](grammar.md#operands)), so it reports a pair after a call rather than guess at its meaning. A run showed one shape (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17): `x = max(1,2)[1]` warned `Second bracket missid at:  [1` (the build's spelling, two blanks) and stored 2, so the trailing `[1]` changed nothing visible. Other calls are unverified (not verified on an installed 2021 build).

Default because the line is outside the indexing the linter reads, and the fix is one assignment.

### Text operand of arithmetic (error)

Check name: `text-in-arithmetic`

Quoted text is text, not a number. Of the arithmetic operators, only `+` takes text, and it joins the two sides as text. A `-`, `*`, `/`, or `**` with a text operand has nothing to compute with. A leading minus counts, since it subtracts its operand from zero. A `+` with text on either side gives text, so arithmetic written after the join, as in `"Count: " + n - 1`, has a text operand too: the line groups from left to right, and the join comes first. A leading `+` directly before quoted text, as the whole of a slot or the whole of a call's argument, is the check's second shape: it gives neither the number nor the text. The check reads the same slots as the [second bracket pair](#second-bracket-pair-on-a-name-error) check, and reports the first such shape on each line:

```pcm
label = "Count: " + n - 1
total = "5" * 2
label = "Count: " + (n - 1)
total = 5 * 2
total = +"5"
message(+"a")
```

```text
job:1: error: The - has text as an operand, ("Count: " + n), and text is never converted to a number, so the arithmetic gives no value. Write the number without quotes, or put arithmetic that follows joined text in parentheses. [text-in-arithmetic]
job:2: error: The * has text as an operand, "5", and text is never converted to a number, so the arithmetic gives no value. Write the number without quotes, or put arithmetic that follows joined text in parentheses. [text-in-arithmetic]
job:5: error: The + before the quoted text "5" gives a value that is neither the number nor the text. Drop the + to keep the text, or the quotes to get the number. [text-in-arithmetic]
job:6: error: The + before the quoted text "a" gives a value that is neither the number nor the text. Drop the + to keep the text, or the quotes to get the number. [text-in-arithmetic]
```

The message shows a joined operand in the fully parenthesized form the linter reads. A `+` that joins, as in `1 + "5"`, is silent, and so is arithmetic in parentheses after the join, as on line 3, or before it, as in `n - 1 + "a"`. The leading-plus message states the result and names no cause, since why the value comes out as it does is not known. An argument counts in any call, at any depth, as in `x = 1 + abs(+"5")`. Only the whole shape is reported: a leading `+` on a number, on a group, or inside a longer expression or argument, such as `message(+"5" + "a")`, is not this shape. A plus after an operator, as in `1 * +"5"`, draws the [sign after an operator](#sign-after-an-operator-error) error instead. Only text the line itself writes is checked: a parameter that holds text, and a call that returns it, are not statically visible. A quoted operand in a target index puts a quote before the `=`, so that line keeps [quirk 42's error](#first--split-error).

**Observed in CALYPSO:** `x = "a" - 1` stored no number, and no dialog appeared, while `x = "5" + 1` stored the joined text `51`. `x = +"5"` stored `0.05`, neither the number `5` nor the text `"5"`, also with no dialog (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17). The check reports a call's argument on the reading that an argument is evaluated like any other expression before the call receives it. What value a call receives for `+"5"` is unverified (not verified on an installed 2021 build), and so are the other operators: `*`, `/`, `**`, and a leading minus. The manual says that quoted text is text ("What are variables and parameters in PCM?", pp. 1-10–1-11) but states no rule for arithmetic on text.

Default because the shape makes no usable value however the script runs, the run gives no sign of it, and the fix is to drop the quotes, drop the `+`, or add one pair of parentheses.

### Number spelling inside an expression (error)

Check name: `number-spelling`

A PCM number is digits with at most one decimal point. Two other spellings come apart inside a longer expression. A signed exponent such as `1e-5` is split at its sign, so the line holds `1e`, the `-`, and `5`, not one small number. A number that starts with its decimal point, such as `.5`, is no number at all. The check reads the same slots as the [second bracket pair](#second-bracket-pair-on-a-name-error) check, and reports the first such spelling on each line:

```pcm
tolerance = 1e-5 + offset
tolerance = 1e-5
half = .5 + offset
half = .5
limit = 1e+5
```

```text
job:1: error: The number 1e-5 is written with an exponent, but a PCM number is digits with at most one decimal point, so the - splits it into 1e and 5. Write the plain decimal 0.00001. [number-spelling]
job:3: error: The number .5 starts with its decimal point, but a PCM number starts with a digit. Write 0.5. [number-spelling]
job:5: error: The number 1e+5 is written with an exponent, but a PCM number is digits with at most one decimal point, so the + splits it into 1e and 5. Write the plain decimal 100000. [number-spelling]
```

The exponent letter is `e` or `d`, in either case, and the sign is `-` or `+`. A spelling that stands alone is read as one number: as a whole value, as on lines 2 and 4, or alone inside a group, a call argument, an index, or an exact case value such as `case 1e-5`, with or without a leading minus. So a whole `-` exponent and a whole leading-dot number are silent. A `+` exponent is never read as one number, so it is reported wherever it stands, as on line 5. An exponent with no sign (`1e5`), a spaced sign (`1e - 5`), and a dot after a name (`a.5`) are not this shape; the `1e` before a spaced sign is a [digit-leading operand](#digit-leading-operand-error). On a line with an exponent, the exponent's sign is not judged as a subtraction or addition, so the comparison grouping checks leave it to this finding.

**Observed in CALYPSO:** inside a longer expression, `1e-5 + 1` evaluated to `-3`, and `.5 + 1` evaluated to `10000` with a warning that a parameter with a blank name is not defined. Standing alone, `x = 1e-5` stored `0.00001` and `x = .5` stored `0.5`, while `x = 1e+5` stored `6`, all three without a dialog. An exponent with no sign is one number, since `1e5 + 1` evaluated to `100001`, and `case 1e-5` matched `0.00001` (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17). The manual writes numbers with a point as the decimal separator and shows no exponent form ("PCM syntax", p. 1-60).

Default because CALYPSO reads a value other than the one written, and the fix is to write the plain decimal.

### Unknown function name (error)

Check name: `unknown-function`

A call names no function in the builtin catalog. The name is compared exactly as written, so a misspelled name, a name from another tool, and a word that is not a function all count:

```pcm
total = nosuch(1)
area = sqared(2)
both = and(ready, done)
```

```text
job:1: error: nosuch is not a PCM function name. Call a function from the documented catalog, spelled exactly as documented. [unknown-function]
job:2: error: sqared is a DMIS preprocessor name, not a PCM function name. Write the function as squared. [unknown-function]
job:3: error: and is a logical operator, not a PCM function name. Write it between two operands, as in a and b. [unknown-function]
```

**Documented:** a call uses each function's documented spelling and signature ("PCM syntax," p. 1-60), so a name outside the documented catalog is not a function. A function the script defines between `defineFunctionStart` and `defineFunctionEnd` is called with `executeFunctionNamed` and its name ("PCM functions: Measurement-specific and measurement plan-specific functions," pp. 1-85–1-87). `and` and `or` are logical operators ("Logical operators," pp. 1-62–1-63). Assigned to a name, a call to an unknown name leaves that name undefined, not holding empty text: after an assignment of `nosuch(1)`, a read of the target warned that the parameter is not defined and returned `9999` (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17). The call itself warned `Function: nosuch not defined`, after its arguments had been evaluated, and a statement-level `nosuch(1)` drew the same warning. The manual's spelling behaved the same way: `calculatePointOnHelx(1,2,3,4,5)` warned `Function: calculatePointOnHelx not defined`. `and(true,false)` drew no function warning at all: the run read its parenthesized text as a parameter named `true,false`, warned that it is not defined, and then raised an internal error (same run). See [Call and expression mistakes](reference/core-syntax.md#call-and-expression-mistakes).

The catalog is the [built-in functions](reference/functions/) with the [other names](reference/other-names.md) that CALYPSO recognizes: the linter's table is generated from them. Where the catalog records a name as easily taken for a function, the message says why and names the fix: the manual's spelling `calculatePointOnHelx` names `calculatePointOnHelix`; the DMIS preprocessor names `error`, `P1`, `setProbe`, and `sqared` (with `squared` for the last); `defineCFAttribute`, which is listed outside the function tables; and `and` or `or` in any case. A name the script defines with a quoted literal, as in `defineFunctionStart("SUM")`, draws its own message wherever the direct call stands in the script:

```pcm
defineFunctionStart("SUM")
C = A + B
defineFunctionEnd(C)
ERG = SUM(1)
```

```text
job:4: error: SUM is a function this script defines with defineFunctionStart, not a PCM function name. Call it with executeFunctionNamed("SUM"). [unknown-function]
```

A name followed by `(` is a call, with or without blanks before the parenthesis, so `sin (0)` is the call `sin`. A bare name is a parameter read, never a call: `sin = 3` and `total = sin + 1` are silent. CALYPSO reads both the same way: `sin (0)` returned `0`, and after `sin = 5`, a read of `sin` gave `5` while `sin(0)` still returned `0` (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17). Quoted text is never read, so `message("nosuch(1)")` is silent. A listed name with no handler behind it, such as `deleteTechnologyPoints`, is catalog data: it is neither reported nor suggested. A call to a function the script defines, written `executeFunctionNamed("SUM")`, is silent; its target is a value, so it is not resolved.

The check reads every call on a command line that parses, in written order, and the calls in an `if`, `until`, or `selectCase` condition, in the `for` header's start, end, and step, and in each `case` match: an exact value, both bounds of a range, and the comparison after `is`, so `case 1 to Sqrt(16)` is reported. In those header slots, `and`, `or`, and `not` before a parenthesis are operators. A line that starts with `next` or `until` is a loop closer to the [block scan](#missing-block-terminator-error), so its text is not read as a call. A case line with a match that does not parse, a `goto` destination, and a command line that does not parse are not read either. A call whose name is written after a period, as in `a.b(1)`, is not checked.

Default because the written name decides it, compared exactly against the catalog the linter ships.

### Miscased function name (error)

Check name: `miscased-function`

A call spells a catalog function in another case:

```pcm
angle = SIN(0)
if Sqrt(total) > 1 then
endif
```

```text
job:1: error: SIN is not a PCM function name, and PCM names are case-sensitive. Write the function as sin. [miscased-function]
job:2: error: Sqrt is not a PCM function name, and PCM names are case-sensitive. Write the function as sqrt. [miscased-function]
```

**Documented:** PCM names are case-sensitive ("What are variables and parameters in PCM?", p. 1-10, and "PCM syntax," p. 1-60), and a call uses the function's documented spelling (p. 1-60), so a differently cased spelling is a different name. A run showed both: `angle = SIN(0)` warned `Function: SIN not defined` and left `angle` undefined, so a later read warned that the parameter is not defined and returned `9999` (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17).

The check reads the same calls as the [unknown-name](#unknown-function-name-error) check. Only a name a call reaches a handler through is suggested; a case variant of any other catalog name is reported as an unknown name. A name the catalog records as easily taken for a function keeps that message, and a case variant of a name the script defines is an unknown name.

Default because the written name decides it: no two catalog names differ only in case.

## Extra warnings (`--extra-warnings`)

Six checks ship behind `-x` because each can fire on correct scripts. Combine the flag freely with `--external-params`; without it these six stay silent.

### Case-twin names (warning)

Check name: `case-twin-name`

A name differs only in case from an earlier one in the script, so the two spellings define separate parameters.

```pcm
result = 1
RESULT = 2
```

```text
job:2: warning: RESULT defines a separate parameter from result; PCM names are case-sensitive. [case-twin-name]
```

**Documented:** PCM names are case-sensitive (p. 1-10, p. 1-60).

The message is deliberately neutral: the two spellings are legal, and only the author knows whether two parameters or one was meant. The check reports the later occurrence, against the first spelling it saw, and never says "error" or demands a fix. Behind `-x` because a large script can legitimately hold `Count` and `count` as different parameters; whether that is intended is not decidable from the script alone.

### `and`/`or` mixing (warning)

Check name: `mixed-and-or`

`and` and `or` share one parenthesis group in a condition.

```pcm
if ready and (count > 0) or (pieces > 2) then
endif
```

```text
job:1: warning: and and or share one group in this condition, so which way it groups is ambiguous. Add inner parentheses to make the grouping explicit. [mixed-and-or]
```

The manual's "Logical operators" section (pp. 1-62–1-63) lists `and`, `or`, and `not` and shows them with parenthesized expressions, but states no precedence. The check treats the two binary operators as one precedence level, so the grouping follows from reading order, not from the words.

**Observed in CALYPSO:** `true or false and false` stored false, where `and` binding first gives true, so CALYPSO read this line from left to right too (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17).

When a comparison in the group is not in parentheses, as in `ready and count > 0 or pieces > 2`, the line is also the default [comparison-with-a-truth-value](#comparison-with-a-truth-value-on-its-left-error) error.

Behind `-x` because mixing the operators is often deliberate and correct. Inner parentheses or a comma boundary make the grouping explicit and keep the line quiet.

### Chained `**` (warning)

Check name: `chained-power`

Two `**` operators share one parenthesis group, separated only by operands.

```pcm
area = 2**3**2
```

```text
job:1: warning: Chained ** shares one group on this line; the linter reads 2**3**2 as (2**3)**2. Add parentheses to make the grouping explicit. [chained-power]
```

**Documented:** the manual lists `**` as power ("Arithmetic and comparative operators in PCM", p. 1-61). The check assumes chained `**` groups left to right. A run showed that CALYPSO does the same (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17): `2**3**2` stored 64, not 512.

Behind `-x` for the same reason: the chain is legal, and only the author knows which grouping was meant. A binary operator between the powers, inner parentheses, or a comma boundary keeps the powers separate and the line quiet.

### Keyword-prefix name (warning)

Check name: `keyword-prefix-name`

An assignment target's name starts with the spelling of a statement keyword:

```pcm
nextRun = 1
```

```text
job:1: warning: The name nextRun starts with the spelling of the keyword next. Rename it if the overlap was not intended. [keyword-prefix-name]
```

**Linter-only:** such a name is legal by the documented naming rules (pp. 1-10, 1-60), so only the coincidence with a keyword's spelling is flagged, the way the [case-twin message](#case-twin-names-warning) stays neutral about intent. Where two keywords overlap, the longest spelling is named.

Behind `-x` because `form`, `toolbox`, and `nextstep` are all legal, ordinary names.

### Keyword used as a name (warning)

Check name: `keyword-as-name`

A line that leads with a keyword followed by `=`. Only `if`, `for`, `repeat`, `goto`, and `selectCase` begin a statement, so a line that leads with one of them followed by `=` is read as that statement, not an assignment:

```pcm
goto = 1
```

```text
job:1: warning: A goto needs exactly one destination: a label name or a number. Write the destination after goto. [malformed-goto]
job:1: warning: This line is read as the goto statement, not an assignment to a name. Use a name that is not spelled like a keyword. [keyword-as-name]
```

The closing and branch words `else`, `endif`, `next`, `until`, `case`, `caseElse`, and `endSelect` are keywords only while a block of their own kind is open. `else` and `endif` are keywords only in lower case, so `ENDIF = 1` is an assignment everywhere and draws no statement reading. Inside that block the line keeps the keyword reading and draws the same statement warning. With no such block open, at the top level or inside a block of another kind, the line is an ordinary assignment, and the warning names the block in which it would change meaning:

```pcm
case = 1
repeat
    tries = 1
until = 3
```

```text
job:1: warning: The name case is spelled like the keyword case; inside an open selectCase block this line would be read as that keyword, not an assignment. Use a name that is not spelled like a keyword. [keyword-as-name]
job:4: error: The condition of this until line, = 3, is not one expression. Write the condition as one expression, such as count > 0. Inside a repeat this line closes the loop; to assign a value, use a name other than until. [malformed-condition]
job:4: warning: This line is read as the until statement, not an assignment to a name. Use a name that is not spelled like a keyword. [keyword-as-name]
```

**Linter-only:** the parser's classification is checkable in this repository, and the name the line looks like it assigns is legal by the documented rules (pp. 1-10, 1-60). The warning reports the reading, not a defect against a documented rule.

A statement reading is not confined to the warning. Every mode parses the line as that keyword's statement, so the default checks judge the statement they see, and the line can draw an error about a statement its author never wrote. `if = 1` and `selectCase = 1` read as a header whose condition or test, `= 1`, is not one expression ([malformed condition](#malformed-condition-error)); `repeat = 1` as a loop with text after `repeat` and no `until`; and `goto = 1` as a `goto` without one destination. The `-x` warning is added on top of whatever the default checks already said, never instead of them, except on `for = 1`, where the [malformed-`for`-header](#malformed-for-header-error) error speaks for the line alone. A closing word assigned outside its own block draws nothing in default mode, because it is an assignment like any other; at the top level, a run showed CALYPSO storing it as one (see [Stray or wrong-kind closer](#stray-or-wrong-kind-closer-error)). Inside its own block it is the closer, so `until = 3` in the example above is also the malformed-condition error.

Behind `-x` because the author may have meant exactly what the parser read.

## The external-parameter advisory (`--external-params`)

Check name: `external-parameter-read`

Pass `-e` or `--external-params` and the linter also runs the advisory: it reads each line for bare names the script has not yet assigned on the paths reaching that line — external parameters (see [Vocabulary](#vocabulary)) — and reports one **advisory** per read:

```pcm
total = total + 1
```

```text
job:1: advisory: This script may read total before assigning it. Check that a value is available when this line runs. [external-parameter-read]
```

The advisory follows the documented flow of the script:

- `if` branches: paths through both branches are followed, and a read is reported unless some path reaching the line assigns the name.
- `for`/`next` loops: the header assigns its index from that line on, and the advisory treats the body's assignments as not surviving past `next`, because the body may run zero times. **Observed in CALYPSO:** the zero-run case is real and harmless — a start already past the end, a reversed range such as `for i = 5 to 1` with the default step, skipped the body entirely and assigned nothing, and a forward loop placed after it ran unaffected — and where the body did run, its writes persisted past `next`: an accumulator seeded before the loop and incremented only inside the body still held its incremented value on the first line after the loop (checked on CALYPSO 2021 with **Compute** on an idle scratch plan, 2026-12-08). The [control-flow page](reference/control-flow.md#count-with-for) records the same observation from the runtime side. The advisory keeps its conservative model unchanged: it still treats body assignments as not surviving, so a read after the loop can stay advisory even where the run would have the value — that is the may-read contract reporting the situation, not a wrong answer, and no finding changes. Reads in the header's own start/end/step expressions are checked against the state before the loop, so `for i = i to 10` with unassigned `i` is reported on the header line.
- `repeat`/`until` loops: the body runs at least once (documented), so its assignments survive past `until`.
- `selectCase` blocks: the test expression's reads are checked, and so are the reads of every `case` line's match parts — an exact value, both bounds of a range, and the operand of an `is` comparison — against the state the selection starts with, because each part is evaluated before the branch it guards runs: a branch's assignment never covers a later `case` line. Each case branch is walked with the dispatch the manual documents — cases are tried in order and only the first match runs, so exactly one branch executes and only the names every branch leaves assigned survive the block. **Linter-only:** reading every part, in order, before its branch is the linter's model of the dispatch; that CALYPSO evaluates each part as an expression is not verified on an installed 2021 build.
- A `goto` and the labels it jumps between follow the linter's pending-marker model, at every depth. A `goto` inside a branch, loop body, or case branch may jump, so the path that skips it and the jump's path both stay live. The jump skips the rest of its own body, and the next label with its text later in that body or in an enclosing list catches it. A label inside a block that is not running never does. A label earlier in a loop body may catch the jump on a later pass. A statement no path reaches never runs, so its reads do not happen and it is skipped without a note. At a label, a name counts as assigned only when every path that reaches the label assigns it, the jumps that land there included. In the `top:` … `if count > 3 then` / `goto done` / `endif` / `goto top` / `done:` loop, the reads after `done:` are checked.
- Names are keyed case-sensitively, following the documented rule that PCM names are case-sensitive (p. 1-60). On a mismatched `next otherIndex` the advisory follows `otherIndex` and leaves the mismatch itself to the default check; that CALYPSO binds the index the same way is unverified (not verified on an installed 2021 build).
- Indexed names are keyed by element: a write with a literal index registers the base name with the index rounded down to an integer, and a read with a literal index consults those keys (see [Indexed reads in the advisory](#indexed-reads-in-the-advisory)).

### Indexed reads in the advisory

A read with a literal index — `PX[9]` — is checked like any other read, against the indexed names the script has assigned by that line. A literal index is one number, optionally negated. A write to `PX[2]` registers the key `PX[2]`, and a read of another element under the same base with no matching write draws the ordinary advisory, naming the indexed text exactly as written:

```pcm
// lint-only fragment: pcm-lint fixture, not a runnable PCM script.
PX[2] = 5
x = PX[9]
y = PX[2]
```

```text
job:3: advisory: This script may read PX[9] before assigning it. Check that a value is available when this line runs. [external-parameter-read]
```

The read of `PX[2]` on the last line stays quiet — the write registered that key, case-sensitively, like the plain assignment keys. A write whose index is an expression registers no key, so a later read under a literal index of the same base still advisories.

**Linter-only:** the advisory keys an element by its index rounded down to an integer, so `PX[2.0]`, `PX[02]` and `PX[2.9]` all name the element `PX[2]`, and `PX[-0.5]` names `PX[-1]`. A write under one spelling quiets a read under another:

```pcm
// lint-only fragment: pcm-lint fixture, not a runnable PCM script.
PX[02] = 5
x = PX[2]
y = PX[2.9]
```

The read on line 3 is silent; line 4 draws only the [fractional-index](#fractional-literal-index-warning) warning. A number written with an exponent, such as `PX[2e0]`, keys as written. This is the linter's model, matching the [parameters reference](reference/parameters.md). A run showed that CALYPSO rounds the index down before it reads the element (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17): with `PX[2]` set to 7 and `PX[-1]` set to 4, reads of `PX[2.9]` and `PX[02]` returned 7 and a read of `PX[-0.5]` returned 4, with no dialog. That a write rounds its index the same way is unverified (not verified on an installed 2021 build).

**Observed in CALYPSO:** reading an element of an indexed base that was never assigned warned in a dialog naming the full indexed form, base and index together, and the read returned the fallback value `9999` (checked on CALYPSO 2021 with **Compute** on an idle scratch plan, 2026-12-08). The advisory keeps its may-read wording and does not predict that warning — reporting the situation, not the outcome, is its contract (see [Vocabulary](#vocabulary)).

### Reads the advisory does not report

An indexed read whose brackets hold an expression — `counts[slot]` — cannot be resolved to a key, so the read itself is not reported; the read of the base name without its index is likewise not a bare read. The statement's own bare reads still report, and coverage continues past the statement:

```pcm
// lint-only fragment: pcm-lint fixture, not a runnable PCM script.
counts[2] = 1
x = counts[slot]
y = after
```

```text
job:3: advisory: This script may read slot before assigning it. Check that a value is available when this line runs. [external-parameter-read]
job:4: advisory: This script may read after before assigning it. Check that a value is available when this line runs. [external-parameter-read]
```

**Linter-only:** the unreported indexed read and the continued coverage are behaviors of `pcm-lint` itself, checkable in this repository.

### Notes: what the advisory did not check

The advisory is honest about its limits and reports one note per statement it could not check, printed in line order after the file's findings:

```pcm
a = 1
brokenLine =
message(after)
```

```text
job:2: error: This assignment has no value after the =, so nothing is assigned. Write the value to assign. [malformed-value]
job:3: advisory: This script may read after before assigning it. Check that a value is available when this line runs. [external-parameter-read]
job: note: External-parameter analysis did not check the statement at line 2; reads there may be missed.
```

The line-2 error is the default [malformed-value check](#malformed-value-expression-error), which runs whether or not the advisory is on.

A line the advisory cannot read — quoting that does not close, a value, condition or `case` part that is not one expression, a command line that is neither an assignment nor a call, or a shape it has no reading for, such as an attribute `a.b` or a name like `a$b` — stops only itself: the note names the line, and the walk continues with the rest of the path. A stop never names which construct caused the gap beyond the line it sits on — no evidence supports per-construct claims.

Two further note forms exist:

- A `for` loop whose header the linter's split cuts before the start value can be read is not checked as a loop body, and the note says so in the linter's own terms — it makes no claim about what CALYPSO does with such a header. The note names the cut: an index name that starts with `to` (`for tool = 2 to 8`) or a start name that does (`for i = total to 5`) leaves the start value empty; a `to` later in the index name (`for stop = 1 to 5`) leaves the header's `=` in the end value; a `step` before the first `to` (`for stepLimit = 1 to 5`) leaves no end value; and a `to` inside a quoted start value cuts the quotes. The header also draws the default [`for`-header split](#for-header-split-warning) warning:

  ```pcm
  for tool = 2 to 8
      count = tool + 1
  next tool
  ```
  → `job: note: External-parameter analysis did not check the body of the loop at line 1; the linter's header split leaves its start value empty.`

  The other three endings read `cuts the index name at its to, which leaves the header's = in the end value`, `finds step before to, so the header has no end value`, and `cuts its start value inside quoted text`.

  The header's own reads are not checked in that case either: under the split they are not the values the header writes. A header the split warning flags but that still leaves a loop that runs — `for i = 1 to maxSteps`, whose range the split ends at `max` with `s` as the step — gets the ordinary per-stop note above for the header line instead, and its body is walked like any loop's.

  A `for` header the strict reading rejects outright — trailing text, a second `step`, a blank start value — draws the default [malformed `for` header](#malformed-for-header-error) error and gets the ordinary per-stop note above for the header line, and the loop is still modeled: the body's reads are checked, and the closer's index survives it.

- The statements a pending `goto` suppresses never run, so they are not checked and draw no note. That holds whether the jump sits at the top level or inside a block. The jump's own line and the statements after its label are checked like any others.

Behind its own flag because the advisory is an analysis mode, not a noise dial: it switches on a whole class of findings the default checks never emit, and it can report a read that turns out to be supplied by the plan. That tolerance is built into the advisory's claim — "may read before assigning" — so run it when you want the class of question it answers, and ignore it when you do not.

## Coverage notes (`--verbose`)

Pass `-v` or `--verbose` and the linter reports after each file's findings what the parse recognized, so a silent run can be told apart from a run that found nothing. The notes never change a finding, its order, or the exit status; without the flag the output is unchanged, byte for byte. The flag combines freely with `--external-params` and `--extra-warnings`; the advisory's notes come first, the coverage notes after them.

```pcm
if ready then
    message("unclosed
endif
```

```text
job:2: error: This string literal has no closing quote. [unterminated-string]
job: note: Coverage: read 3 lines; skipped 1 with unclosed quoting.
job: note: Coverage: paired 1 if, 0 for, 0 repeat, 0 selectCase blocks.
```

- The first note counts the content lines the parse read — blank lines and comments are not read — and how many it skipped because their quoting was unreliable. A line with unreliable quoting gets the unterminated-string check alone, so it is counted where it is seen, not guessed at.
- The second note pairs the blocks the parse recognized, by kind: `if`/`endif`, `for`/`next`, `repeat`/`until`, and `selectCase`/`endSelect`. An opening whose terminator is missing is reported by the default check and is not counted as paired.
- A third note appears only when the walk dropped openings as uncertain — crossed closers, malformed headers, and the openings they poison count once each. The [stray-or-wrong-kind-closer check](#stray-or-wrong-kind-closer-error) reports the crossing the drop would otherwise hide:

  ```pcm
  if a then
  for b = 1 to 2
  endif
  next b
  ```
  → `job:3: error: This endif closes the for block opened at line 2. Close each block with its own closing keyword. [stray-closer]` plus `job:4: error: This next closes no open for loop. Remove it or add the loop it should close. [next-without-for]` plus `job: note: Coverage: read 4 lines; skipped 0 with unclosed quoting.` plus `job: note: Coverage: paired 0 if, 0 for, 0 repeat, 0 selectCase blocks.` plus `job: note: Coverage: dropped 2 blocks as uncertain.`

On a non-empty file where the parse recognized no block boundary, no jump label, no statement keyword, no assignment target, and nothing that parses as a statement, one further note says so:

<!-- docscheck-not-a-script: a file that is not PCM -->
```text
Dear colleague,
Please review the attached report.
```
→ `job: note: No PCM block keywords or assignments recognized in this file.`

An empty file gets only its line counts and no such claim: nothing was read, so there is nothing to call not PCM.
