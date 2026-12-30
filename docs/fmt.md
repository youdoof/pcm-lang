# PCM formatter guide

<!--
Maintainers: `make check-docs` runs every example on this page against a fresh
build. An example is two column-0 ```pcm blocks with only whitespace between
them: a script, then the same script formatted. When pcm-fmt prints notes on
the script, a ```text block follows with the notes, and an example with no such
block fails if there is a note. The script runs as a file named `job`, with
CR LF line ends. Stdout must be the second block exactly, CR LF line ends
included, and stderr the third.

A marker line inside a heading's section, before its blocks, sets flags:

    <!- - docscheck-flags: --indent 2 - ->

and this one runs the section's scripts as written, with LF line ends:

    <!- - docscheck-line-ends: lf - ->

(both written without the spaces inside the dashes). Commands go in ```sh
blocks. Any other block fails the check, so every script here is one that runs.
-->

`pcm-fmt` tidies the spaces in PCM scripts for ZEISS CALYPSO 2021: the indentation, the spaces inside a line and the spaces at its end. Here is a messy script, and then what `pcm-fmt` makes of it:

```pcm
if foo==1 then
bar=max( foo,baz )*2
else
bar=0//nothing here
endif
```

```pcm
if foo == 1 then
    bar = max(foo, baz) * 2
else
    bar = 0 //nothing here
