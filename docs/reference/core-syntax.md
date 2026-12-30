# Core syntax

A PCM script is a list of lines that CALYPSO runs from top to bottom. This page shows how to write one line so that CALYPSO reads it the way you meant it.

| You want to | Go to |
| --- | --- |
| Leave a note in the script | [Comments](#comments) |
| Know where a space matters | [Spaces and empty lines](#spaces-and-empty-lines) |
| Choose a name that works | [Names](#names) |
| Write a number, a *String* or a yes/no value | [Kinds of values](#kinds-of-values) |
| Calculate, compare or combine conditions | [Operators](#operators) |
| Use a ready-made function | [Calling functions](#calling-functions) |
| Turn a *Number* into readable characters | [Numbers as Strings](#numbers-as-strings) |

The names `foo`, `bar` and `baz` in the examples are old programmers' placeholders. They mean nothing, and you can use any other name. Where they come from is worth looking up. `display` shows a value in a window, and the comment beside it says what you get.

## Comments

A comment is a note for people. CALYPSO skips it.

```pcm
// This whole line is a comment
foo = 5  // so is this part
display(foo)  // 5
```

**Documented:** (2021 manual, p. 1-60) Everything from `//` to the end of the line is ignored.

A `//` counts inside quotes too, so keep it out of a *String*. Join two pieces instead:

<!-- docscheck-expect: 2: error [unterminated-string] -->

```pcm
// Wrong: the line ends at the //
foo = "A//B"

// Right
foo = "A/" + "/B"
```

**Observed in CALYPSO:** `"A//B"` gave an empty *String*, with a warning about a missing quotation mark. ([record](/docs/evidence/core-syntax.md#a--inside-quotes))

## Spaces and empty lines

Spaces make a script easier to read, and in most places they change nothing. Put one on each side of `=` and of an operator such as `+`, and write one statement on each line.

**Observed in CALYPSO:** These changed nothing. ([record](/docs/evidence/core-syntax.md#spaces-that-change-nothing))

- Empty lines, and lines with only a comment.
- Spaces or tabs at the start of a line in an `if`, `for` or `selectCase` block. Use them to indent it.
- Spaces or tabs at the end of an assignment, an `if` or `endif` line, a comment or an empty line.
- One space on each side of `=` in an assignment, or of an operator such as `+` or `<` in an assignment or an `if` condition.

**Observed in CALYPSO:** Here a space or a tab did change the result. ([record](/docs/evidence/core-syntax.md#spaces-that-change-the-result))

| You write | What happened | Write instead |
| --- | --- | --- |
| `case foo + 1` | The case did not match a value equal to `foo + 1`. CALYPSO warned `'case  foo + 1' has been used incorrectly.` | `case foo+1` |
| `for foo = -1 to 1` | The loop never ran. | `for foo=-1 to 1` |
| `( not false)` | The result was `9999`. | `(not false)` |
| A tab before or after `and` | The result was `9999`, after a warning that a parameter with the name `foo and bar` is not defined. | A space on each side |
| `( 1e-5 )` | The result was `-4`. | `0.00001` |
| `( .5 )` | The result was `9999`. | `0.5` |

[`pcm-fmt`](/docs/fmt.md) sets the spaces for you and leaves the places alone where they matter.

- **Documented:** The manual says that names and formulas must not contain blanks (2021 manual, p. 1-60). Its own examples on the same page have blanks around `=`.
- **Not verified:** Whether a formula box accepts spaces. The runs above were scripts. Leave spaces out there.

## Names

You choose the names of your [parameters](/docs/reference/parameters.md). CALYPSO fixes the names of functions and of words such as `if`.

<!-- docscheck-expect: 2: error [digit-led-target] -->
<!-- docscheck-expect: 3: error [two-name-target] -->

```pcm
// Wrong: starts with a digit, has a space in it
2foo = 12
foo bar = 12

// Right
foo2 = 12
foo_bar = 12
```

**Documented:** (2021 manual, pp. 1-10 and 1-60)

- Use letters and digits. The first character must not be a digit.
- Do not use spaces. Some names in the manual's examples have them anyway. Do not copy those.
- Capitals count: `foo` and `Foo` are two different names. The same goes for functions and for words such as `if`.

An underscore `_` is safe: the manual uses it in `radius_1`. For what you see after a wrong name, go to [What goes wrong](/docs/reference/parameters.md#what-goes-wrong) on the Parameters page.

## Kinds of values

Every value is of one kind, and the way you write it decides which.

**Documented:** (2021 manual, pp. 1-10–1-11 and 1-60)

| Kind | Example | How to write it |
| --- | --- | --- |
| *Number* | `42`, `2.5`, `-0.125` | With a decimal point, never a comma. |
| *String* | `"Circle"`, `"A7"` | Characters between straight double quotes. Without quotes, `A7` is the name of a parameter. |
| *Boolean* | `true`, `false` | Without quotes. `"true"` is a *String*. |
| *List* | `list(3, 8, 5)` | With [`list`](/docs/reference/functions/list.md). It holds several values. |
| Point | `point(10, 20, 5, 0, 0, 1)` | With [`point`](/docs/reference/functions/point.md). |
| Vector | `vector(10, 12, 0)` | With [`vector`](/docs/reference/functions/vector.md). |

A *Boolean* is the answer to a yes/no question. You get one when you [compare](#compare) two values, and you need one after `if` and `until`.

### `true`, `false` and `pi`

CALYPSO knows these three without your help. Write them in small letters.

**Observed in CALYPSO:** `pi` gives the number π, without quotes and without parentheses. `TRUE` also gave `true`. After `PI = 4`, `PI` gave 4 and `pi` still gave π, so do not use any of the three as a name. ([record](/docs/evidence/core-syntax.md#pi-and-true-in-capitals))

### A quotation mark in a String

Write it twice, or use [`qm()`](/docs/reference/functions/qm.md).

```pcm
display("say ""foo""")  // say "foo"
```

**Observed in CALYPSO:** Two quotation marks inside a *String* gave one. An apostrophe, as in `"it's fine"`, needs nothing. ([record](/docs/evidence/core-syntax.md#quotation-marks-inside-a-string))

### Mistakes in a value

**Observed in CALYPSO:** The warnings for a missing quotation mark call it an exclamation mark. ([record](/docs/evidence/core-syntax.md#mistakes-in-a-value))

| You write | What you see | What `foo` holds |
| --- | --- | --- |
| `foo = 12,5` | `The number 12,5 contains a comma instead of a decimal point` | Nothing. Reading it warns and gives `9999`. |
| `foo = "Trial plate` | `Second exclamation mark missed at:  Trial plate`, twice | `Trial plat`. The last character is gone. |
| `foo = "` | See below | `9999` |
| A single `"` too many in the middle of a *String* | See below | The *String*, with the extra `"` in it. |

The script goes on after each of these, with the wrong value. Fix the line and run it again.

**Not verified:** Whether the last two lines cause the warning `Second exclamation mark missed at:  [End of Line]`. It came up once in each of the two test scripts, and once with an internal error after it, but neither window names a line.

## Operators

An operator is a sign or a word that makes a new value out of the values beside it.

### Calculate

**Documented:** (2021 manual, pp. 1-61 and 1-65)

| Operator | What it gives | Example | Result |
| --- | --- | --- | --- |
| `+` | The sum | `7 + 2` | 9 |
| `-` | The difference | `7 - 2` | 5 |
| `*` | The product | `7 * 2` | 14 |
| `/` | The quotient | `7 / 2` | 3.5 |
| `**` | The power | `7 ** 2` | 49 |
| `+` between *Strings* | Both *Strings* as one | `"foo" + "bar"` | `foobar` |

**Observed in CALYPSO:** `"5" + 1` gave `51`, because `+` joined instead of adding. Turn a *String* into a *Number* with [`val`](/docs/reference/functions/val.md) before you calculate with it. ([record](/docs/evidence/core-syntax.md#a-string-in-a-calculation))

### Compare

A comparison gives a *Boolean*, `true` or `false`.

**Documented:** (2021 manual, p. 1-61) In the examples, `foo` is 5.

| Operator | Is true when | Example | Result |
| --- | --- | --- | --- |
| `==` | Both sides are equal | `foo == 5` | `true` |
| `<>` | The sides differ | `foo <> 5` | `false` |
| `<` | The left side is smaller | `foo < 8` | `true` |
| `>` | The left side is larger | `foo > 8` | `false` |
| `<=` | The left side is smaller or equal | `foo <= 5` | `true` |
| `>=` | The left side is larger or equal | `foo >= 8` | `false` |

Two equals signs compare. One equals sign stores a value.

<!-- docscheck-expect: 4: error [single-equals-in-condition] -->

```pcm
foo = 5

// Wrong
if foo = 5 then
    display("bar")
endif

// Right
if foo == 5 then
    display("bar")
endif
```

- **Observed in CALYPSO:** With a single `=`, neither the lines after `if` nor those after `else` ran, and CALYPSO warned that the condition `does not supply a boolean value`. The reverse is silent: `foo == 2` on a line of its own does not change `foo`, and nothing warns you. ([record](/docs/evidence/core-syntax.md#one-equals-sign-and-two))
- **Documented:** Some of the manual's examples compare with a single `=` (2021 manual, p. 1-63). Its table of operators has `==` (p. 1-61).
- **Observed in CALYPSO:** A *String* and a *Number* are not equal, even with the same digits: `"5" == 5` gave `false`. `"a" < "B"` gave `true`, so the small letter came before the capital one. ([record](/docs/evidence/core-syntax.md#comparing-strings))
- **Known from use:** `==` and `<>` also compare two *Booleans*.

### Combine conditions

These three work on *Booleans*. Put each condition in parentheses.

**Documented:** (2021 manual, pp. 1-62–1-63) In the examples, `foo` is 5.

| Operator | Is true when | Example | Result |
| --- | --- | --- | --- |
| `and` | Both sides are true | `(foo > 1) and (foo > 8)` | `false` |
| `or` | At least one side is true | `(foo > 1) or (foo > 8)` | `true` |
| `not` | The condition after it is false | `not (foo > 8)` | `true` |

- **Observed in CALYPSO:** `and` and `or` also give a result when a side is not a *Boolean*, and it is of no use to you: `5 or 3` gave `7`, and `true and 5` gave `5`. ([record](/docs/evidence/core-syntax.md#and-and-or-with-numbers))
- **Not verified:** Whether `and` and `or` work out both sides even when the first one already decides the result. If the second side only makes sense when the first is true, use two `if` blocks, one inside the other.

### Which operator goes first

Put parentheses around each part that belongs together. Then the order below does not matter to you, or to the next person who reads the script.

```pcm
display(2 + 3 * 4)  // 14
display((2 + 3) * 4)  // 20
```

**Documented:** `*` and `/` come before `+` and `-` (2021 manual, p. 1-60).

**Observed in CALYPSO:** Without parentheses, these gave the results in the table. Do not count on CALYPSO to compare first and combine later. ([record](/docs/evidence/core-syntax.md#which-operator-goes-first))

| You write | Result | A reading that fits |
| --- | --- | --- |
| `2**3**2` | `64` | `(2**3)**2` |
| `-2**2` | `-4` | `-(2**2)` |
| `true or false and false` | `false` | `(true or false) and false` |
| `1 == 1 or 2 == 3` | `false` | `((1 == 1) or 2) == 3` |
| `0 + 1 > 0` | `true` | `(0 + 1) > 0` |
| `1 > 0 + 1` | `9999` | `(1 > 0) + 1`, a sum with a *Boolean* |

**Not verified:** The order itself. All these results fit one order: first `**`, then `*` and `/`, then everything else from left to right, with comparisons, `and` and `or` among "everything else". Other mixes may differ.

### Mistakes with operators

**Observed in CALYPSO:** These give a wrong value, and the script goes on. ([record](/docs/evidence/core-syntax.md#mistakes-with-operators))

| You write | What you get | Write instead |
| --- | --- | --- |
| `2 * -1` | `19997` | `2 * (-1)` |
| `.5 + 1` | `10000` | `0.5 + 1` |
| `1e-5 + 1` | `-3` | `0.00001 + 1` |
| `true and not false` | `9999` | `true and (not false)` |
| `not 1 > 2` | `9999` | `not (1 > 2)` |
| `(1>0)and(2>0)` | `Second bracket missed at:  (2>0` and `9999` | `(1 > 0) and (2 > 0)` |
| `1/0` | An internal error about a zero denominator, and `9999` | Check that the divisor is not 0 first. |

**Not verified:** Which of the other lines cause a warning or an internal error. The test script showed several, among them `Parameter:  is not defined.` with no name in it, but those windows do not name a line.

**Linter-only:** `pcm-lint` reports a [sign after an operator](/docs/lint.md#sign-after-an-operator-error), a [number such as `.5` or `1e-5` in a calculation](/docs/lint.md#number-spelling-inside-an-expression-error), a misplaced [`not`](/docs/lint.md#not-after-an-operator-error) and a [glued `and` or `or`](/docs/lint.md#logical-word-glued-on-its-left-error) before you run the script.

## Calling functions

A function does a job for you, such as rounding a number. To call it, write its name and then its **arguments**, the values it works with, in parentheses.

```pcm
foo = mod(17, 5)
display(foo)  // 2
display(max(foo, 1 + 6))  // 7
```

**Documented:** (2021 manual, p. 1-60)

- Put commas between the arguments.
- Capitals count, so copy the name as the [list of functions](/docs/reference/functions/) shows it.
- Keep the parentheses when there is nothing to put in them, as in `getActual()`.

**Observed in CALYPSO:** An argument can hold other calls and an operator, as in `text(qm() == chr(34))`. A space before the parenthesis, as in `sin (0)`, changes nothing. ([record](/docs/evidence/core-syntax.md#calls-that-work))

### Mistakes in a call

If CALYPSO cannot work out a value, you often get `9999` in its place. When you see a `9999` that you did not expect, look for the first warning, not the last one.

**Observed in CALYPSO:** What you get from `foo = …` with a mistake in the call. ([record](/docs/evidence/core-syntax.md#mistakes-in-a-call))

| You write | What happens | What is wrong |
| --- | --- | --- |
| `foo = SIN(0)` | `Function: SIN not defined`. `foo` gets no value. | Wrong capitals. |
| `foo = nosuch(1)` | `Function: nosuch not defined`. `foo` gets no value. | There is no such function. |
| `foo = sin()` | `foo` is `9999`. | The argument is missing. |
| `foo = 1 + sin()` | `foo` is `9999`, not 10000. | The argument is missing here too. |
| `foo = sin("zero")` | `foo` is `9999`. | A *String* where a *Number* belongs. |
| `foo = 1 + (2` | `Second bracket missed at:  (2`. `foo` is `9999`. | The closing parenthesis is missing. |
| `foo = mod(7)` | `foo` is `0`. | The second argument is missing. |
| `foo = sin(0, 90)` | `foo` is `0`, the same as for `sin(0)`. | One argument too many. |

All of these lines except `1 + (2` ran in a script that had set a parameter named `sin` before. In that script, `sin(0)` still gave `0`.

A result such as the last two looks fine and is not. Compare the number of arguments with the page of the function.

**Not verified:** Whether the wrong calls of `sin` give the same in a script without a parameter named `sin`.

**Not verified:** Which of these lines cause an internal error. The test scripts showed several near the lines that gave `9999`, and one near `mod(7)` and `sin(0, 90)`, but the windows do not name a line.

**Linter-only:** `pcm-lint` reports an [unknown name](/docs/lint.md#unknown-function-name-error), [wrong capitals](/docs/lint.md#miscased-function-name-error) and a [missing parenthesis](/docs/lint.md#unbalanced-group-error).

## Numbers as Strings

When you turn a *Number* into a *String*, it may not look the way you wrote it.

**Observed in CALYPSO:** ([record](/docs/evidence/core-syntax.md#numbers-as-strings))

| You write | What you get |
| --- | --- |
| `text(mod(22, 8))` | `6` |
| `text(2.5)` | `2.5d` |
| `text(round(35.335, 2))` | `35.34d` |
| `text(sqrt(225))` | `15.0d` |
| `text(angle(1, 30, 0))` | `(3 / 2)` |
| `foo = 7/2`, then `text(foo)` | `3.500000000000000` |
| `7/2`, selected in the editor, then **Compute** | `3.500000` |

- If people will read the result, use [`formatL`](/docs/reference/functions/formatL.md) and choose the number of decimal places.
- **Not verified:** What decides whether you get a `d` or extra zeros. Do not cut off the last character to get rid of a `d`: when there is none, you lose a digit.
