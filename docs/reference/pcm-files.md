# PCM files in a measurement plan

In ZEISS CALYPSO 2021, choose the entry point by what you want the file to do:

| What you want | Entry point |
| --- | --- |
| Execute PCM statements at a point you choose | Call `runPCMFile("setup.txt")` from PCM. |
| Execute PCM statements automatically at a CALYPSO run event | Use the prescribed `*_pcm.txt` name and directory for that event. |
| Supply parameter values to the current measurement plan | Call `readPCMFile("workpiece.para")` from PCM, or open a `.para` file in the plan's Parameter Input dialog. |

The [reference examples](../../examples/README.md) use `.para` for their copyable snippets. Follow the entry point named in each example's companion. For example, if the companion says to use PCM editor **Compute**, paste and select the snippet there; the suffix does not make it a parameter import.

## Execute a script explicitly

**Documented:** `runPCMFile("setup.txt")` reads a text file containing normal PCM syntax and executes it where the call occurs. Use it for script actions such as running a conditional block or calling a function. The 2021 PCM manual describes the PCM Technology option as a prerequisite and says a bare filename refers to the current measurement plan directory. See `runPCMFile` (pp. 1-75–1-76).

With PCM functions available, an explicit call can execute a plain-text file if it contains a script; the manual's `runPCMFile` entry documents executing a text file (pp. 1-75–1-76). That the file can carry a `.para` suffix, that the call uses the calling context and needs no name reserved for automatic pickup, and that the numeric return is a call status separate from the statements' effects, are unverified (not verified on an installed 2021 build).

## Let CALYPSO pick up a script automatically

**Documented:** CALYPSO looks for specific names at specific run events. For example, it looks for `inspection_start_pcm.txt` at the beginning of a run. The `*_pcm.txt` pattern describes the naming convention; an arbitrary name such as `setup_pcm.txt` does not define a run event. No call needs to be stored in the measurement plan. See the CALYPSO 2021 PCM manual, “Run control with external PCM files” (p. 1-26) and “Reference: Names of external PCM files” (pp. 1-27–1-28).

For the run-start file, use the current measurement plan directory to affect that plan. The general measurement plans directory (`<user directory>\workarea\inspections` by default) can affect every plan. CALYPSO also checks separate actual-values locations when configured. More than one copy can run if the file is placed in more than one of these locations.

**Documented:** execution of the run-event file is conditional on its existence (p. 1-26). That an absent file is skipped, that automatic pickup gives PCM code no numeric return, and that any diagnostic from the script itself is separate from whether CALYPSO found the file, are unverified (not verified on an installed 2021 build).

## Load a parameter file

`readPCMFile("workpiece.para")` loads temporary parameter definitions from assignment lines such as `offset = 12`. In an ordinary measurement plan, a loaded definition takes precedence over a stored parameter of the same name. The loader reads assignments line by line. It skips standalone calls without an `=` and can load an assignment inside an `if` block even when the condition is false. Use `runPCMFile(...)` for statements that must execute in order (not verified on an installed 2021 build).

The loader stores the right-hand side as text and evaluates it when the parameter is read. It splits at `=` even inside quotes, so `label="A=B"` does not import intact. A script assignment can evaluate the entire quoted string on its right-hand side (not verified on an installed 2021 build).

The CALYPSO 2021 PCM manual discusses putting conditions and loops in “parameter files” (“Programming conditions and loops with PCM,” p. 1-13) without naming the entry point. Whether `readPCMFile(...)` ignores a condition and loads its enclosed assignment is unverified (not verified on an installed 2021 build).