endif
```

It changes only spaces and tabs, and leaves them alone wherever there is reason to think that a change could alter what the script does. It is not a repair tool. If the spacing itself is the fault, `pcm-fmt` keeps it, and [`pcm-lint`](/docs/lint.md) can report it.

## The guarantee

Your files stay as they are unless you add `--write`.

A **neutral gap** is a place where changing the spaces and tabs does not change what the script does. `pcm-fmt` has a fixed list of these places, given under [What it changes](#what-it-changes). On every run, before it writes anything, it checks three things:

- The output differs from your script only at places on the list.
- Every statement is still the same kind of statement, and each of its parts, such as a target, a value or a condition, still holds the same words and symbols.
- Formatting the output again changes nothing.

If a check fails, `pcm-fmt` writes nothing for that file, prints an error that names the line, and exits with status `2`. That is a fault in `pcm-fmt`, not in your script.

These checks compare text. They cannot show that CALYPSO ignores the spacing at a place on the list. Runs in CALYPSO have shown that for most of the rules. Each rule below says what is not verified.

## Command line

You run `pcm-fmt` in a terminal: a window where you type a command and press Enter. [Install pcm-lint and pcm-fmt](/docs/install.md) shows how to download it for Windows or Linux and open a terminal in its folder. There, type `.\pcm-fmt.exe` on Windows or `./pcm-fmt` on Linux where the commands below say `pcm-fmt`.

First list the files that would change, one path per line. `--check` writes nothing:

```sh
pcm-fmt --check foo.txt bar.txt
```

Then read the result for one file. Without `--write` or `--check`, `pcm-fmt` takes exactly one file and prints the formatted script in the terminal (on stdout):

```sh
pcm-fmt foo.txt
```

Then rewrite the files that change. `--write` replaces their old content, so keep a copy first if you may want it back:

```sh
pcm-fmt --write foo.txt bar.txt
```

Name each file; any suffix will do. Put a path that holds spaces in quotes. You cannot use `--write` and `--check` together.

| Other options | What they do |
| --- | --- |
| `--indent N` | Indents each block by `N` spaces, from 1 to 100, instead of 4. |
| `--help` | Prints the help and exits. |
| `--version` | Prints the version and exits: the release tag, or `dev` for a local build. |
| `--` | Ends the options, so a file name after it may start with a dash. |
| `-` | In place of a file name, reads standard input, as in `pcm-fmt - < foo.txt` on Linux. `--check` lists it as `-`. Does not work with `--write`. |

When it ends, `pcm-fmt` gives an exit status, which a batch file can read:

| Exit status | Meaning |
| --- | --- |
| `0` | Success. With `--check`, no file would change. |
| `1` | `--check` found a file that would change. |
| `2` | A usage or input failure, or a failed check of [the guarantee](#the-guarantee). It wins over `1`. |

With several files, one that fails does not stop the others. While `--write` replaces a file, a copy of the old content stands beside it. The copy is removed afterwards, unless the write failed and could not be undone; the error then names the copy.

## What it changes

Spacing inside a line changes only when `pcm-fmt` can read the whole line. The exceptions are under [What it never touches](#what-it-never-touches).

`pcm-fmt` never adds, removes, breaks or joins lines, so line numbers stay valid. Line ends, a byte order mark and the encoding (UTF-8 or Windows-1252) stay as they are.

**Observed in CALYPSO:** In the recorded runs, the changes described here altered no result. The [evidence file](/docs/evidence/fmt.md) lists the spacings that ran, and "Not verified" below names those that did not.

### Assignments and operators

One space goes on each side of the assignment `=`, and of an operator between two operands (the values it works on). Several spaces around `and` or `or` become one.

A `-` or `+` is an operator only when an operand stands directly to its left. Otherwise it is a sign, and it stays next to its number or name.

```pcm
foo=bar+2*baz
foo  =  bar**2
foo=(bar>=1)   and   (bar<=9)
foo=bar -12
foo=-12
```

```pcm
foo = bar + 2 * baz
foo = bar ** 2
foo = (bar >= 1) and (bar <= 9)
foo = bar - 12
foo = -12
```

**Documented:** Blanks are not permitted in names and formulas, yet the manual then shows assignments written with spaces (2021 manual, p. 1-60).

**Not verified:** Spacings around operators that are not in the evidence file, such as several spaces around `-` or `*`, or tabs around `/`.

### Calls and brackets

In a call, no space goes before a comma and one goes after it. The spaces just inside `( )` and `[ ]` go, and so do those between a function's name and its `(`. Some signs and numbers keep the spaces beside them; see [Single gaps](#single-gaps).

```pcm
foo = max (bar ,baz,1)
foo = ( bar+baz )*2
foo = bar[ baz+1 ]
```

```pcm
foo = max(bar, baz, 1)
foo = (bar + baz) * 2
foo = bar[baz + 1]
```

**Not verified:** A tab beside a comma, before the `(` of a call, or inside the brackets of an index you assign to.

### Block headers

- One space goes after `if`, `for`, `until` and `selectCase`, and after a `next` that closes a loop.
- One space goes before `then`, and on each side of `to` and `step`.
- A `then` written straight after a number, a quote or a closing bracket is split from it. One written after a letter stays, because it may be the end of a longer name, such as `strengthen`.
- A `to` or `step` is split from a number, a quote, a bracket or a sign. One next to a letter may be part of a name, so the whole line is [left alone](#lines-left-alone-with-a-note).

```pcm
for   foo=1  to  bar   step 2
if   baz[foo]>=5then
bar=bar+foo
endif
next   foo
for foo=(5)to-1 step(-2)
next foo
```

```pcm
for foo = 1 to bar step 2
    if baz[foo] >= 5 then
        bar = bar + foo
    endif
next foo
for foo = (5) to -1 step (-2)
next foo
```

**Not verified:**

- Splitting a `to` or `step` from a quote, a square bracket, a plus sign, or a number that is not whole, such as `1.5`, `.5` or `1e-5`.
- Splitting a `then` from a quote or a square bracket.
- A tab in a header, except straight after `if`, `until` or `selectCase`.

### Indentation

Each open block indents its lines by four spaces, or by the width you give with `--indent`. Tabs at the start of a line become spaces.

- The bodies of `if`, `else`, `for` and `repeat` go one level in. The closing line and `else` line up with the opener.
- `case` and `caseElse` go one level inside `selectCase`, and their bodies one level further.
- The lines between `defineFunctionStart` and `defineFunctionEnd` go one level in.
- A jump label is indented like any other line.
- A comment on its own line takes the level of the body it sits in. Comments directly above a `case` or `caseElse` line up with it.

```pcm
defineFunctionStart("foo")
selectCase bar
// first
case 1
baz = 1
// the rest
caseElse
repeat
baz = baz + 1
until baz > bar
endSelect
defineFunctionEnd("baz")
```

```pcm
defineFunctionStart("foo")
    selectCase bar
        // first
        case 1
            baz = 1
        // the rest
        caseElse
            repeat
                baz = baz + 1
            until baz > bar
    endSelect
defineFunctionEnd("baz")
```

**Not verified:** An indented `repeat` body, and a label or a function body indented by a tab.

If the blocks do not pair, `pcm-fmt` cannot know the levels. The whole file then keeps its indentation, and one note names a line at fault. The other rules still apply.

```pcm
if foo then
  bar=1
```

```pcm
if foo then
  bar = 1
```

```text
job:1: note: This if block has no endif line. The whole file keeps its indentation.
```

The same happens when CALYPSO may pair the blocks differently from how the script looks, for example when a name inside a `for` starts with `next`.

**Observed in CALYPSO:** The line `nextstep=0` closed a loop (see [Malformed `next` closer](/docs/lint.md#malformed-next-closer-error)) ([record](/docs/evidence/fmt.md#a-name-that-starts-with-next-closes-a-loop)).

**Not verified:** That names starting with the other block words count as block lines too.

### Line ends and comments

Spaces and tabs at the end of a line go, on comment lines and blank lines too.

A comment written straight after the code gets one space before it. A gap that is already there keeps its width, so comments you lined up stay lined up. The text of a comment never changes, except for the spaces at its end. A line that starts with a digit, such as the jump label `12`, keeps a comment glued to it.

```pcm
foo=1//no gap
bar=2   // three spaces
12//a jump label
```

```pcm
foo = 1 //no gap
bar = 2   // three spaces
12//a jump label
```

**Documented:** Everything from `//` to the end of the line is ignored (2021 manual, p. 1-60).

**Not verified:**

- Spaces and tabs at the end of statements other than assignments, `if` and `endif`.
- A space added before a comment that follows anything but a number.
- That such a space could stop a line that starts with a digit from being a jump label.

## What it never touches

### Single gaps

These keep the whitespace they have, while the rest of the line is formatted. They get no note.

- **Text in quotes.**
- **The gaps beside a sign or a `not` inside an expression**, including the padding of a bracket before one: `( not foo)`, `( -foo)`. Only a comma, the assignment `=` or a block word on the other side still sets that gap, as in `foo = -1` and `if not foo then`.
- **Both gaps of an operator directly before a sign**, such as `foo==-1` and `2 * -1`, or before a number that starts with its decimal point, such as `foo-.5`.
- **An `and` or `or` with no space on one side, or with a tab beside it.**
- **The signs in exponents**, `1e-5` and `1d-5`, and the gaps in `1e -5`.
- **The padding around some numbers** that are all there is in the brackets or in one argument of a call: a signed number, a number with a signed exponent, or one that starts with its decimal point, as in `( -5 )`, `( 1e-5 )` and `max( .5 , 2)`. The gap before a comma counts as padding; the one after it becomes one space.
- **The gap between an opening bracket and a number that starts with its decimal point**, even if more follows, as in `( .5 + 1)`.
- **Both gaps around the `=` of a `for` header** whose start value begins with a sign, a `not` or a decimal point, or is one number with a signed exponent, as in `for i=-1 to 1`.
- **The gap between a name and its `[`**, and the gaps around a dot inside a name or an access, such as `foo . bar`. The dot of a number such as `.5` does not count: the number gets the normal space after `=`, a comma or a block word.
- **The gap after `goto`**, and after a `next` with no loop to close.

```pcm
foo="a  +  b"
foo=( not bar )
foo=( .5+1 )
foo=max( 1e-5 ,2)+bar [1]
for i=-1 to 1
next i
```

```pcm
foo = "a  +  b"
foo = ( not bar)
foo = ( .5 + 1)
foo = max( 1e-5 , 2) + bar [1]
for i=-1 to 1
next i
```

**Observed in CALYPSO:** At these gaps, spacing changed the result. In the `and` row, `foo` is `true`.

| Script | Result | Other spacing | Result | Proof |
| --- | --- | --- | --- | --- |
| `(not false)` | `true` | `( not false)` | `9999` | [record](/docs/evidence/fmt.md#a-blank-before-not) |
| `(.5)` | `0.5` | `( .5 )` | `9999` | [record](/docs/evidence/fmt.md#padding-around-a-number-in-brackets) |
| `(1e-5)` | `0.00001` | `( 1e-5 )` | `-4` | [record](/docs/evidence/fmt.md#padding-around-a-number-in-brackets) |
| `foo and true` | `true` | a tab beside the `and` | `9999` | [record](/docs/evidence/fmt.md#a-tab-beside-and-and-and-glued-on-its-right) |
| `1d-5` | `0.00001` | `1d - 5` | `-4` | [record](/docs/evidence/fmt.md#blanks-around-the-sign-of-a-d-exponent) |
| `for i=-1 to 1` | three passes | `for i = -1 to 1` | no pass | [record](/docs/evidence/fmt.md#spaces-around--in-a-for-header) |

Some lines are wrong as they stand, and `pcm-fmt` keeps them that way. [`pcm-lint`](/docs/lint.md) reports all of these:

- Neither `2*-1` nor `2 * -1` gave `-2` ([record](/docs/evidence/fmt.md#a-sign-after-)).
- `1e-5 + 1` gave `-3` ([record](/docs/evidence/fmt.md#exponents-inside-an-expression)).
- `(1>0)and(2>0)` gave `9999` ([record](/docs/evidence/fmt.md#and-glued-on-its-left)).

**Not verified:**

- That a blank before a sign, as in `( -foo)`, changes the result too.
- That the blank in `( .5 + 1)` changes the result.
- An `or` with no space or with a tab.
- The padding around a number such as `.5` in a call.
- A `for` start value that begins with a `not` or has a signed exponent.
- That spaces between a name and its `[`, or around a dot, change nothing.
- Gaps after a `goto`, except three spaces, which still jumped, and the gap after a `next` with no loop.

### `case` lines

A `case` line is indented and loses the whitespace at its end. Nothing inside it changes, and a comment glued to it stays glued. It gets no note.

```pcm
selectCase foo
case 1+1,  3//both
bar=2
endSelect
```

```pcm
selectCase foo
    case 1+1,  3//both
        bar = 2
endSelect
```

**Observed in CALYPSO:** Spaces can change whether a `case` matches. With `n` at 20, `case n+1` matched under `selectCase n + 1`, and `case n + 1` did not ([record](/docs/evidence/fmt.md#spacing-in-a-case-value)).

### Lines left alone, with a note

On these lines nothing inside the line changes, and a note says why. They still lose the whitespace at their end, and are still indented unless the whole file keeps its indentation.

- **A line `pcm-fmt` cannot read in full**, or one with a character such as a no-break space where a gap should be. In a `for` header, this includes a `to` or `step` glued to a letter or found inside a name, as in `for i=1ton` and `for i = 1 to maxSteps`. `pcm-lint` [reports such a header](/docs/lint.md#for-header-split-warning).
- **An assignment to a name that starts with `goto`, `repeat` or `selectCase`**, in any letter case, and any other command that starts that way. With `repeat` or `selectCase`, the whole file keeps its indentation.
- **An ordinary command that starts with `next`, `until`, `case` or `endSelect`**, when the whole file keeps its indentation.
- **A command that starts with a digit and holds a blank.** Without its blanks it could become a jump label, which runs nothing.
- **An `if` or `for` with a tab straight after it.** The whole file keeps its indentation.
- **A line with two signs straight after its `=`**, such as `foo=--bar`.
- **A line that starts with a statement word glued to an operator**, such as `else=1`.
- **A line with an unclosed quote.** It keeps the whitespace at its end too, because that may be part of the text.

```pcm
gotoFoo=1
foo=bar+
foo="bar
baz=1
```

```pcm
gotoFoo=1
foo=bar+
foo="bar
baz = 1
```

```text
job:1: note: CALYPSO may read this line as a goto line, because it starts with goto. The spacing inside it is left as written.
job:2: note: This line cannot be read in full, or a gap in it holds something other than spaces and tabs. The spacing inside it is left as written.
job:3: note: This line ends inside a quote. The spacing inside it is left as written. So is the whitespace at its end.
```

**Observed in CALYPSO:**

- `5 KM=addToFile(…)` wrote its line to the file, and `5KM=addToFile(…)` wrote nothing ([record](/docs/evidence/fmt.md#a-command-that-starts-with-a-digit)).
- An `if` with a tab after it ran its body although the condition was false ([record](/docs/evidence/fmt.md#a-tab-after-if)).
- An unclosed quote lost the last character of the text ([record](/docs/evidence/fmt.md#an-unclosed-quote)).

**Not verified:** That different spacing could change how CALYPSO reads the other lines in this list, including a `for` with a tab.

### Bare line feeds

<!-- docscheck-line-ends: lf -->

Windows ends a line with two characters, CR LF. A line feed (LF) without the carriage return (CR) does not end a line in CALYPSO. `pcm-fmt` leaves the text on both sides of one exactly as written, and gives the file one note. Save the file with CR LF line ends, then format it.

```pcm
foo=1
bar=2
```

```pcm
foo=1
bar=2
```

```text
job:1: note: A line feed with no carriage return before it does not end a line, so the text around each one is left as written. Save the file with CR LF line ends.
```

**Observed in CALYPSO:** `v = 1`, a bare line feed and `w = 2` ran as one statement through `runPCMFile` (see [Bare line feed](/docs/lint.md#bare-line-feed-error)) ([record](/docs/evidence/fmt.md#a-bare-line-feed)).

## Notes

A note tells you what `pcm-fmt` left as written. It is one line on stderr, the error output: `path:line: note: message`. In the examples above, the file is named `job`. Notes never change the exit status, and one line can draw more than one. Blocks that do not pair get one note for the whole file, and so do bare line feeds. Errors go to stderr too, as `path: error: message`.

## Compatibility

This promise holds from v1.1.0 on, the first release that includes `pcm-fmt`. The tool shares its version number with `pcm-lint`, so a release may change only one of them, and a new major version for either is one for both.

Every release keeps [the guarantee](#the-guarantee). These stay the same until the next major release:

- **Options:** `--write`, `--check`, `--indent`, `--help`, `--version`, and `-` for standard input.
- **Exit statuses:** `0`, `1` and `2`.
- **The default indentation:** four spaces.
- **The output of `--check`:** one path per line.

Notes and the wording of errors can change in any release.

| Release | What it may do |
| --- | --- |
| Major (`v2.0.0`) | Break the list above. |
| Minor (`v1.2.0`) | Change the style. The release notes name the change. |
| Patch (`v1.1.1`) | Change the output only to fix a bug: output that breaks the guarantee, or that contradicts the style on this page. |

A minor release can therefore make `--check` list a file that passed before. To get the same result every time, for example in an automated check, stay on one version.
