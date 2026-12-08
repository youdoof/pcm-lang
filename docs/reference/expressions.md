# Expressions and function calls

An expression produces a value. For example, `2+3*4` produces a number and `2<3` produces a Boolean. Use an expression on the right side of an assignment, as a function argument, or as a measurement-plan formula.

To try the examples on this page in ZEISS CALYPSO 2021, select **one expression at a time** in the PCM editor of an idle scratch measurement plan and choose **Compute**. These examples need no parameters, features, or prior measurements. See the CALYPSO 2021 PCM manual, “Testing a PCM expression” (p. 1-25). Unless a statement is marked **Documented**, the results below are unverified (not verified on an installed 2021 build).

## Operator precedence and parentheses

**Documented:** PCM multiplies and divides before adding and subtracting. `**` means power. See the CALYPSO 2021 PCM manual, “PCM syntax” (p. 1-60) and “Arithmetic and comparative operators in PCM” (p. 1-61). “Logical operators” (pp. 1-62–1-63) shows `and`, `or`, and `not` with parenthesized expressions.

Parentheses make a group evaluate as one operand. The model below applies `not` to the following operand, then reduces the binary operators in this order:

1. Powers (`**`).
2. Multiplication and division (`*`, `/`).
3. Addition, subtraction, comparisons, and `and` and `or` (`+`, `-`, `<`, `>`, `<>`, `==`, `>=`, `<=`, `and`, `or`).

Within each group of operators above, the model works from left to right, including chains of powers and mixtures of `and` and `or`. That tiering, and the left-to-right rule, are unverified (not verified on an installed 2021 build); the multiplication-before-addition rule is the documented part above.

The values in the table below follow that model and are unverified (not verified on an installed 2021 build).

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

Write a negative exponent in parentheses, as in `2**(-3)`. When mixing arithmetic and comparisons, group the arithmetic on each side, as in `(2+1)<(3+1)`. In compound conditions, group each comparison and use `not (2<3)` to negate a whole comparison. `and` and `or` evaluate both operands; they do not skip the right operand when the left Boolean already determines the result (not verified on an installed 2021 build).

Use `==` for equality in formulas and conditions; `=` marks assignment. The manual’s “Logical operators” examples (p. 1-63) sometimes show `=` inside a comparison, but the comparison table (p. 1-61) specifies `==`. The editor routes **Compute** selections containing `=` (including `==`) through script execution, so a bare equality test is not suitable for the expression-display check above.

## Calling a function

**Documented:** Put parentheses after the function name and separate arguments with commas: `mod(17,5)`. Some commands take no arguments; keep the empty parentheses `()`. Use each function’s documented spelling and signature. For example, `sin` takes an angle in degrees; `sinRad` takes radians. See the CALYPSO 2021 PCM manual, “PCM syntax” (p. 1-60), “Trigonometric Functions” (p. 1-62), and “Other functions” (pp. 1-63–1-64).

Arguments are expressions. PCM evaluates them from left to right before looking up and calling the function. A comma inside a nested call belongs to that call. For example, in `mod(mod(17,5)+1,2*2)`, the two outer arguments evaluate to `3` and `4`, so the outer `mod` returns `3` (not verified on an installed 2021 build).

Function names are matched by exact case. `sin(0)` resolves and returns zero; `SIN(0)` fails name lookup. A recognized name can still fail if its arguments are missing or of the wrong type. Supply the documented arguments even if an extra one appears to work: `sin(0,90)` evaluates both arguments and uses only the first, so it also returns zero (not verified on an installed 2021 build).

### Call and expression mistakes

These outcomes apply to single expressions selected with PCM editor **Compute** in an idle scratch measurement plan. Every outcome in the table is unverified (not verified on an installed 2021 build), and the diagnostic wording is likewise unconfirmed.

| Input | What happens | Diagnostic | Displayed result |
| --- | --- | --- | --- |
| `SIN(0)` | The function name is not found. | Undefined-function warning. | `nil` (no value). |
| `sin()` | `sin` is found, but the required angle is missing. | Internal evaluation error. | `9999` (error fallback). |
| `sin("zero")` | `sin` is found, but the argument is text rather than a number. | Internal evaluation error. | `9999` (error fallback). |
| `sin(0` | The closing parenthesis is missing, so the call is not evaluated. | Missing-closing-parenthesis warning. | `nil` (no value). |
