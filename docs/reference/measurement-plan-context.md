# Scripts, formulas, and measurement-plan context

## Scripts, formulas, and Compute

**Documented:** In ZEISS CALYPSO 2021, use a **formula** when a plan field needs a value, such as `nominal_width+2` in a feature dimension field. CALYPSO evaluates the expression when it calculates that field. Use a **script** when you want to run statements: assign a parameter (`nominal_width = 10`), call a command, or run a control-flow block. Input and output parameters in the Settings (Parameter) window are places to attach scripts to a plan or an element. See the CALYPSO 2021 PCM manual, “What is PCM?” (p. 1-2), “Run control via parameters” (p. 1-18), and “Input and output parameters in PCM” (pp. 1-20–1-22).

**Documented:** PCM editor **Compute** works on the selected text and uses the currently available parameter values. See “Testing a PCM expression” (p. 1-25).

**Compute** ignores a trailing line break if it is the only one. It then treats a selection containing `=` or a line break as a script. A script selection runs statements and displays no separate expression result. Otherwise **Compute** evaluates the selection as an expression and displays its value. The selection check is textual: even `==` in a one-line selection takes the script path. A stored formula evaluates an expression without that editor selection rule (not verified on an installed 2021 build).

The [core syntax example](../../examples/core-syntax.md) uses **Compute** with a script selection. In the same setup, highlighting only `7 + 2` in that snippet uses the expression path. It displays `9` without assigning `sample_count`, with no warning expected (not verified on an installed 2021 build).

## When scripts run

Plans can use different behavior settings. The exact hook order and which hooks run for a particular installed 2021 plan are unverified (not verified on an installed 2021 build).

**Documented:** Input parameters (pre-execution hooks) and output parameters (post-execution hooks) bracket the work of the plan, feature, characteristic, condition, or loop they belong to. In the characteristic-driven sequence described by the CALYPSO 2021 PCM manual:

1. The plan input hook runs before the plan's characteristic work. You can also set or load start parameters before the run.
2. CALYPSO visits characteristics in list order. The manual puts the characteristic's condition and loop processing before its input hook. The characteristic's output hook follows its determination.
3. When a characteristic needs a feature measured, the feature input hook precedes measurement and the feature output hook follows it.
4. A condition's input hook runs before the check; a loop's input hook runs before the loop. The manual places their output hooks after the work they enclose and says condition output is skipped if the condition omits the characteristic or stops the run. The plan output hook runs after the plan's characteristic work.

See “Conditions and parameters for the CNC run with CALYPSO” (p. 1-8), “Sequence of PCM parameter processing” (pp. 1-8–1-9), and “Evaluation of input and output parameters” (p. 1-22).

If a condition needs a value, initialize it in the plan input hook or the condition's own input hook. Put work that needs the characteristic's result in the characteristic output hook.

Feature hooks belong to feature execution. A characteristic can reuse an available feature result without running that feature's hooks again.

## Which parameters a script or formula can see

**Documented:** A formula belongs to the element or field where it is defined. Parameters entered for the whole measurement plan are available in that plan. Hooks can set temporary parameters; their assignments take effect when the hook runs. If a run reads an undefined parameter, the manual describes a warning. See “What are variables and parameters in PCM?” and “Value assignments and variable definitions” (pp. 1-10–1-11), “Entering parameters for measurement plans” (pp. 1-18–1-20), and “Input and output parameters in PCM” (p. 1-20).

In an ordinary plan outside a macro, an assignment in a hook updates a temporary parameter for that plan. A later hook or formula in the same plan can read it, even on another element. Lookup checks definitions in the current context first. If lookup reaches the plan, a temporary value takes precedence over a stored plan definition with the same name. A hook that has not run, or was skipped, has not supplied a new value: a reader might find a stored definition, a retained value, or no value (not verified on an installed 2021 build).

The manual says the next CNC run uses the plan's original start settings (“PCM functions: File commands,” `readPCMFile`, p. 1-74). Whether temporary values outlast the hook and carry over to the next run of the same loaded plan when **Clear existing results** is off is unverified (not verified on an installed 2021 build); a normal CNC start with **Clear existing results** selected can clear them without removing the stored plan definitions. For a value required on every run, store a plan parameter or initialize it in a hook that runs before its first use on every relevant run.

`clearParameter()` clears temporary values and normally keeps stored plan definitions. A plan configured to use older behavior can lose its stored plan definitions as well; that compatibility case is unverified (not verified on an installed 2021 build). The CALYPSO 2021 PCM manual says the no-argument call keeps parameters entered directly in the plan; see “PCM functions: Measurement-specific and measurement plan-specific functions” (`clearParameter`, p. 1-84).

## Nominal and actual values

**Documented:** `getNominal` reads a named feature's nominal geometry; `getActual` with a name reads actual data for a feature, alignment, or bore pattern. Quote the name as it appears in the plan and select an [attribute](attributes.md) supported by that object. See the CALYPSO 2021 PCM manual, “PCM functions: Measurement-specific and measurement plan-specific functions” (`getActual`, pp. 1-87–1-91; `getNominal`, p. 1-95).

For example, suppose the active plan contains a circle feature named `CheckBore` configured for measurement, with a defined nominal diameter and no pattern or loop. The following are expressions; in a script, use them on the right-hand side of an assignment. The timing and failure behavior below applies to ordinary plan-level PCM outside a nominal-only evaluation and is unverified (not verified on an installed 2021 build).

| Expression | What the plan needs and when to use it |
| --- | --- |
| `getNominal("CheckBore").diameter` | Returns the diameter of the defined circle geometry. No prior measurement of this circle is needed. |
| `getActual("CheckBore").diameter` | Uses the available actual result for the circle. To consume the current run's measured diameter, use it in the plan output hook after the run has successfully measured `CheckBore`. An available result may be from a previous run if it was retained. |

Reading an actual value early can change when the feature runs. During CNC execution, if no result is available for the named feature, `getActual` can cause CALYPSO to measure it on demand. If that lookup still finds no actual result and falls back to the feature geometry, the call discards the fallback during CNC execution. In an idle plan-level **Compute** expression, the same fallback can return the defined diameter. A displayed diameter alone does not establish that the feature has been measured (not verified on an installed 2021 build).

If the name resolves to neither a plan element nor a result, the two expressions above can yield the fallback `9999`. That value is not a diameter for the missing object. A missing name can also produce a warning and, during a run, request a stop; the exact warning text and run outcome are unverified (not verified on an installed 2021 build). **Observed in CALYPSO:** in an idle scratch plan, `getActual("no_such_feature")`, with no attribute, returned `9999` without a dialog (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17). The attribute forms were not part of that run.
