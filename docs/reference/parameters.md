# Parameters and indexed access

## Looking up a parameter

Use a bare name such as `offset` to read a parameter in an expression. The value must be available when the expression runs. **Documented:** CALYPSO 2021 warns when a measurement-plan run accesses an undefined variable. See the 2021 PCM manual, “What are variables and parameters in PCM?” (pp. 1-10–1-11).

For ordinary measurement-plan parameters, lookup uses the first value available under the exact spelling: a value local to the expression's context, then a temporary parameter visible from that context, then a stored plan parameter. Scripts and formulas use the same matching rule, but the names available to them can differ (not verified on an installed 2021 build).

If ordinary parameter lookup misses, PCM recognizes `true`, `false`, and `pi` regardless of case. If those exact names are unused, `TrUe` gives Boolean true, `FaLsE` gives Boolean false, and `PI` gives the number π. An ordinary parameter named `PI` takes precedence for `PI`; `pi` still gives the built-in value if there is no ordinary parameter spelled `pi`. **Observed in CALYPSO:** after `PI = 4`, a read of `PI` gave `4`, `pi` gave π, and `TRUE` gave Boolean true (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17).

## Assigning a value

**Documented:** In a script, write `name = value`. The first assignment defines the parameter without a separate declaration (2021 PCM manual, “What are variables and parameters in PCM?” pp. 1-10–1-11, and “PCM syntax” and “Variables in PCM,” p. 1-60). Two further claims are unverified: the right-hand expression is evaluated before the store — so after `offset = 8`, `offset = offset + 2` reads the current value and updates it to `10` in the same script — and a script assignment in the plan's PCM editor sets a temporary value which can take precedence over a stored plan parameter without changing that stored definition (not verified on an installed 2021 build).

To see how the spelling affects lookup, use **Compute** on these two lines together as a script in the PCM editor for an idle scratch plan:

<!-- docscheck-expect: 1: warning [keyword-prefix-name] -->
<!-- docscheck-expect: 2: warning [case-twin-name] -->
<!-- docscheck-expect: 2: warning [keyword-prefix-name] -->

```text
caseProbe = 1
caseprobe = 2
```

Then select only the expression `caseProbe+10*caseprobe` and use **Compute** again in the same context. The script selection sets the two parameters and displays no numeric result. The expression selection should display `21`: the two names have the same letters but differ in case, so the second assignment leaves `caseProbe` unchanged. A numeric formula gives the same expression value where both names are visible. These outcomes are unverified (not verified on an installed 2021 build).

## Reading and writing indexed parameters

**Documented:** Use `name[index]` on the left of `=` to set one element and in an expression to read that element. Use an integer literal or a parameter with an integer value for the index. See the 2021 PCM manual, “Variables in PCM” (pp. 1-60–1-61).

For example, select the following assignments together and use **Compute** in the same idle scratch-plan PCM editor:

```text
offsets[1] = 8
slot = 4
offsets[slot] = 12
offsets[slot] = offsets[slot] + 2
```

The assignments leave `offsets[1]` at `8` and update `offsets[4]` to `14` (derived from the documented rule). **Observed in CALYPSO:** selecting `offsets[slot]` by itself and using **Compute** shows the written value — a read through a variable index returns the value written under that element's literal index. Each index also identifies a separately defined parameter: with only one element of a base written, a read of another element warned that the indexed parameter was undefined and returned the fallback value `9999` (checked on CALYPSO 2021 with **Compute** on an idle scratch plan, 2026-12-08). That writing an element does not define the bare name `offsets`, so the bracket form works differently from storing a single list value with `list(...)`, remains unverified (not verified on an installed 2021 build), as does the same indexed read in a formula where `slot` and `offsets[4]` are visible (not verified on an installed 2021 build).

Use whole-number indices as the manual shows. A fractional numeric index is rounded down to the next lower integer before a read or write — for example, `offsets[4.9]` refers to `offsets[4]`. **Observed in CALYPSO:** with `px[2]` set to `7` and `px[-1]` set to `4`, reads of `px[2.9]` and `px[02]` returned `7`, and a read of `px[-0.5]` returned `4`, with no dialog (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17). That a write rounds its index the same way is unverified (not verified on an installed 2021 build).

## Common mistakes

The 2021 PCM manual, “Testing a PCM expression” (p. 1-25), says that messages are issued when an error is encountered or a parameter has not been defined. It does not give the per-case diagnostics or fallback values below. The outcomes in the table apply to **Compute** in the same idle scratch-plan PCM editor after the assignments above, with no other definitions of these names; exact diagnostic wording is likewise unconfirmed.

**Observed in CALYPSO:** reading an undefined name — a bare name or one element of an indexed base — warned in a dialog naming the parameter as written, the indexed dialog naming the full indexed form with base and index together, and the read returned the fallback value `9999`. An assignment to an invalid parameter name warned on every execution of the statement, showed the evaluated right-hand value beside the rejected name, and assigned nothing, so a later read of that target hit the same undefined-name warning and `9999` fallback (checked on CALYPSO 2021 with **Compute** on an idle scratch plan, 2026-12-08; the observations used equivalent undefined and invalid names in script statements, not the table's selections). The quoted-string-index row stays unverified (not verified on an installed 2021 build).

| Selection | Diagnostic | Result or effect |
| --- | --- | --- |
| `CaseProbe` | Warns that the parameter is undefined. | Displays the fallback value `9999`. Use `caseProbe` for the value `1`. |
| `offsets[2]` | Warns that the indexed parameter is undefined. | Displays `9999`. Assign this entry before reading it. |
| `offsets["4"]` | Reports an internal evaluation error. | Displays `9999`. Use the number `4` without quotes. |
| `probe offset = 8` | Warns that the parameter name is invalid. | Does not assign a value. Use a name without spaces, such as `probeOffset`. |

These warnings can depend on context: an undefined-parameter warning can be suppressed when the same lookup fails again immediately (not verified on an installed 2021 build). The observed runs show the warning dialog first and the `9999` value after it; interpreting the `9999` as the failed lookup's own fallback remains unverified (not verified on an installed 2021 build).
