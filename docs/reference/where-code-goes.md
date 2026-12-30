# Where code goes and when it runs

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

## Nominal and actual values

**Documented:** `getNominal` reads a named feature's nominal geometry; `getActual` with a name reads actual data for a feature, alignment, or bore pattern. Quote the name as it appears in the plan and select an [attribute](attributes.md) supported by that object. See the CALYPSO 2021 PCM manual, “PCM functions: Measurement-specific and measurement plan-specific functions” (`getActual`, pp. 1-87–1-91; `getNominal`, p. 1-95).

For example, suppose the active plan contains a circle feature named `CheckBore` configured for measurement, with a defined nominal diameter and no pattern or loop. The following are expressions; in a script, use them on the right-hand side of an assignment. The timing and failure behavior below applies to ordinary plan-level PCM outside a nominal-only evaluation and is unverified (not verified on an installed 2021 build).

| Expression | What the plan needs and when to use it |
| --- | --- |
| `getNominal("CheckBore").diameter` | Returns the diameter of the defined circle geometry. No prior measurement of this circle is needed. |
| `getActual("CheckBore").diameter` | Uses the available actual result for the circle. To consume the current run's measured diameter, use it in the plan output hook after the run has successfully measured `CheckBore`. An available result may be from a previous run if it was retained. |

For what happens when an actual value is read early, see [`getActual`](functions/getActual.md).

If the name resolves to neither a plan element nor a result, the two expressions above can yield the fallback `9999`. That value is not a diameter for the missing object. A missing name can also produce a warning and, during a run, request a stop; the exact warning text and run outcome are unverified (not verified on an installed 2021 build). For a run with a missing name and no attribute, see [`getActual`](functions/getActual.md).

## PCM files in a measurement plan

In ZEISS CALYPSO 2021, choose the entry point by what you want the file to do:

| What you want | Entry point |
| --- | --- |
| Execute PCM statements at a point you choose | Call `runPCMFile("setup.txt")` from PCM. |
| Execute PCM statements automatically at a CALYPSO run event | Use the prescribed `*_pcm.txt` name and directory for that event. |
| Supply parameter values to the current measurement plan | Call `readPCMFile("workpiece.para")` from PCM, or open a `.para` file in the plan's Parameter Input dialog. |

The [reference examples](../../examples/README.md) use `.para` for their copyable snippets. Follow the entry point named in each example's companion. For example, if the companion says to use PCM editor **Compute**, paste and select the snippet there; the suffix does not make it a parameter import.

## Execute a script explicitly

Call [`runPCMFile`](functions/runPCMFile.md). Its page says what it reads, what it needs and what it returns. See also [Paths in explicit calls](#paths-in-explicit-calls) and [Diagnostics and return values](#diagnostics-and-return-values).

## Let CALYPSO pick up a script automatically

**Documented:** CALYPSO looks for specific names at specific run events. For example, it looks for `inspection_start_pcm.txt` at the beginning of a run. The `*_pcm.txt` pattern describes the naming convention; an arbitrary name such as `setup_pcm.txt` does not define a run event. No call needs to be stored in the measurement plan. See the CALYPSO 2021 PCM manual, “Run control with external PCM files” (p. 1-26) and “Reference: Names of external PCM files” (pp. 1-27–1-28).

For the run-start file, use the current measurement plan directory to affect that plan. The general measurement plans directory (`<user directory>\workarea\inspections` by default) can affect every plan. CALYPSO also checks separate actual-values locations when configured. More than one copy can run if the file is placed in more than one of these locations.

**Documented:** execution of the run-event file is conditional on its existence (p. 1-26). That an absent file is skipped, that automatic pickup gives PCM code no numeric return, and that any diagnostic from the script itself is separate from whether CALYPSO found the file, are unverified (not verified on an installed 2021 build).

## Load a parameter file

Call [`readPCMFile`](functions/readPCMFile.md). Its page says how it reads the lines of a file and how long the values last.

**Documented:** Use `.para` for parameter files. Opening one in the plan's Parameter Input dialog is another way to supply plan parameters. See “Parameter files for measurement plans” (pp. 1-6–1-7) and “How to load measurement plan parameters saved beforehand” (p. 1-20) in the CALYPSO 2021 PCM manual.

### Paths in explicit calls

**Documented:** the manual refers to the plan directory for bare names and also mentions the “current directory” when the drive is missing (`runPCMFile`, pp. 1-75–1-76; `readPCMFile`, p. 1-74), so bare names resolve against the current measurement plan directory. Ordinary relative subpaths resolving the same way are unverified (not verified on an installed 2021 build). Use a full path to identify a file outside the plan directory.

## Create, copy, and delete files from PCM

How each of these behaves stands on its own page: [`addToFile`](functions/addToFile.md), [`copyFile`](functions/copyFile.md) and [`deleteFile`](functions/deleteFile.md).

**Documented:** a bare file name accesses the current measurement plan directory. See the CALYPSO 2021 PCM manual, “PCM functions: File commands” (`addToFile`, `copyFile`, `deleteFile`, p. 1-71).

### Directories

[`getWD`](functions/getWD.md) gives the current directory, and [`getRESULTS`](functions/getRESULTS.md) the directory of the results.

## Diagnostics and return values

The following outcomes apply to explicit calls on ordinary plain-text files, and every outcome in the table is unverified (not verified on an installed 2021 build):

| Situation | Diagnostic or effect | Return value if control returns to PCM |
| --- | --- | --- |
| `runPCMFile(...)` finishes processing the file | Statements can warn or be skipped. | `0` |
| `readPCMFile(...)` finishes loading the file | Parameter definitions are imported. | `0` |
| The call cannot find the file and cancels the operation | A missing-file warning can appear, depending on context. In CNC mode, cancellation requests a stop. | `9999` for either call |
| The call reaches the file function but PCM functions are unavailable | The function warns, skips the operation, and requests a stop in CNC mode. | `9999` for `runPCMFile(...)`; `0` for `readPCMFile(...)` |

The manual's own account of the return values of `runPCMFile` stands on [its page](functions/runPCMFile.md).
