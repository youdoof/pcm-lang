# PCM files in a measurement plan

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
