# Expressions and function calls

An expression produces a value. For example, `2+3*4` produces a number and `2<3` produces a Boolean. Use an expression on the right side of an assignment, as a function argument, or as a measurement-plan formula.

To try the examples on this page in ZEISS CALYPSO 2021, select **one expression at a time** in the PCM editor of an idle scratch measurement plan and choose **Compute**. These examples need no parameters, features, or prior measurements. See the CALYPSO 2021 PCM manual, “Testing a PCM expression” (p. 1-25). Unless a statement is marked **Documented** or **Observed in CALYPSO**, the results below are unverified (not verified on an installed 2021 build).

## Operator precedence and parentheses

**Documented:** PCM multiplies and divides before adding and subtracting. `**` means power. See the CALYPSO 2021 PCM manual, “PCM syntax” (p. 1-60) and “Arithmetic and comparative operators in PCM” (p. 1-61). “Logical operators” (pp. 1-62–1-63) shows `and`, `or`, and `not` with parenthesized expressions.

Parentheses make a group evaluate as one operand. The model below applies `not` to the following operand, then reduces the binary operators in this order:

1. Powers (`**`).
2. Multiplication and division (`*`, `/`).
3. Addition, subtraction, comparisons, and `and` and `or` (`+`, `-`, `<`, `>`, `<>`, `==`, `>=`, `<=`, `and`, `or`).

Within each group of operators above, the model works from left to right, including chains of powers and mixtures of `and` and `or`. The multiplication-before-addition rule is the documented part above. **Observed in CALYPSO:** assignments that read the result back matched the tiering and the left-to-right rule (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17). `2**3**2` stored `64`, and `true or false and false` stored `false`. `1 == 1 or 2 == 3` stored `false`, where comparing each side first gives `true`. `1 > 0 + 1` stored `9999` after an internal error dialog, as adding `1` to the truth value of `1 > 0` would, while `0 + 1 > 0` stored `true`. `-2**2` stored `-4`.

The values in the table below follow that model. The `2**3**2` and `true or false and false` rows are observed as above; the others are unverified (not verified on an installed 2021 build).

| Expression | Value | How it groups |
| --- | --- | --- |
| `2+3*4` | `14` | Multiplication first. |
| `(2+3)*4` | `20` | Addition inside parentheses first. |
| `2**3**2` | `64` | Grouped as `(2**3)**2`. |
| `2**(3**2)` | `512` | The inner power is the exponent. |
| `2**-3` | `-2` | PCM treats the missing operand before `-` as zero: `(2**0)-3`. |
| `2**(-3)` | `0.125` | The parentheses make `-3` the exponent. |
| `true or false and false` | `false` | Grouped as `(true or false) and false`. |
| `true or (false and false)` | `true` | The parentheses make `and` apply first. |

Write a negative exponent in parentheses, as in `2**(-3)`. When mixing arithmetic and comparisons, group the arithmetic on each side, as in `(2+1)<(3+1)`. In compound conditions, group each comparison and use `not (2<3)` to negate a whole comparison. `and` and `or` evaluate both operands; they do not skip the right operand when the left Boolean already determines the result (not verified on an installed 2021 build). They also do not check that an operand is a truth value. **Observed in CALYPSO:** `5 or 3` stored `7`, and `true and 5` stored `5`, both without a dialog (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17). Keep their operands Boolean.

Use `==` for equality in formulas and conditions; `=` marks assignment. The manual’s “Logical operators” examples (p. 1-63) sometimes show `=` inside a comparison, but the comparison table (p. 1-61) specifies `==`. The editor routes **Compute** selections containing `=` (including `==`) through script execution, so a bare equality test is not suitable for the expression-display check above (not verified on an installed 2021 build).

**Observed in CALYPSO:** assignments read back with `text()` showed how comparisons treat kinds and case (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17). Text does not equal a number with the same digits: `"5" == 5` stored `false`, with no dialog. Ordering two texts ignores case: `"a" < "B"` stored `true`. That an exact `case` value matches through the same equality, so a text test never matches a number written as a case value, is unverified (not verified on an installed 2021 build).

## Calling a function

**Documented:** Put parentheses after the function name and separate arguments with commas: `mod(17,5)`. Some commands take no arguments; keep the empty parentheses `()`. Use each function’s documented spelling and signature. For example, `sin` takes an angle in degrees; `sinRad` takes radians. See the CALYPSO 2021 PCM manual, “PCM syntax” (p. 1-60), “Trigonometric Functions” (p. 1-62), and “Other functions” (pp. 1-63–1-64).