The CALYPSO 2021 PCM manual says the next CNC run uses the original start settings (“PCM functions: File commands,” `readPCMFile`, p. 1-74). Whether an imported override carries over to the next CNC run of the same loaded plan when started through the ordinary dialog with **Clear existing results** off — so the plan input hook can still read the imported value — is unverified (not verified on an installed 2021 build). See also [which parameters a script or formula can see](measurement-plan-context.md#which-parameters-a-script-or-formula-can-see).

**Documented:** Use `.para` for parameter files. Opening one in the plan's Parameter Input dialog is another way to supply plan parameters. See “Parameter files for measurement plans” (pp. 1-6–1-7) and “How to load measurement plan parameters saved beforehand” (p. 1-20) in the CALYPSO 2021 PCM manual.

### Paths in explicit calls

**Documented:** the manual refers to the plan directory for bare names and also mentions the “current directory” when the drive is missing (`runPCMFile`, pp. 1-75–1-76; `readPCMFile`, p. 1-74), so bare names resolve against the current measurement plan directory. Ordinary relative subpaths resolving the same way are unverified (not verified on an installed 2021 build). Use a full path to identify a file outside the plan directory.

## Create, copy, and delete files from PCM

**Documented:** `addToFile(file name,value1,...)` adds a line to a file and creates the file first if it does not exist; `copyFile("file name1","file name2")` saves a copy under the second name, overwriting an existing target; `deleteFile(file name)` deletes the specified file. A bare file name accesses the current measurement plan directory. See the CALYPSO 2021 PCM manual, “PCM functions: File commands” (`addToFile`, `copyFile`, `deleteFile`, p. 1-71).

**Observed in CALYPSO:** `addToFile` created a fresh output file in the results directory and appended lines to it, and `copyFile` copied that file; both calls returned without a dialog. `deleteFile` on a file that had never been created drew no warning and the run continued, and the closing `deleteFile` calls on both files returned normally too (all checked on CALYPSO 2021 with **Compute** on an idle scratch plan, 2026-12-08).

### Directories

**Documented:** `getWD()` returns the current directory, and `getRESULTS()` returns the directory in which the results of the measurement plan are stored. See the CALYPSO 2021 PCM manual, “PCM functions: File commands” (`getWD`, p. 1-73) and “PCM functions: Measurement-specific and measurement plan-specific functions” (`getRESULTS`, p. 1-96).

**Observed in CALYPSO:** `getWD()` returned the install’s working directory as a full path, and the expression `getRESULTS()+"\coupon-out.txt"` supplied a path that `addToFile` used to create an output file (checked on CALYPSO 2021 with **Compute** on an idle scratch plan, 2026-12-08). The working-directory path recorded by these runs is the build-attribution fact noted once with the [evidence-label definition](README.md).

## Diagnostics and return values

The following outcomes apply to explicit calls on ordinary plain-text files, and every outcome in the table is unverified (not verified on an installed 2021 build):

| Situation | Diagnostic or effect | Return value if control returns to PCM |
| --- | --- | --- |
| `runPCMFile(...)` finishes processing the file | Statements can warn or be skipped. | `0` |
| `readPCMFile(...)` finishes loading the file | Parameter definitions are imported. | `0` |
| The call cannot find the file and cancels the operation | A missing-file warning can appear, depending on context. In CNC mode, cancellation requests a stop. | `9999` for either call |
| The call reaches the file function but PCM functions are unavailable | The function warns, skips the operation, and requests a stop in CNC mode. | `9999` for `runPCMFile(...)`; `0` for `readPCMFile(...)` |

**Documented:** the manual documents `0` as a successful `runPCMFile` return and `9999` as an error (pp. 1-75–1-76). In the [missing-`endif` example](../../examples/if-missing-endif.md), `runPCMFile(...)` on the readable plain-text file with PCM functions available is expected to return `0` on completion even though the block is skipped, and editor **Compute** on the whole script displays no numeric result (not verified on an installed 2021 build). The companion gives the diagnostics for each entry point.

The CALYPSO 2021 PCM manual's `runPCMFile` entry (pp. 1-75–1-76) describes `0` as success, `9999` as error, and a missing file as stopping the CNC run. The exact diagnostics and their presentation are unverified (not verified on an installed 2021 build).
