# Parameters and indexed access

## Looking up a parameter

Use a bare name such as `offset` to read a parameter in an expression. The value must be available when the expression runs. **Documented:** CALYPSO 2021 warns when a measurement-plan run accesses an undefined variable. See the 2021 PCM manual, “What are variables and parameters in PCM?” (pp. 1-10–1-11).

For ordinary measurement-plan parameters, lookup uses the first value available under the exact spelling: a value local to the expression's context, then a temporary parameter visible from that context, then a stored plan parameter. Scripts and formulas use the same matching rule, but the names available to them can differ.

If ordinary parameter lookup misses, PCM recognizes `true`, `false`, and `pi` regardless of case. If those exact names are unused, `TrUe` gives Boolean true, `FaLsE` gives Boolean false, and `PI` gives the number π. An ordinary parameter named `PI` takes precedence for `PI`; `pi` still gives the built-in value if there is no ordinary parameter spelled `pi`.

## Assigning a value

**Documented:** In a script, write `name = value`. The first assignment defines the parameter without a separate declaration. See the 2021 PCM manual, “What are variables and parameters in PCM?” (pp. 1-10–1-11) and “PCM syntax” and “Variables in PCM” (p. 1-60).

PCM evaluates the right-hand expression before storing the assignment. For example, after `offset = 8`, `offset = offset + 2` reads the current value and updates it to `10` in the same script. A script assignment in the plan's PCM editor sets a temporary value; for the same spelling it can take precedence over a stored plan parameter without changing that stored definition.

To see how the spelling affects lookup, use **Compute** on these two lines together as a script in the PCM editor for an idle scratch plan:

```text
caseProbe = 1
caseprobe = 2
```

Then select only the expression `caseProbe+10*caseprobe` and use **Compute** again in the same context. The script selection sets the two parameters and displays no numeric result. The expression selection should display `21`: the two names have the same letters but differ in case, so the second assignment leaves `caseProbe` unchanged. A numeric formula gives the same expression value where both names are visible. These outcomes have not been checked on an installed 2021 build.

## Reading and writing indexed parameters

**Documented:** Use `name[index]` on the left of `=` to set one element and in an expression to read that element. Use an integer literal or a parameter with an integer value for the index. See the 2021 PCM manual, “Variables in PCM” (pp. 1-60–1-61).

For example, select the following assignments together and use **Compute** in the same idle scratch-plan PCM editor:

```text
offsets[1] = 8
slot = 4
offsets[slot] = 12
offsets[slot] = offsets[slot] + 2
```

The assignments leave `offsets[1]` at `8` and update `offsets[4]` to `14`. Select `offsets[slot]` by itself and use **Compute** to see the expected result `14`. Each index identifies a separately defined parameter: writing `[4]` leaves `[2]` undefined in this example and does not define the bare name `offsets`. The bracket form therefore works differently from storing a single list value with `list(...)`. The same indexed read works in a formula where `slot` and `offsets[4]` are visible.

Use whole-number indices as the manual shows. A fractional numeric index is rounded down to the next lower integer before a read or write. For example, `offsets[4.9]` refers to `offsets[4]`. This behavior has not been checked on an installed 2021 build.

## Common mistakes

The 2021 PCM manual, “Testing a PCM expression” (p. 1-25), documents messages for errors and undefined parameters. The outcomes below apply to **Compute** in the same idle scratch-plan PCM editor after the assignments above, with no other definitions of these names. Exact diagnostic wording has not been confirmed on an installed 2021 build.

| Selection | Diagnostic | Result or effect |
| --- | --- | --- |
| `CaseProbe` | Warns that the parameter is undefined. | Displays the fallback value `9999`. Use `caseProbe` for the value `1`. |
| `offsets[2]` | Warns that the indexed parameter is undefined. | Displays `9999`. Assign this entry before reading it. |
| `offsets["4"]` | Reports an internal evaluation error. | Displays `9999`. Use the number `4` without quotes. |
| `probe offset = 8` | Warns that the parameter name is invalid. | Does not assign a value. Use a name without spaces, such as `probeOffset`. |

These warnings can depend on context. An undefined-parameter warning can be suppressed, for example when the same lookup fails again immediately. The `9999` shown by **Compute** for these missing names is a fallback from the failed lookup.
