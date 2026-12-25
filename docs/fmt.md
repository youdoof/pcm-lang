# PCM formatter guide

<!--
Maintainers: `make check-docs` runs every example on this page against a fresh
build. An example is two column-0 ```text blocks with only whitespace between
them: a script, then the same script formatted. When pcm-fmt prints notes on
the script, a third ```text block follows with the notes, and an example with
no third block fails if there is a note. The script runs as a file named `job`,
with CR LF line ends. Stdout must be the second block exactly, CR LF line ends
included, and stderr the third.

A marker line inside a heading's section, before its blocks, sets flags:

    <!- - docscheck-flags: --indent 2 - ->

and this one runs the section's scripts as written, with LF line ends:

    <!- - docscheck-line-ends: lf - ->

(both written without the spaces inside the dashes). Commands go in ```sh
blocks. Any other block fails the check, so every script here is one that runs.
-->

`pcm-fmt` formats the whitespace of PCM scripts for ZEISS CALYPSO 2021: the indentation, the spaces inside a line, and the spaces at its end. It changes nothing else, and it leaves whitespace alone wherever there is reason to think a space may change what the script does. [Download it](../README.md#download) for Windows or Linux; it comes with every release from v1.1.0 on, next to `pcm-lint`.

```text
if ready==1 then
total=max( first,second )*2
else
total=0//nothing measured
endif
```

```text
if ready == 1 then
    total = max(first, second) * 2
else
    total = 0 //nothing measured