Arguments are expressions. PCM evaluates them from left to right before looking up and calling the function. A comma inside a nested call belongs to that call. For example, in `mod(mod(17,5)+1,2*2)`, the two outer arguments evaluate to `3` and `4`, so the outer `mod` returns `3` (not verified on an installed 2021 build).

Function names are matched by exact case. `sin(0)` resolves and returns zero; `SIN(0)` fails name lookup. A recognized name can still fail if its arguments are missing or of the wrong type. Supply the documented arguments even if an extra one appears to work: `sin(0,90)` evaluates both arguments and uses only the first, so it also returns zero. That it evaluates the second argument is unverified (not verified on an installed 2021 build).

**Observed in CALYPSO:** `sin(0)` and `sin (0)` returned `0`, and `SIN(0)` warned `Function: SIN not defined` and left its target undefined. Some surplus and missing arguments go unreported: `sin(0,90)` and `mod(7)` returned `0` and `sign(2,3)` returned `2`, all without a dialog. For an unknown name, the arguments ran before the lookup: `nosuch(addToFile(...))` wrote its line and then warned `Function: nosuch not defined` (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17).

### Call and expression mistakes

These outcomes apply to single expressions selected with PCM editor **Compute** in an idle scratch measurement plan. Every outcome in the table is unverified (not verified on an installed 2021 build), and the diagnostic wording is likewise unconfirmed.

| Input | What happens | Diagnostic | Displayed result |
| --- | --- | --- | --- |
| `SIN(0)` | The function name is not found. | Undefined-function warning. | `nil` (no value). |
| `sin()` | `sin` is found, but the required angle is missing. | Internal evaluation error. | `9999` (error fallback). |
| `sin("zero")` | `sin` is found, but the argument is text rather than a number. | Internal evaluation error. | `9999` (error fallback). |
| `sin(0` | The closing parenthesis is missing, so the call is not evaluated. | Missing-closing-parenthesis warning. | `nil` (no value). |

**Observed in CALYPSO:** a run assigned failing calls to names and read the names back (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17). A caught error replaces the value of the whole expression, not only the failing call: `1+sin()` gave `9999`, not `10000`, after an internal-error dialog. A call to an unknown name, `nosuch(1)`, left its target undefined, so the later read warned that the parameter is not defined and returned `9999`; it never held empty text. The table's selections themselves were not tested.

## Rounding, truncation, and remainders

**Documented:** `round(value[,figures])` returns the value rounded to the given number of places — zero places when the second argument is omitted — `int(value)` returns the integral proportion of the value, and `mod(value1,value2)` returns `value1` modulo `value2`. The manual’s examples include `mod(22,8) = 6`, `int(34.5674) = 34`, and `round(35.335,2) = 35.34`. See the CALYPSO 2021 PCM manual, “Other functions” (pp. 1-63–1-64).

The manual states no sign convention for ties, for negative values, or for a negative divisor. **Observed in CALYPSO:** `round` ties away from zero — `round(2.5)` returned `3` and `round(-2.5)` returned `-3` — and `round(35.335,2)` returned `35.34`, matching the manual’s example. `int` truncates toward zero — `int(34.5674)` returned `34` and `int(-2.7)` returned `-2`. `mod` takes the divisor’s sign — `mod(22,8)` returned `6`, `mod(-7,3)` returned `2`, and `mod(7,-3)` returned `-2` (all checked on CALYPSO 2021 with **Compute** on an idle scratch plan, 2026-12-08).

**Documented:** `arctan2(value1,value2)` returns the arc tangent of the quotient `value1/value2` in degrees. See the CALYPSO 2021 PCM manual, “Trigonometric Functions” (p. 1-62).

**Observed in CALYPSO:** the quotient decides the result and no quadrant fix follows: `arctan2(1,1)` returned `45`, and `arctan2(1,-1)` returned `-45`, not `135` (checked on CALYPSO 2021 with **Compute** on an idle scratch plan, 2026-12-08). Do not assume the two-argument arc tangent convention of a standard math library here. A one-argument call is an error, not a shortcut: `arctan2(1)` raised an internal error and returned the fallback `9999` (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17).

## String functions: `inStr`, `val`, and `qm`

