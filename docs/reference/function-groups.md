# Function groups

The groups of the built-in functions, and what is known about each. A [function file](functions/) names its group, and so does a row of the [names without a page](other-names.md).

<!-- The docs site shows the text from here to the first group. -->

The groups have the names and the order of the PCM editor’s own function window, **Edit > Function**. The maintainer confirmed both on CALYPSO 2021 on 2026-12-28. The names for which the window has no group are under [Not in the Editor’s List](#not-in-the-editors-list). The smaller text under a heading gives the manual’s section names.

Which group a name is in follows the build’s function tables, with these exceptions:

- `and`, `or`, and `not` stand together under Operators. The build has `not` in its math table and has no function-table row for the other two.
- `getActualCurvePoint` and `defineCFAttribute` are under Measurement Functions, although neither is in those tables. Their notes say more.

The window was not compared name by name, so it may list a name in another group.

## Operators

<sub>In the manual: “Logical operators”</sub>

The [keywords page](keywords.md#operators) describes these three and the operators written as symbols.

## Mathematical Functions

<sub>In the manual: “Mathematical functions in PCM”, “Trigonometric Functions”, “Other functions”, “Generating functions”</sub>

## String Handling

<sub>In the manual: “Character string functions in PCM”</sub>

## Input / Output

<sub>In the manual: “PCM functions: Input and output”</sub>

## File Handling

<sub>In the manual: “PCM functions: File commands”</sub>

## Measurement Functions

<sub>In the manual: “PCM functions: Measurement-specific and measurement plan-specific functions”</sub>

## CMM Access

<sub>In the manual: “PCM functions: CMM-specific functions and travel commands”</sub>

## System Access

<sub>In the manual: “PCM functions: System Commands”</sub>

## Protocol Access

<sub>In the manual: “PCM functions: Output in printout”, “PCM functions: Custom printout”</sub>

## Conditions / Loops

<sub>In the manual: “PCM functions: Conditions/Loops”</sub>

## CAD

<sub>In the manual, for four of the names: “PCM functions: Measurement-specific and measurement plan-specific functions”</sub>

The manual documents four of these names, `clearCAD`, `loadCADFile`, `setShaded`, and `setWireframe`, among its measurement-specific functions; the remaining names are build-table presence only.

## Edit

None of these names is documented in the manual.

## Service

None of these names is documented in the manual.

## Not in the Editor’s List

The editor’s function window has no group for the names below.

### DMIS

None of these names is documented anywhere in the manual.

### DMIS Preprocessor

These four names appear only in the DMIS preprocessor’s own function tables, not in the main function tables. `sqared` is a misspelled duplicate of `squared`.

### Private

None of these names is documented in the manual.

### Internal

<sub>In the manual, for five of the names: “Bit operations”, “PCM functions: Input and output”, “PCM functions: CMM-specific functions and travel commands”</sub>

The build groups these names in an internal table. The manual documents five of them: `bitAnd`, `bitOr`, and `bitXor` under “Bit operations” (p. 1-63), `inquire` among the input and output functions (p. 1-67), and `rtPositionOffset` among the CMM-specific functions (p. 1-117). The rest are undocumented.