endif
```

It is not a repair tool. Where the spacing itself is the fault, `pcm-fmt` keeps it, and [`pcm-lint`](lint.md) can report it.

## The guarantee

A **neutral gap** is a place in a script where adding, removing or changing spaces and tabs does not change what the script does. `pcm-fmt` holds a fixed list of such places, given under [What it changes](#what-it-changes). On every run, before it writes anything, it checks its own output:

- The output differs from the input only at the places on the list.
- Every statement is still the same kind of statement, and each of its parts, such as a target, a value or a condition, still holds the same tokens.
- Formatting the output again changes nothing.

If a check fails, `pcm-fmt` writes nothing for that file, prints an error that names the line, and exits with status `2`. That is a fault in `pcm-fmt`, not in the script.

These checks compare text. They cannot show that CALYPSO ignores the whitespace at a place on the list. Runs on an installed build have shown it for most of the rules. Each rule below says what ran, and says so when something is unverified.

## Evidence labels

Claims about CALYPSO follow the [reference's evidence labels](reference/README.md#evidence-labels). A claim that neither the manual nor a run supports ends with the clause `(not verified on an installed 2021 build)`. Where the [linter guide](lint.md) or the reference tells more about a run, this page links to it. Statements about what `pcm-fmt` does carry no label: they can be checked in this repository.

## What it changes

Spacing inside a line changes only when `pcm-fmt` can read the whole line. The exceptions are under [What it never touches](#what-it-never-touches).

### Assignments and operators

One space goes on each side of the assignment `=`, and on each side of an operator between two operands. Several spaces around `and` or `or` become one.

```text
total=first+2*third
power  =  base**2
inside=(total>=low)   and   (total<=high)
```

```text
total = first + 2 * third
power = base ** 2
inside = (total >= low) and (total <= high)
```

A `-` or `+` is an operator only when an operand stands directly to its left. Otherwise it is a sign, and it stays next to its number or name:

```text
offset=total-12
offset=total -12
offset=-12
offset=1e-12
```

```text
offset = total - 12
offset = total - 12
offset = -12
offset = 1e-12
```

**Documented:** the manual says blanks are not permitted in names and formulas ("PCM syntax", p. 1-60), and then shows assignments written with spaces ("Variables in PCM", p. 1-60).

**Observed in CALYPSO:** spacing changed no result around the assignment `=`, with a name or an indexed name as its target, nor around `+`, `-`, `*`, `/`, `**`, `<`, `>`, `<=`, `>=`, `==` and `<>` between two operands (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-23). Each ran with no space and with one space on each side. Wider gaps ran too: several spaces around `=` and every operator but `-` and `*`, and tabs around `=`, `+` and `*`. The `-` also ran with a space on one side only. Several spaces around `and` or `or` gave the same result as one. Other spacings, such as tabs around `/`, are unverified (not verified on an installed 2021 build).

### Calls and brackets

In a call, no space goes before a comma and one goes after it. The spaces just inside `( )` and `[ ]` go, and so do those between a function's name and its `(`. A few numbers keep the spaces beside them, such as `max( 1e-5 , 2)`; see [Single gaps](#single-gaps).

```text
size = max (first ,second,third)
size = ( first+second )*2
size = list[ i+1 ]
```

```text
size = max(first, second, third)
size = (first + second) * 2
size = list[i + 1]
```

**Observed in CALYPSO:** `sin (0)` returned `0`, and so did `sin(0)` (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17); see [Unknown function name](lint.md#unknown-function-name-error). Spaces before and after a comma, several spaces before the `(` of a call, and spaces just inside the brackets of a group, a call or an index changed no result either, and neither did tabs inside the brackets of a group, a call or an index that is read (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-23). A tab beside a comma, before the `(` of a call, or in the index of an assignment target is unverified (not verified on an installed 2021 build).

### Block headers

One space goes after `if`, `for`, `until` and `selectCase`, after a `next` that closes a loop, and before `then`. One space goes on each side of `to` and `step`. A `then` written straight after a number, a quote or a closing bracket is split from it. One written after a letter stays there, because it may be the end of a longer name, such as `strengthen`. A `to` or `step` is split from a number, a quote, a bracket or a sign. One next to a letter may be part of a name, so the whole line is [left alone](#lines-left-alone-with-a-note).

```text
for   i=1  to  count   step 2
if   list[i]>=5then
total=total+i
endif
next   i
for i=1to5step2
total=total+i
next i
for i=(5)to-1 step(-2)
total=total+i
next i
```

```text
for i = 1 to count step 2
    if list[i] >= 5 then
        total = total + i
    endif
next i
for i = 1 to 5 step 2
    total = total + i
next i
for i = (5) to -1 step (-2)
    total = total + i
next i
```

**Observed in CALYPSO:** `for gg = 1 to 3` and `for tt=1 to 3` each ran three passes (checked on CALYPSO 2021 with **Compute** on an idle scratch plan, 2026-12-08); see [Count with `for`](reference/control-flow.md#count-with-for). `for i=1to5step2`, `for i = (1)to(5)step(2)` and `for i = 1 to-1 step-1` each ran three passes, as the spaced headers did, and `if baz==20then` ran its body like `if baz == 20 then`. So did `if (baz == 20)then`. Several spaces after `if`, `for`, `until`, `selectCase` and `next`, before `then`, and around `to` and `step` changed nothing, and neither did a tab after `until` or `selectCase` (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-23).

Beside a `to` or `step`, the run covered whole numbers, round brackets, and a minus sign after the keyword. `pcm-fmt` also splits one from a quote, a square bracket, a plus sign, and any other number, such as `1.5`, `.5` or `1e-5`. That CALYPSO reads those like the split form is unverified (not verified on an installed 2021 build). So is a `then` glued to a quote or a square bracket, and a tab anywhere else in a header (not verified on an installed 2021 build).

### Indentation

Each open block indents its lines by four spaces, or by the width given with `--indent`. Tabs at the start of a line become spaces.

- The bodies of `if`, `else`, `for` and `repeat` go one level in. The closing line and `else` line up with the opener.
- `case` and `caseElse` go one level inside `selectCase`, and their bodies one level further.
- The lines between `defineFunctionStart` and `defineFunctionEnd` go one level in.
- A jump label is indented like any other line.
- A comment on a line of its own takes the level of the body it sits in. Comments directly above a `case` or `caseElse` line up with it.

```text
defineFunctionStart("grade")
selectCase size
// small parts
case 1
result = 1
// everything else
caseElse
repeat
result = result + 1
until result > size
endSelect
defineFunctionEnd(result)
```

```text
defineFunctionStart("grade")
    selectCase size
        // small parts
        case 1
            result = 1
        // everything else
        caseElse
            repeat
                result = result + 1
            until result > size
    endSelect
defineFunctionEnd(result)
```

**Observed in CALYPSO:** the same nested `for`, `if`, `else` and `selectCase` blocks gave the same result flat, indented with spaces, and indented with tabs. A `goto` reached a jump label indented by four spaces, and a function whose body was indented by four spaces returned the same value as one with a flat body (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-23). An indented `repeat` body, and a label or a function body indented by a tab, are unverified (not verified on an installed 2021 build).

When the blocks do not pair, `pcm-fmt` cannot know the levels. The whole file then keeps its indentation, and one note names the first line at fault. The other rules still apply.

```text
if ready then
  total=1
```

```text
if ready then
  total = 1
```

```text
job:1: note: This if block has no endif line. The whole file keeps its indentation.
```

The same happens when CALYPSO may pair the blocks in another way than the script seems to, for example because a name inside a `for` starts with `next`:

```text
for i = 1 to 3
nextRun = i
total=total+i
next i
```

```text
for i = 1 to 3
nextRun = i
total = total + i
next i
```

```text
job:2: note: CALYPSO may count this line as a block line, because it starts with next. The whole file keeps its indentation.
job:2: note: CALYPSO may read this line as a next line, because it starts with next. The spacing inside it is left as written.
```

**Observed in CALYPSO:** a `nextstep=0` closed a loop (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17); see [Malformed `next` closer](lint.md#malformed-next-closer-error). That the other block words count the same way is unverified (not verified on an installed 2021 build).

### An indentation of another width

<!-- docscheck-flags: --indent 2 -->

`--indent 2` indents each block by two spaces:

```text
if ready then
    total = 1
endif
```

```text
if ready then
  total = 1
endif
```

### Line ends and comments

Spaces and tabs at the end of a line go, on comment lines and blank lines too. **Observed in CALYPSO:** spaces and tabs at the end of assignments, an `if` line, an `endif` line, a comment line and a blank line changed nothing (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-23). At the end of other statements they are unverified (not verified on an installed 2021 build).

A comment written straight after the code gets one space before it. A gap that is already there keeps its width, so comments you lined up stay lined up. The text of a comment never changes, except for the spaces at its end. A line that starts with a digit, such as the jump label `12`, keeps a comment glued to it.

```text
first=1//no gap
second=2   // three spaces
12//a jump label
```

```text
first = 1 //no gap
second = 2   // three spaces
12//a jump label
```

**Documented:** everything from `//` to the end of the line is ignored ("PCM syntax", p. 1-60). **Observed in CALYPSO:** an assignment gave the same value with `// note` straight after its number and with a space between them (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-23). That such a space could stop a line that starts with a digit from being a jump label is unverified (not verified on an installed 2021 build).

`pcm-fmt` never adds or removes a line, so line numbers stay valid. It never breaks a long line or joins two. Line ends, a byte order mark, and the encoding, UTF-8 or Windows-1252, stay as they are.

## What it never touches

### Single gaps

These keep the whitespace they have, while the rest of the line is formatted. They get no note.

- **Text in quotes.**
- **The gaps beside a sign or a `not` inside an expression**, the padding of a bracket before one included: `( not ready)`, `( -a)`. Only a comma, the assignment `=` or a block word on the other side still sets that gap, as in `x = -1` and `if not ready then`. **Observed in CALYPSO:** `(not false)` gave `true` and `( not false)` gave `9999` (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-23). That a blank before a sign, as in `( -a)`, changes the result too is unverified (not verified on an installed 2021 build).
- **Both gaps of an operator directly before a sign**, such as `total==-1`, `2**-3` and `2 * -1`, or before a number that starts with its decimal point, such as `total-.5`. **Observed in CALYPSO:** `x = 2*-1` stored a non-numeric object description and `x = 2 * -1` stored `19997`, so neither stored `-2` (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17); see [Merged operator characters](lint.md#merged-operator-characters-error) and [Sign after an operator](lint.md#sign-after-an-operator-error).
- **An `and` or `or` with no space on one side, or with a tab beside it.** **Observed in CALYPSO:** `x = (1>0)and(2>0)` warned about a missing bracket and stored `9999` (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17); see [Logical word glued on its left](lint.md#logical-word-glued-on-its-left-error). With `a` at `true`, `a and true` gave `true` with spaces, and `9999` with a tab on either side of the `and`. An `and` glued only to a bracket on its right, as in `a and(b)`, gave the same as the spaced form (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-23). An `or` in these forms is unverified (not verified on an installed 2021 build).
- **The signs in exponents**: `1e-5`, `1d-5`, and the gaps in `1e -5`. **Observed in CALYPSO:** `x = 1e-5` stored `0.00001`, but `1e-5 + 1` evaluated to `-3` (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17); see [Number spelling inside an expression](lint.md#number-spelling-inside-an-expression-error). `1d-5` gave `0.00001` and `1d - 5` gave `-4` (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-23).
- **The padding around a signed number, a number with a signed exponent, or a number that starts with its decimal point**, when that number is all there is in the brackets or in one argument of a call: `( -5 )`, `( 1e-5 )`, `max( .5 , 2)`. The gap before a comma counts as padding. The one after a comma does not, and becomes one space. **Observed in CALYPSO:** in a group, the padding changed the value: `(1e-5)` gave `0.00001` and `( 1e-5 )` gave `-4`; `(.5)` gave `0.5`, and `( .5 )` and `(.5 )` gave `9999`; `text((-5))` gave `-5` and `text((-5 ))` gave `-5.0`. In a call, `min( 1e-5 ,2)` and `max( -9, -3 )` gave the same as without the padding (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-23). The padding around a number such as `.5` in a call is unverified (not verified on an installed 2021 build).
- **Both gaps around the `=` of a `for` header** whose start value begins with a sign, a `not` or a decimal point, or is one number with a signed exponent: `for i=-1 to 1`. **Observed in CALYPSO:** `for i=-1 to 1` ran three passes and `for i = -1 to 1` ran none; `for i=.5 to 2` ran two passes and `for i = .5 to 2` ran none (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-23). A start value that begins with a `not` or has a signed exponent is unverified (not verified on an installed 2021 build).
- **The gap between a name and its `[`**, and the gaps around a dot inside a name or an access, such as `part . x`. The dot of a number such as `.5` is not one of these: the number gets the normal space after `=`, a comma or a block word. That whitespace there changes nothing is unverified (not verified on an installed 2021 build).
- **The gap after `goto`**, and after a `next` with no loop to close. **Observed in CALYPSO:** a `goto` with three spaces before its label jumped to it (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-23). Other gaps after a `goto`, and the one after such a `next`, are unverified (not verified on an installed 2021 build).

```text
label="a  +  b"
ready=( not first )
total=2*(  -first )
total=first**-2
both=(first>1)and(second>1)
total=max( 1e-5 ,2)+list [1]
total=max(2,-5 )
total=.5+part . x
for i=-1 to 1
next i
goto   12
```

```text
label = "a  +  b"
ready = ( not first)
total = 2 * (  -first)
total = first**-2
both = (first > 1)and(second > 1)
total = max( 1e-5 , 2) + list [1]
total = max(2, -5 )
total = .5 + part . x
for i=-1 to 1
next i
goto   12
```

### `case` lines

A `case` line is indented and loses the whitespace at its end. Nothing inside it changes, and a comment glued to it stays glued. It gets no note.

```text
selectCase total
case 1+1,  3//both
size=2
endSelect
```

```text
selectCase total
    case 1+1,  3//both
        size = 2
endSelect
```

**Observed in CALYPSO:** with `a` at 2, `case a + 1` under `selectCase 3` did not match, and warned that the case has been used incorrectly (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17). With `n` at 20, `case n+1` under `selectCase n + 1` matched, and `case n + 1` did not; a `-` made the same difference. Several spaces after the `case` of `case 20` changed nothing (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-23).

### Lines left alone, with a note

On these lines nothing inside the line changes, and a note says why. Unless stated otherwise, they are still indented and still lose the whitespace at their end.

- **A line `pcm-fmt` cannot read in full**, or one with a character such as a no-break space where a gap should be. In a `for` header, this includes a `to` or `step` glued to a letter or found inside a name, as in `for i=1ton` and `for i = 1 to maxSteps`. `pcm-lint` reports such a header; see [`for`-header split](lint.md#for-header-split-warning).
- **An assignment to a name that starts with `goto`, `repeat` or `selectCase`**, in any letter case, and any other command that starts that way.
- **A line that starts with `next`, `until`, `case` or `endSelect` but is an ordinary command**, when the file keeps its indentation because its blocks do not pair.
- **A command that starts with a digit and holds a blank.** Without its blanks it could become a jump label, which runs nothing. **Observed in CALYPSO:** `5 KM=addToFile(…)` wrote its line to the file, and `5KM=addToFile(…)` wrote nothing (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17); see [Invalid assignment target](lint.md#invalid-assignment-target-error).
- **An `if` or `for` with a tab straight after it.** **Observed in CALYPSO:** an `if`, a tab and `1 == 2 then` did not test its condition: the body ran (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-23). The `for` is unverified (not verified on an installed 2021 build).
- **A line with two signs straight after its `=`**, such as `total=--first`.
- **A line that starts with a statement word glued to an operator**, such as `else=1`.
- **A line with an unclosed quote.** It keeps the whitespace at its end too, because that may be part of the text. **Observed in CALYPSO:** `name = "Trial plate` stored `Trial plat` (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17); see [Unterminated string literal](lint.md#unterminated-string-literal-error).

For the lines above with no observation, that other spacing could change how CALYPSO reads them is unverified (not verified on an installed 2021 build).

```text
gotoCount=1
5( 3 )
total=first+
else=1
total=--first
label="bore
size=1
```

```text
gotoCount=1
5( 3 )
total=first+
else=1
total=--first
label="bore
size = 1
```

```text
job:1: note: CALYPSO may read this line as a goto line, because it starts with goto. The spacing inside it is left as written.
job:2: note: This line starts with a digit, so without its spaces it could become a jump label. The spacing inside it is left as written.
job:3: note: This line cannot be read in full, or a gap in it holds something other than spaces and tabs. The spacing inside it is left as written.
job:4: note: With a space after it, the else at the start of this line could become a statement word. The spacing inside it is left as written.
job:5: note: Two signs follow the = of this line, and with a space before them they could read as one operator. The spacing inside it is left as written.
job:6: note: This line ends inside a quote. The spacing inside it is left as written. So is the whitespace at its end.
```

### Bare line feeds

<!-- docscheck-line-ends: lf -->

**Observed in CALYPSO:** `v = 1`, a line feed with no carriage return before it, and `w = 2` ran as one statement (checked on CALYPSO 2021, build 7.2.20, through `runPCMFile` on an idle scratch plan, 2026-12-17); see [Bare line feed](lint.md#bare-line-feed-error). The text on both sides of one stays exactly as written, and the file gets one note. Save the file with CR LF line ends, then format it.

```text
first=1
second=2
```

```text
first=1
second=2
```

```text
job:1: note: A line feed with no carriage return before it does not end a line, so the text around each one is left as written. Save the file with CR LF line ends.
```

## Notes

A note tells you what `pcm-fmt` left as written, where you might have expected a change. It is one line on stderr, `path:line: note: message`, and it never changes the exit status. There are three kinds:

- A line whose whole inside is left alone gets one, unless it is a `case` line. A single gap left alone gets none.
- A file whose blocks do not pair gets one, at the first line at fault.
- A file with bare line feeds gets one, at the first of them.

A line can draw more than one. Errors go to stderr too, as `path: error: message`.

## Command line

```sh
pcm-fmt job.txt                    # print the formatted script
pcm-fmt --write job.txt other.txt  # rewrite the files that change
pcm-fmt --check job.txt other.txt  # list the files that would change
pcm-fmt - < job.txt                # read standard input
```

Name each file; any suffix will do.

| Option | What it does |
| --- | --- |
| (none) | Prints the formatted script to stdout. Takes exactly one file. |
| `--write` | Rewrites each file in place, but only a file that changes. |
| `--check` | Lists the files that would change on stdout, one path per line, and writes nothing. |
| `--indent N` | Indents each block by `N` spaces, from 1 to 100, instead of 4. |
| `--help` | Prints the help and exits. |
| `--version` | Prints the version and exits: the release tag, or `dev` for a local build. |
| `--` | Ends the options, so a file name after it may start with a dash. |

A file name of `-` stands for standard input. It works alone and with `--check`, which lists it as `-`, but not with `--write`. `--write` and `--check` cannot be used together.

| Exit status | Meaning |
| --- | --- |
| `0` | Success. With `--check`, no file would change. |
| `1` | `--check` found a file that would change. |
| `2` | A usage or input failure, or a failed check of [the guarantee](#the-guarantee). It wins over `1`. |

With several files, one that fails does not stop the others.

While `--write` replaces a file, a copy of the old content stands beside it. The copy is removed afterwards, unless the write failed and could not be undone; the error then names the copy.

## Compatibility

This promise holds from v1.1.0 on, the first release that includes `pcm-fmt`. The tool shares its version number with `pcm-lint`, so a release may change only one of them.

Every release keeps [the guarantee](#the-guarantee): the output differs from the input only at neutral gaps.

These stay the same until the next major release:

- **Options** — `--write`, `--check`, `--indent`, `--help`, `--version`, and `-` for standard input.
- **Exit statuses** — `0`, `1` and `2`, as [described above](#command-line).
- **The default indentation** — four spaces.
- **The output of `--check`** — one path per line.

Notes and the wording of errors can change in any release. A new major version for either tool is a new major version for both.

| Release | What it may do |
| --- | --- |
| Major (`v2.0.0`) | Break the fixed surface. |
| Minor (`v1.2.0`) | Change the style. The release notes name the change. |
| Patch (`v1.1.1`) | Change the output only to fix a bug: output that breaks the guarantee, or that contradicts the style on this page. |

A minor release can therefore make `--check` list a file that passed before. To get the same result from run to run, for example in an automated check, pin one version.