**Documented:** the manual’s string-function table gives `inStr([startIndex,] character string1, character string2)` — the position of the first occurrence of `string2` within `string1` after the `startIndex`-th character, or from the first character when no start index is given. The printed examples are `inStr(3,"Position","o") = 7` and `inStr("Position","o") = 2`. See the CALYPSO 2021 PCM manual, “Character string functions in PCM” (pp. 1-65–1-66).

**Observed in CALYPSO:** the start index comes first, as the manual’s table shows: `inStr(4,"abcabc","bc")` returned `5`, and the same search written with the start index last — `inStr("abcabc","bc",4)` — returned the error fallback `9999` instead of searching. Two-argument `inStr("abcdef","cd")` returned `3`, and a search that finds no occurrence returned `0` — not the error fallback (all checked on CALYPSO 2021 with **Compute** on an idle scratch plan, 2026-12-08). An earlier prediction, derived from CALYPSO’s internal function signatures, had put the start index last; the observed run refuted it, and the manual’s order is the observed order. If a three-argument `inStr` returns `9999`, check that the start index is the first argument.

**Documented:** `val(CharacterString)` returns the number represented by the character string; the manual’s example is `val("3278,45") = 3278,45`. See the CALYPSO 2021 PCM manual, “Character string functions in PCM” (p. 1-66).

**Observed in CALYPSO:** `val("3,75")` produced the number `3.75` — the comma-separated decimal input yielded a decimal number — and `val(7)` passed the number through unchanged (both checked on CALYPSO 2021 with **Compute** on an idle scratch plan, 2026-12-08). The display showed `3.75d`; see [How computed values display](#how-computed-values-display).

**Documented:** `qm()` represents double quotes as a character string; the manual’s example builds a quoted path as `qm()+"..."+qm()`. See the CALYPSO 2021 PCM manual, “Character string functions in PCM” (p. 1-66).

**Observed in CALYPSO:** `qm()` produced one double-quote character, and the comparison `qm()==chr(34)` evaluated true (both checked on CALYPSO 2021 with **Compute** on an idle scratch plan, 2026-12-08). Core syntax documents the doubled-quote literal form as an alternative way to embed quotes in a string.

## Defining a function in a script

**Documented:** a script can define its own function between `defineFunctionStart(FunctionName)` and `defineFunctionEnd(ReturnValue)` and call it with `executeFunctionNamed(function name)`. The manual’s example defines `SUM` with the body `C=A+B` and the end value `C`, then reads `ERG=executeFunctionNamed("SUM")` as `18`. See the CALYPSO 2021 PCM manual, “PCM functions: Measurement-specific and measurement plan-specific functions” (`defineFunctionStart` and `defineFunctionEnd`, pp. 1-85–1-87; `executeFunctionNamed`, pp. 1-86–1-87).

**Observed in CALYPSO:** the call returned the end-value parameter’s value: with the body `FN_TMP=21*2` and the end value `FN_TMP`, `executeFunctionNamed("FN_A")` returned `42`. The namespace is shared in both directions: after the call, reading `FN_TMP` in the caller returned `42` with no undefined warning, and with `PRESET=5` assigned before the call, a body `FN_OUT=PRESET+PRESET` returned `10`. A later definition replaced the earlier one: after redefining `FN_A` with the body `FN_TMP=100` and computing again, the call returned `100` (all checked on CALYPSO 2021 with **Compute** on an idle scratch plan, 2026-12-08).

## How computed values display

The manual’s quick reference documents no display rules for how computed values appear. These observations record only what the PCM editor displayed; they make no claim about how CALYPSO stores or computes the values.

**Observed in CALYPSO** (all checked on CALYPSO 2021 with **Compute** on an idle scratch plan, 2026-12-08):

- Several non-integer results displayed with a trailing `d`: `val("12.5")` displayed `12.5d` and `round(35.335,2)` displayed `35.34d`.
- Whole-number results of some calls displayed with a decimal point and the trailing `d`: `4.0d`, `0.0d`, `15.0d`, `180.0d`, and `-45.0d`.
- Other whole-number results stayed bare: `format(42)` displayed `42`, and integer results such as `mod(22,8)` displayed `6`.
- One exact fraction displayed as a ratio: `angle(1,30,0)` displayed `(3 / 2)` rather than a decimal.
- A long decimal displayed thirteen decimal places: `rad(180)` displayed `3.1415926535898d`.

**Observed in CALYPSO:** a division of two whole numbers displayed as a decimal, not a ratio: `7/2` selected alone displayed `3.500000` (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17). The ratio is exact inside an expression: `7/2*2` stored `7`.
