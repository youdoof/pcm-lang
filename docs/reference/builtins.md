# Built-in functions

This page catalogs every PCM name that ZEISS CALYPSO 2021 recognizes as a built-in function or control-flow keyword. The groups are described [below](#the-groups); the Category column carries the finer grouping the manual or the build uses within a group. Each row gives the name, how to call it, what it does in one line, its category, its manual citation, its [evidence status](#evidence-statuses), and discrepancy notes. **Call, Description, and Notes are Documented from the row’s citation unless the note says otherwise**; [the next section](#how-to-read-call-description-and-notes) says how a note marks an exception. The docs site shows a short form of the tables, with the name, the description and the evidence status. There, the rest of a row stands on the function’s own page; a name with neither evidence label has no page. A name that is a link leads to a page with an example or fuller behavior claims for that function. Behavior that several functions share is on the other reference pages. The statement words, operators, and built-in values have [their own page](keywords.md).

## How to read Call, Description, and Notes

- **A dash** means that nothing is recorded here. A name the manual does not document never gets a guessed call form. The [keywords page](keywords.md) describes `and`, `or`, `not`, and the words that the block names are made of.
- **Parameter names** describe the value to pass. They are this page’s own short names, not always the manual’s.
- **`[name]`** is an optional parameter. The commas stay outside the brackets; when you leave out a parameter, leave out its comma too, unless Notes says to keep the empty place. Optional parameters stand where the manual puts them, which is not always last.
- **`...`** repeats the parameter before it as often as needed.
- **`.attribute`** after the call stands for the attribute to read from the result.
- **Several call forms** stand on separate lines of the cell. Notes explains optional parameters that depend on each other.
- **Notes** carry no label of their own when they are Documented: the fact stands in the manual’s entry for the name, which starts on the cited page, or on another page the note gives. A row with no citation gives the page wherever its note quotes the manual. Three kinds of sentence are not Documented, and each says so:
  - “Exercised by coupon bundle …” and sentences marked **Observed in CALYPSO** record a run. “Exercised by” says only that the name ran. In a row that has it, **Documented** marks where the manual takes over.
  - “This page …” marks this page’s own reading where the manual is unclear, contradicts itself, or has a misprint. No run has checked it.
  - “The build …” states what the 2021 build’s function tables hold, and nothing about behavior.

## The groups

The groups have the names and the order of the PCM editor’s own function window, **Edit > Function**. The maintainer confirmed both on CALYPSO 2021 on 2026-12-28. The names for which the window has no group are under [Not in the Editor’s List](#not-in-the-editors-list). The smaller text under a heading gives the manual’s section names.

Which group a name is in follows the build’s function tables, with these exceptions:

- `and`, `or`, and `not` stand together under Operators. The build has `not` in its math table and has no function-table row for the other two.
- `getActualCurvePoint` and `defineCFAttribute` are under Measurement Functions, although neither is in those tables. Their notes say more.

The window was not compared name by name, so it may list a name in another group.

## Operators

<sub>In the manual: “Logical operators”</sub>

The [keywords page](keywords.md#operators) describes these three and the operators written as symbols.

| Name | Call | Description | Category | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- | --- | --- |
| `and` | — | — | Logical operator | “Logical operators” (pp. 1-62–1-63) | Observed in CALYPSO | The build has no function-table row for it. Exercised by coupon bundle 2 (build 7.2.20, 2026-12-17). **Observed in CALYPSO:** `true or false and false` stored `false`, and `true and 5` stored `5`; see [Operator precedence](expressions.md#operator-precedence-and-parentheses). |
| `not` | — | — | Logical operator | “Logical operators” (p. 1-63) | Observed in CALYPSO | The manual lists it as a logical operator (p. 1-63). The build’s math table lists it among its functions. |
| `or` | — | — | Logical operator | “Logical operators” (pp. 1-62–1-63) | Observed in CALYPSO | The build has no function-table row for it. Exercised by coupon bundle 2 (build 7.2.20, 2026-12-17). **Observed in CALYPSO:** `true or false and false` stored `false`, and `5 or 3` stored `7`; see [Operator precedence](expressions.md#operator-precedence-and-parentheses). |

## Mathematical Functions

<sub>In the manual: “Mathematical functions in PCM”, “Trigonometric Functions”, “Other functions”, “Generating functions”</sub>

| Name | Call | Description | Category | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- | --- | --- |
| `abs` | `abs(value)` | Absolute value of a number. | General math | “Other functions” (p. 1-64) | Observed in CALYPSO | — |
| `angle` | `angle(degrees, minutes, seconds)` | Angle in degrees, minutes, and seconds as decimal degrees. | Angle conversion | “Mathematical functions in PCM” (p. 1-62) | Observed in CALYPSO | The manual’s syntax line shows a single argument; the line below its table gives the three parts, separated by commas. **Observed in CALYPSO:** the call [`angle(1,30,0)`](expressions.md#how-computed-values-display) used that form. |
| `arccos` | `arccos(value)` | Arc cosine of a number, in degrees. | Trigonometric | “Trigonometric Functions” (p. 1-62) | Documented | — |
| `arcsin` | `arcsin(value)` | Arc sine of a number, in degrees. | Trigonometric | “Trigonometric Functions” (p. 1-62) | Observed in CALYPSO | — |
| `arctan` | `arctan(value)` | Arc tangent of a number, in degrees. | Trigonometric | “Trigonometric Functions” (p. 1-62) | Observed in CALYPSO | — |
| [`arctan2`](functions/arctan2.md) | `arctan2(dividend, divisor)` | Arc tangent of the quotient of two numbers, in degrees. | Trigonometric | “Trigonometric Functions” (p. 1-62) | Observed in CALYPSO | — |
| `calculatePointOnHelix` | `calculatePointOnHelix(radius, index, lead, trapezoidAngle, coneAngle)` | Point on a cylindrical or conical helix or a tapered thread. | Geometry generator | “Generating functions” (p. 1-65) | Documented | The manual spells it “calculatePointOnHelx” (p. 1-65). The build’s table spells it with “-li-”. The manual describes the result as “points”, does not say what `index` counts, and names no unit for the angles. |
| `convert` | — | — | General math | — | Neither label | — |
| `cos` | `cos(degrees)` | Cosine of an angle in degrees. | Trigonometric | “Trigonometric Functions” (p. 1-62) | Documented | — |
| `cosRad` | `cosRad(radians)` | Cosine of an angle in radians. | Radian trigonometric variant | “Trigonometric Functions” (p. 1-62) | Documented | — |
| `deg` | `deg(radians)` | Angle in radians as decimal degrees. | Angle conversion | “Mathematical functions in PCM” (p. 1-62) | Observed in CALYPSO | — |
| `exp` | `exp(value)` | The number e raised to a given power. | General math | “Other functions” (p. 1-63) | Observed in CALYPSO | — |
| [`int`](functions/int.md) | `int(value)` | Whole-number part of a number. | General math | “Other functions” (p. 1-64) | Observed in CALYPSO | — |
| `ln` | `ln(value)` | Natural logarithm of a number. | General math | “Other functions” (p. 1-64) | Observed in CALYPSO | — |
| `log` | `log(value)` | Base-10 logarithm of a number. | General math | “Other functions” (p. 1-64) | Observed in CALYPSO | — |
| `max` | `max(value, ...)` | Largest of the given values. | General math | “Other functions” (p. 1-64) | Observed in CALYPSO | — |
| `min` | `min(value, ...)` | Smallest of the given values. | General math | “Other functions” (p. 1-64) | Observed in CALYPSO | — |
| [`mod`](functions/mod.md) | `mod(dividend, divisor)` | Remainder after dividing one number by another. | General math | “Other functions” (p. 1-64) | Observed in CALYPSO | — |
| `ord` | `ord(boolean)` | Boolean value as a number: 1 for true, 0 for false. | Boolean conversion | “Other functions” (p. 1-64) | Observed in CALYPSO | — |
| `point` | `point(x, y, z, [normalX], [normalY], [normalZ])` | Point at given coordinates, with an optional normal vector. | Geometry generator | “Generating functions” (p. 1-65) | Documented | The manual brackets the three normal components together, as one optional group. Two calls in a parameter table (p. 1-5), such as `point(-20.30,40,0,0,1)`, have only five arguments. This page reads the period as a misprinted comma, because `point(-60,30,40,0,0,1)` in the same table has six. The normal vector must have the length 1 (p. 1-11). |
| `rad` | `rad(degrees)` | Angle in degrees as radians. | Angle conversion | “Mathematical functions in PCM” (p. 1-62) | Observed in CALYPSO | — |
| `radArccos` | `radArccos(value)` | Arc cosine of a number, in radians. | Radian trigonometric variant | “Trigonometric Functions” (p. 1-62) | Documented | — |
| `radArcsin` | `radArcsin(value)` | Arc sine of a number, in radians. | Radian trigonometric variant | “Trigonometric Functions” (p. 1-62) | Documented | — |
| `radArctan` | `radArctan(value)` | Arc tangent of a number, in radians. | Radian trigonometric variant | “Trigonometric Functions” (p. 1-62) | Documented | — |
| `radArctan2` | `radArctan2(dividend, divisor)` | Arc tangent of the quotient of two numbers, in radians. | Radian trigonometric variant | “Trigonometric Functions” (p. 1-62) | Documented | — |
| [`round`](functions/round.md) | `round(value, [places])` | Number rounded to a set number of decimal places. | General math | “Other functions” (p. 1-64) | Observed in CALYPSO | Without `places`, the result has no decimal places. |
| `sign` | `sign([number], value)` | Number multiplied by the sign of a value, where zero counts as positive. | General math | “Other functions” (p. 1-64) | Observed in CALYPSO | Without `number`, 1 is used. |
| `signWithZero` | `signWithZero([number], value)` | Number multiplied by the sign of a value, or zero when the value is zero. | General math | “Other functions” (p. 1-64) | Observed in CALYPSO | The manual’s table row is hyphen-wrapped as “signWith-Zero” (p. 1-64). The build’s table has the name unbroken. Without `number`, 1 is used. |
| `sin` | `sin(degrees)` | Sine of an angle in degrees. | Trigonometric | “Trigonometric Functions” (p. 1-62) | Observed in CALYPSO | Exercised by coupon bundle 1 (build 7.2.20, 2026-12-17). |
| `sinRad` | `sinRad(radians)` | Sine of an angle in radians. | Radian trigonometric variant | “Trigonometric Functions” (p. 1-62) | Documented | — |
| `sqrt` | `sqrt(value)` | Square root of a number. | General math | “Other functions” (p. 1-63) | Observed in CALYPSO | — |
| `squared` | `squared(value)` | Square of a number. | General math | “Other functions” (p. 1-63) | Observed in CALYPSO | — |
| `tan` | `tan(degrees)` | Tangent of an angle in degrees. | Trigonometric | “Trigonometric Functions” (p. 1-62) | Documented | — |
| `tanRad` | `tanRad(radians)` | Tangent of an angle in radians. | Radian trigonometric variant | “Trigonometric Functions” (p. 1-62) | Documented | — |
| `vector` | `vector(x, y, z)` | Vector with given components. | Geometry generator | “Generating functions” (p. 1-65) | Documented | — |

## String Handling

<sub>In the manual: “Character string functions in PCM”</sub>

| Name | Call | Description | Category | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- | --- | --- |
| `asc` | `asc(character)` | ASCII code of a character. | String | “Character string functions in PCM” (p. 1-65) | Observed in CALYPSO | — |
| `chr` | `chr(code)` | Character with a given ASCII code. | String | “Character string functions in PCM” (p. 1-65) | Observed in CALYPSO | — |
| `cr` | `cr()` | Line break as text. | String | “Character string functions in PCM” (p. 1-65) | Observed in CALYPSO | — |
| `format` | `format(number)` | Number as text. | String | “Character string functions in PCM” (p. 1-65) | Observed in CALYPSO | The manual’s example `format(3278,45)` (p. 1-66) writes a decimal comma, although its syntax rules make the point the decimal separator (p. 1-60). |
| `formatL` | `formatL(number, [length], [places])` | Number rounded to a set number of decimal places, as left-aligned text of a minimum length. | String | “Character string functions in PCM” (p. 1-65) | Documented | `places` can only follow `length`. The decimal point does not count toward `length`. |
| `formatR` | `formatR(number, [length], [places])` | Number rounded to a set number of decimal places, as right-aligned text of a minimum length. | String | “Character string functions in PCM” (p. 1-65) | Documented | `places` can only follow `length`. The decimal point does not count toward `length`. |
| [`inStr`](functions/inStr.md) | `inStr([startIndex], text, search)` | Position of the first match of one text in another. | String | “Character string functions in PCM” (p. 1-65) | Observed in CALYPSO | The manual puts the optional start index first (p. 1-65). **Observed in CALYPSO:** the 2026-12-08 run confirmed that order; a call with the start index last returned the fallback `9999`. |
| `len` | `len(text)` | Number of characters in a text. | String | “Character string functions in PCM” (p. 1-65) | Observed in CALYPSO | — |
| `mid` | `mid(text, startIndex, [length])` | Part of a text from a start position, up to a given length or to the end. | String | “Character string functions in PCM” (p. 1-65) | Observed in CALYPSO | — |
| [`qm`](functions/qm.md) | `qm()` | Double quotation mark as text. | String | “Character string functions in PCM” (p. 1-66) | Observed in CALYPSO | — |
| `strElement` | `strElement(index, separator, text)` | One element of a text that a separator divides, chosen by its position. | String | “Character string functions in PCM” (p. 1-66) | Observed in CALYPSO | Exercised by coupon bundle 1 (build 7.2.20, 2026-12-17). **Documented:** the manual’s second example, `strElement(4,"e","here,we,are,again")`, prints `ar` (p. 1-66). This page counts `,ar` as the fourth element, because splitting at every `e` gives `h`, `r`, `,w`, `,ar`, and `,again`. |
| `subStr` | `subStr(text, startIndex, endIndex)` | Part of a text from one position to another, both included. | String | “Character string functions in PCM” (p. 1-66) | Observed in CALYPSO | — |
| `text` | `text(value1, [value2], [value3])` | All given values joined into one text. | String | “Character string functions in PCM” (p. 1-66) | Observed in CALYPSO | The manual brackets `value2` and `value3` together, as one optional group. |
| [`val`](functions/val.md) | `val(text)` | Number that a text represents. | String | “Character string functions in PCM” (p. 1-66) | Observed in CALYPSO | The manual’s example `val("3278,45")` (p. 1-66) has a decimal comma inside the text. **Observed in CALYPSO:** `val` reads one: `val("3,75")` gave `3.75`. |

## Input / Output

<sub>In the manual: “PCM functions: Input and output”</sub>

| Name | Call | Description | Category | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- | --- | --- |
| `confirm` | `confirm(question)` | Shows a yes-or-no question and returns true for Yes and false for No. | Dialog and output | “PCM functions: Input and output” (p. 1-66) | Documented | — |
| `display` | `display(text)` | Shows text in a window without stopping the CNC run. | Dialog and output | “PCM functions: Input and output” (p. 1-67) | Documented | Three texts are commands instead (p. 1-67): `#displayCLOSE` closes all of these windows, `#displayOFF` ignores further `display` calls, and `#displayON` allows them again. |
| `inquireList` | `inquireList(title, item, ...)` | Shows a menu and returns the text of the chosen item. | Dialog and output | “PCM functions: Input and output” (p. 1-67) | Documented | The manual’s example (p. 1-68) ends the list with a comma, which its syntax line does not have. |
| `inquireNumber` | `inquireNumber(text, ...)` | Asks for a number in a dialog and returns it. | Dialog and output | “PCM functions: Input and output” (p. 1-68) | Documented | `cr()` between two texts breaks the line. The manual’s syntax lines (p. 1-68) list only texts and `cr()`, but its examples also pass a number variable. |
| `inquireParameterList` | `inquireParameterList(parameterName, comment, ...)` | Lets the user enter several parameters in one list. | Dialog and output | “PCM functions: Input and output” (p. 1-69) | Documented | Repeat the two together: a parameter name, then its comment, both as text. The dialog opens when the user selects the line in the settings and chooses **Calculate**. |
| `inquirePasswordText` | `inquirePasswordText(title)` | Asks for text in a dialog that masks the input, and returns the text. | Dialog and output | “PCM functions: Input and output” (p. 1-69) | Documented | — |
| `inquireText` | `inquireText(text, ...)` | Asks for text in a dialog and returns it. | Dialog and output | “PCM functions: Input and output” (p. 1-69) | Documented | `cr()` between two texts breaks the line. |
| `list` | `list(value, ...)` | List of the given values. | List | “PCM functions: Input and output” (p. 1-70) | Documented | The syntax line (p. 1-70) names features as the values; other examples also list numbers (p. 1-11) and variables (p. 1-60). |
| `message` | `message(value, ...)` | Shows one or more values in a message on the screen. | Dialog and output | “PCM functions: Input and output” (p. 1-70) | Observed in CALYPSO | Exercised by coupon bundle 2 (build 7.2.20, 2026-12-17). **Documented:** `cr()` as a value breaks the line (p. 1-70). |
| `print` | `print(value, ...)` | Adds the given values to the printout. | Dialog and output | “PCM functions: Input and output” (p. 1-70) | Documented | The manual’s syntax line and second example separate the values with semicolons (p. 1-70), but its other examples use commas (pp. 1-40, 1-47), as does its general rule for parameters (p. 1-60). The call works only while the print command is activated in the PCM test settings. |
| `redrawCAD` | `redrawCAD()` | Computes the features again and refreshes the CAD window. | Dialog and output | “PCM functions: Input and output” (p. 1-70) | Documented | — |

## File Handling

<sub>In the manual: “PCM functions: File commands”</sub>

| Name | Call | Description | Category | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- | --- | --- |
| [`addToFile`](functions/addToFile.md) | `addToFile(fileName, value, ...)` | Adds the given values to a file as one line, creating the file if needed. | File | “PCM functions: File commands” (p. 1-71) | Observed in CALYPSO | — |
| `addToFileUtf8` | — | — | File | — | Neither label | — |
| [`copyFile`](functions/copyFile.md) | `copyFile(fileName, copyName)` | Copies a file, and overwrites a file that already has the new name. | File | “PCM functions: File commands” (p. 1-71) | Observed in CALYPSO | — |
| [`deleteFile`](functions/deleteFile.md) | `deleteFile(fileName)` | Deletes a file. | File | “PCM functions: File commands” (p. 1-71) | Observed in CALYPSO | — |
| `directoryPath` | `directoryPath(directoryName)` | Path of a CALYPSO directory, given its symbolic name. | File | “PCM functions: File commands” (p. 1-71) | Documented | The manual lists the names, such as `actuals`, `results` and `workarea` (p. 1-72), without quotes and gives no example call. |
| `exportCharacteristicsHierarchy` | `exportCharacteristicsHierarchy()` | Writes all characteristics of the measurement plan to a text file, indented by group. | File | “PCM functions: File commands” (p. 1-72) | Documented | The file is always `cfHierarchy.txt` in the measurement plan directory. |
| `exportFrequencyParameters` | — | — | File | — | Neither label | — |
| `exportPoints` | `exportPoints(feature, fileName)` | Exports the points of a feature to a file. | File | “PCM functions: File commands” (p. 1-72) | Documented | The feature’s own export settings decide the format and content. |
| `fileExists` | `fileExists(fileName)` | Whether there is a file at a given path. | File | “PCM functions: File commands” (p. 1-73) | Documented | — |
| `generateTableColumn` | `generateTableColumn(column, functionName)` | Adds a column to the characteristics table file and fills it with the results of a PCM function. | File | “PCM functions: File commands” (p. 1-73) | Documented | The syntax line (p. 1-73) shows no quotes; the examples pass both values as text (p. 1-55). |
| `getActualInspectionDir` | `getActualInspectionDir()` | Directory where the current measurement plan is stored. | File | “PCM functions: File commands” (p. 1-73) | Documented | — |
| [`getRESULTS`](functions/getRESULTS.md) | `getRESULTS()` | Directory that holds the results of the measurement plan. | File | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-96) | Observed in CALYPSO | — |
| [`getWD`](functions/getWD.md) | `getWD()` | Current directory. | File | “PCM functions: File commands” (p. 1-73) | Observed in CALYPSO | — |
| `readCTFile` | `readCTFile(fileName)` | Loads a CT data set. | File | “PCM functions: File commands” (p. 1-73) | Documented | Needs the Metrotomography option. |
| `readListFile` | `readListFile(fileName)` | List made from the lines of a text file. | File | “PCM functions: File commands” (p. 1-74) | Documented | The example on p. 1-74 writes the file name without quotes; those on pp. 1-55 and 1-119 pass it as text. |
| [`readPCMFile`](functions/readPCMFile.md) | `readPCMFile(fileName, ...)` | Reads in a PCM file, whose parameters replace current ones of the same name. | File | “PCM functions: File commands” (p. 1-74) | Documented | Several values are joined into one file name. The manual’s examples (p. 1-74) have blanks inside the quoted names, and the second and third have no backslash after `c:`. |
| `readUserAttributes` | `readUserAttributes(fileName)` | Reads characteristic attributes from a tab-separated text file. | File | “PCM functions: File commands” (p. 1-75) | Documented | — |
| `renameFile` | `renameFile(oldName, newName)` | Gives a file a new name. | File | “PCM functions: File commands” (p. 1-75) | Observed in CALYPSO | Exercised by coupon bundle 1 (build 7.2.20, 2026-12-17). |
| [`runPCMFile`](functions/runPCMFile.md) | `runPCMFile(fileName)` | Runs the PCM commands in a text file and returns 0 on success or 9999 on an error. | File | “PCM functions: File commands” (p. 1-75) | Observed in CALYPSO | Exercised by coupon bundle 1 (build 7.2.20, 2026-12-17). **Documented:** the manual first says that a missing file stops the CNC run, then that the result is 9999 when the file does not exist (p. 1-76). The call needs the PCM Technology option (p. 1-76). |
| `saveViewToFile` | `saveViewToFile(viewName, fileName)` | Saves a stored CAD view as a JPEG file. | File | “PCM functions: File commands” (p. 1-76) | Documented | The manual’s text says the file takes the view’s name, but its syntax line has a separate file name (p. 1-76). |
| `selectFileDialog` | `selectFileDialog([directory], [filter], [title], [returnMode])` | Lets the user choose a file in a dialog and returns its path or name. | File | “PCM functions: File commands” (p. 1-76) | Documented | Each parameter can only follow the one before it. `directory` is a path or a symbolic name (p. 1-77); left blank, it is the measurement plan directory. `returnMode` 0 or blank returns the full path, 1 the file name, 2 the directory and 3 a file object, which can be read with `.head`, `.tail` and `.asString`. The manual’s syntax line closes the parenthesis too early, after `directory name`. |
| `waitForFile` | `waitForFile(fileName, [message], [showName], [timeout], [reportText], [checkDirectory])` | Stops the run until a file is available, a waiting time is over or the directory proves missing. | File | “PCM functions: File commands” (p. 1-77) | Documented | The manual brackets the last five parameters together, as one optional group (p. 1-78). `showName` and `checkDirectory` are 0 for no and 1 for yes; `timeout` is in seconds. Returns 0 when the file is available, 1 when the time is over and 2 when the directory does not exist. |
| `writeActualsToFile` | `writeActualsToFile([characteristic], [surfacePoints], [alignment], fileName)` | Saves filtered actual values to a file and returns whether that worked. | File | “PCM functions: File commands” (p. 1-78) | Documented | `alignment` can only follow `surfacePoints`. `surfacePoints` is `true` for surface points; `false` or no value gives stylus center points. Without `characteristic`, the current one is used; without `alignment`, the base alignment. A Curve Form characteristic takes only `characteristic` and `fileName`, and always gives surface points (p. 1-79). |
| `writeActualsToVDA` | `writeActualsToVDA([characteristic], [surfacePoints], [alignment], fileName)` | Saves filtered actual values to a file in VDA format and returns whether that worked. | File | “PCM functions: File commands” (p. 1-79) | Documented | `alignment` can only follow `surfacePoints`. `surfacePoints` is `true` for surface points; `false` or no value gives stylus center points. Without `characteristic`, the current one is used; without `alignment`, the base alignment. One of the manual’s short forms (p. 1-79) puts the comma after `characteristic` outside the brackets, unlike its syntax line. |
| `writeBliskFinishFile` | `writeBliskFinishFile(bliskName)` | Writes the finish file for BLADE PRO. | File | “PCM functions: File commands” (p. 1-80) | Documented | The file is `bliskfinish.xml`. Use the same `bliskName` as in `writeBliskStartFile`. For a Turbine Blade element in a loop, call it in the postsettings. |
| `writeBliskStartFile` | `writeBliskStartFile(bliskName)` | Writes the start file for BLADE PRO. | File | “PCM functions: File commands” (p. 1-80) | Documented | The file is `bliskstartup.xml`. Use the same `bliskName` as in `writeBliskFinishFile`. For a Turbine Blade element in a loop, call it in the presettings. |
| `writeCurveDistanceAsPlaneToFile` | `writeCurveDistanceAsPlaneToFile(characteristic, axis, fileName)` | Writes the distances between two curves to a file as the points of a virtual plane. | File | “PCM functions: File commands” (p. 1-80) | Documented | `axis` is 1, 2 or 3 for X, Y or Z. |
| `writeDiffCoordSysToFile` | `writeDiffCoordSysToFile([name1], [index1], [actual1], name2, [index2], [actual2], fileName)` | Writes the difference matrix of two coordinate systems to a file. | File | “PCM functions: File commands” (p. 1-81) | Documented | `index1` and `actual1` can only follow `name1`; without `name1`, the base alignment is used. An index is the loop index, by default the current one. `actual1` and `actual2` are `true` (the default) for the actual system and `false` for the nominal one. The manual’s table prints `actual1` as `Actual` (p. 1-82). |
| `writePointsCloudToFile` | `writePointsCloudToFile([pointCloud], fileName)` | Saves a point cloud to a session file. | File | “PCM functions: File commands” (p. 1-82) | Documented | Without `pointCloud`, the current feature is used, which only makes sense in the postsettings of a point cloud. |
| `writeUserAttributes` | `writeUserAttributes([fileName], [attribute], ...)` | Writes characteristic attributes with their values to a tab-separated text file. | File | “PCM functions: File commands” (p. 1-82) | Documented | With no parameters, it writes all attributes to `userattributes.txt` in the measurement plan directory. The manual describes `attribute` only after a `fileName`, although its syntax line brackets the two separately (p. 1-82). |

## Measurement Functions

<sub>In the manual: “PCM functions: Measurement-specific and measurement plan-specific functions”</sub>

| Name | Call | Description | Category | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- | --- | --- |
| `addCF` | `addCF(characteristicName, ...)`<br>`addCF(list)` | Includes further characteristics in the run. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-83) | Documented | `characteristicName` can also name a group. The added characteristics are checked even when they are not selected at CNC start. |
| `addME` | `addME(featureName, ...)` | Includes further features in the run. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-83) | Documented | Only takes effect when **Order of run** is set to **From Feature List**. |
| `baseSystem` | `baseSystem().attribute` | One value of the base alignment, such as an origin coordinate or a rotation angle. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-83) | Documented | The three `euler` attributes are in radians (p. 1-84). |
| [`clearParameter`](functions/clearParameter.md) | `clearParameter([parameterName], ...)` | Deletes the named variables, or all variables that were not entered directly. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-84) | Documented | — |
| `compute` | `compute(expression)` | Value of an expression or parameter name that is given as text. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-85) | Documented | — |
| `defineCFAttribute` | — | — | Measurement plan | — | Neither label | The build has it only in a flat CMM-relevance table, outside the category tables. |
| `defineFunctionEnd` | `defineFunctionEnd(returnValue)` | Ends the definition of a function and sets the value it returns. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-85) | Observed in CALYPSO | The manual’s example (p. 1-87) passes the name of a parameter in quotation marks: `defineFunctionEnd("C")`. |
| `defineFunctionStart` | `defineFunctionStart(functionName)` | Starts the definition of a function. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-85) | Observed in CALYPSO | — |
| `defineRecheckPartNumber` | `defineRecheckPartNumber(expression)` | Sets the expression that identifies a part when it is measured again. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-85) | Documented | The manual’s example passes the expression as text, but prints unescaped quotation marks inside that text: `"getRunID()+getRecordHead("order")"`. |
| `differenceSystem` | `differenceSystem().attribute` | Change in one value of an iterative alignment between its last two iterations. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-85) | Documented | The three `euler` attributes are in radians (p. 1-86). |
| `endInspection` | `endInspection()` | Ends the measurement plan run after the current characteristic or feature and creates the reports. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-86) | Observed in CALYPSO | Exercised by coupon bundle 1 (build 7.2.20, 2026-12-17). |
| `executeFunctionNamed` | `executeFunctionNamed(functionName)` | Runs a function that the script defined earlier and returns its value. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-86) | Observed in CALYPSO | — |
| [`getActual`](functions/getActual.md) | `getActual()`<br>`getActual(featureName, [loopIndex], [stepNumber]).attribute` | Actual value of the current characteristic, or of a feature, alignment, or bore pattern. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-87) | Observed in CALYPSO | Exercised by coupon bundle 1 (build 7.2.20, 2026-12-17). **Documented:** to pass `stepNumber` without `loopIndex`, keep the empty place between the commas: `getActual("StepCylinder1",,4).diameter` (p. 1-87). `stepNumber` applies only to stepped and parallel cylinders. |
| `getActualCurvePoint` | — | Returns 9999 when the given feature name does not exist. | Measurement plan | — | Observed in CALYPSO | The build has no function-table row for it. Exercised by coupon bundle 1 (build 7.2.20, 2026-12-17). **Observed in CALYPSO:** the call ran without the `Function: … not defined` dialog. The description comes from that run too: the call named a feature that does not exist, warned that a parameter is not defined, and returned `9999`. What the function returns for an existing feature is not known. |
| `getActualCurvePointCoord` | `getActualCurvePointCoord(curveName, coordinate, [loopIndex], pointNumber)` | One actual coordinate of a curve point, Cartesian or polar. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-91) | Documented | `coordinate` is `"X"`, `"Y"`, `"Z"`, `"Angle"`, `"Radius"`, or `"Height"`. |
| `getActualCurvePointDev` | `getActualCurvePointDev(curveName, [loopIndex], pointNumber)` | Deviation of a curve at one point. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-91) | Documented | — |
| `getActualCurvePointDevX` | `getActualCurvePointDevX(curveName, [loopIndex], pointNumber)` | How far one curve point deviates along X. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-92) | Documented | — |
| `getActualCurvePointDevY` | `getActualCurvePointDevY(curveName, [loopIndex], pointNumber)` | How far one curve point deviates along Y. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-92) | Documented | — |
| `getActualCurvePointDevZ` | `getActualCurvePointDevZ(curveName, [loopIndex], pointNumber)` | How far one curve point deviates along Z. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-92) | Documented | — |
| `getActualCurvePointLowTol` | `getActualCurvePointLowTol(curveName, [loopIndex], pointNumber)` | Lower tolerance of a curve at one point. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-92) | Documented | — |
| `getActualCurvePointUppTol` | `getActualCurvePointUppTol(curveName, [loopIndex], pointNumber)` | Upper tolerance of a curve at one point. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-92) | Documented | The manual’s syntax line (p. 1-93) prints the name `getActualCurvePointLowTol` by mistake; its examples use `getActualCurvePointUppTol`. |
| `getActualProfilePointCoord` | — | — | Measurement plan | — | Neither label | — |
| `getActualProfilePointDev` | — | — | Measurement plan | — | Neither label | — |
| `getCFAttribute` | `getCFAttribute([characteristicName], attributeName)` | Current value of an attribute of a characteristic. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-93) | Documented | Without `characteristicName`, the call works only inside functions. |
| `getCFGroupname` | `getCFGroupname([characteristicName])` | Name of the highest-level group that a characteristic belongs to. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-93) | Documented | Without `characteristicName`, the call works only inside functions. |
| `getCFGroupname2` | `getCFGroupname2([characteristicName])` | Name of the lowest-level group that a characteristic belongs to. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-93) | Documented | Without `characteristicName`, the call works only inside functions. |
| `getCFNames` | — | — | Measurement plan | — | Neither label | — |
| `getCornerPointFromCAD` | `getCornerPointFromCAD(extremum)` | Vector to the minimum or maximum corner of the CAD model, relative to the base alignment. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-93) | Documented | `extremum` is `"min"` or `"max"`. |
| `getFunctionObjectName` | `getFunctionObjectName()` | Name of the current characteristic. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-94) | Documented | — |
| `getGroupNames` | — | — | Measurement plan | — | Neither label | — |
| `getMaxActual` | `getMaxActual(bestFitName).deviation`<br>`getMaxActual(characteristicName, [loopIndex]).actual`<br>`getMaxActual(characteristicName, [loopIndex]).angleOfRadiusPoint` | Largest deviation in a bore pattern best fit, or the maximum of a two-point measurement or its angle. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-94) | Documented | `.actual` reads a two-point diameter or width; `.angleOfRadiusPoint` reads the angle of a two-point diameter. The manual prints one pair of quotation marks around the name and the loop index together, `"element_name[,loop_index]"`. This page reads them as two parameters, as in `getActual`. Give the characteristic’s name without its `^Max` suffix. |
| `getMinActual` | `getMinActual(characteristicName, [loopIndex]).actual`<br>`getMinActual(characteristicName, [loopIndex]).angleOfRadiusPoint` | Minimum of a two-point diameter or width, or the angle of the minimum diameter. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-94) | Documented | The manual prints one pair of quotation marks around the name and the loop index together, `"element_name[,loop_index]"`. This page reads them as two parameters, as in `getActual`. Give the characteristic’s name without its `^Min` suffix. |
| `getNominal` | `getNominal(featureName, [loopIndex], [stepNumber]).attribute` | One of a feature’s nominal values. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-95) | Documented | The manual’s syntax line brackets `loopIndex` and `stepNumber` as it does for `getActual`, but no example here leaves one out. This page takes the empty place for a missing `loopIndex` from the `getActual` example (p. 1-87). |
| `getNominalCurvePointCoord` | `getNominalCurvePointCoord(curveName, coordinate, pointNumber)` | One nominal coordinate of a curve point, Cartesian or polar. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-95) | Documented | `coordinate` is `"X"`, `"Y"`, `"Z"`, `"Angle"`, `"Radius"`, or `"Height"`. Unlike `getActualCurvePointCoord`, the manual shows no loop index. |
| `getParameterNamed` | `getParameterNamed(parameterName, [index])` | Value of a parameter that is looked up by its name. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-95) | Documented | The manual’s syntax line shows only the name. An example for `setWPTemperature` (p. 1-119) adds an index to read one value of a list: `getParameterNamed(ALIST,1)`. The manual’s second example (p. 1-96) assigns to `Basic color`, although its syntax rules do not permit blanks in names (p. 1-60). |
| `getRecheckMode` | `getRecheckMode()` | Whether repeat measurements are on: 1 for on, 0 for off. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-96) | Documented | — |
| `getRunID` | `getRunID()` | Mini-plan chosen for the CNC start, by name. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-96) | Documented | — |
| `getStartSetting` | `getStartSetting(setting)` | Value of one CNC start setting. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-96) | Documented | `setting` is a name from the manual’s table (pp. 1-96–1-97), such as `"runMode"`. The table prints Boolean return values both as `True` and as `TRUE`. |
| `inspectionToleranceState` | `inspectionToleranceState([toleranceStatus])` | Number of characteristics or alignments with a given status, or the tolerance status of the whole plan. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-97) | Documented | The manual’s syntax line shows the parameter as required, but its text and example (p. 1-98) leave it out to read the status of the plan. Its introduction says that the function counts features; its table says characteristics and alignments. |
| `isParameterDefined` | `isParameterDefined(parameterName, [loopIndex])` | Whether a variable, or one component of a list, is defined. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-98) | Observed in CALYPSO | Exercised by coupon bundle 2 (build 7.2.20, 2026-12-17). **Documented:** the manual closes the optional part with `}` instead of `]` (p. 1-98). |
| `measure` | `measure()`<br>`measure(featureName, [loopIndex]).attribute` | Actual value of the current characteristic, or of a feature, alignment, or bore pattern. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-99) | Documented | The manual prints the heading as `Measure`, but writes `measure` in every call. It describes the function in the same words as `getActual` and states no difference. |
| `measuringForce` | `measuringForce([force], [featureName])` | Sets or returns the measuring force of a feature or the measurement plan, in millinewtons. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-99) | Documented | With `force`, the call sets the measuring force; without it, the call returns the force. |
| `numberOfPointDistanceExceed` | `numberOfPointDistanceExceed(curveFormName, referenceValue)` | Number of curve points whose deviation is greater than a reference value. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-100) | Documented | The manual’s example passes `0.025`, but its explanation says 0.0025. |
| `numberOfPointDistanceLessThan` | `numberOfPointDistanceLessThan(curveFormName, referenceValue)` | Number of curve points whose deviation is smaller than a reference value. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-100) | Documented | — |
| `outputMultiQdas` | `outputMultiQdas(attributeName)` | Evaluates the results in Q-DAS separately, based on a characteristic attribute. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-100) | Documented | — |
| `setCF` | `setCF(characteristicName, ...)`<br>`setCF(list)` | Replaces the scope of measurement with the given characteristics. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-101) | Documented | `characteristicName` can also name a group. |
| `setCFAttribute` | `setCFAttribute(attributeName, value)` | Sets an attribute of the current characteristic to a value. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-101) | Documented | — |
| `setCurveJump` | — | — | Measurement plan | — | Neither label | — |
| `setElementStrategy` | `setElementStrategy([featureName], strategyName)` | Selects the strategy for a feature. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-101) | Documented | In a feature’s input parameters, the call acts on that feature; in those of the measurement plan, on the named feature. The manual prints the comma outside the brackets, `([feature_name],strategy_name)`, and does not say whether it stays when `featureName` is left out. The manual prints a stray degree sign before the name in its syntax line. |
| `setFilter` | `setFilter(name, [subelement], filterMethod, [filterType], [criterion], [limit1], [limit2], [connectSegments])` | Sets the filter for a feature, characteristic, or alignment. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-101) | Observed in CALYPSO | Exercised by coupon bundle 1 (build 7.2.20, 2026-12-17). **Documented:** without `subelement`, the call acts on the feature itself, or on Feature 1 when `name` is a characteristic or alignment; the manual says to name the subelement in that case. The manual’s syntax line marks no parameter as optional and does not show the one or two numbers after `criterion`. This page takes the optional parameters from its text and examples (pp. 1-102–1-104). `"off"` and `"fromFeature"` (characteristics only) end the call. The low-pass example gives one number, the band-pass examples two. Without `connectSegments`, segments are not connected; no example gives it after a single number. Returns 0, or a number from 1 to 5 for an error (p. 1-103). **Observed in CALYPSO:** the run’s call with one argument, `setFilter("x")`, returned `-1`, which the manual does not list. |
| `setGeometryInnerOuter` | `setGeometryInnerOuter(featureId)` | Defines a feature as an inner or outer element. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-104) | Documented | `featureId` is the text `INNER` or `OUTER`, not the name of a feature. The call acts only on the feature whose input parameters contain it. |
| `setInspectionStrategy` | `setInspectionStrategy(strategyName)` | Selects the strategy for the whole measurement plan. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-104) | Documented | Works only in the measurement plan’s input parameters. An empty name selects the evasion strategy. |
| `setLineScanGlobalSetting` | — | — | Measurement plan | — | Neither label | — |
| `setMissingBore` | `setMissingBore([featureName], searchDistance)` | Sets a search distance for the first probing and slows the travel up to that distance. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-104) | Documented | `featureName` can be left out in the input parameters of the current feature. |
| `setOutlier` | `setOutlier(name, [subelement], innerFactor, [outerFactor], [dataReduction], [pointCount], [toFeature], [iterations], [criterion], [limit1], [limit2])` | Sets the outlier elimination for a feature, characteristic, or alignment. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-104) | Documented | Without `subelement`, the call acts on the feature itself, or on Feature 1 when `name` is a characteristic or alignment; the manual says to name the subelement in that case. The manual’s syntax line (p. 1-105) marks no parameter as optional and does not show `pointCount`, `toFeature`, or the two numbers after `criterion`. This page takes the call from its text and examples (pp. 1-106–1-107). `pointCount` and `toFeature` are used only when `dataReduction` is `"adjacentPoints"`. In the examples, `"off"` and `"fromFeature"` (characteristics only) stand in place of `innerFactor` and end the call; the tables also list them for `outerFactor`, and `"fromFeature"` for `dataReduction`. The last example passes 2 iterations, but its explanation says 1. Returns 0, or a number from 1 to 5 for an error (p. 1-106). |
| `setParameterNamed` | `setParameterNamed(parameterName, value, [loopIndex])` | Assigns a value to the variable whose name is given. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-107) | Documented | The manual closes the optional part with `}` instead of `]`. Its example calls `setParameterNamed(Adress type,Adresse)`, although its text names the variable `Address type` and its syntax rules do not permit blanks in names (p. 1-60). |
| `setRecheckMode` | `setRecheckMode(recheck, [reset], [maximum])` | Turns repeat measurements on or off for the measurement plan. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-107) | Documented | `recheck` is 1 for on and 0 for off; `reset` is 1 to reset all part numbers; `maximum` is the largest number of repeats, 0 for no limit. The manual brackets `reset` and `maximum` separately, but does not say how to pass `maximum` without `reset`. |
| `setRoughnessValue` | `setRoughnessValue(characteristicName, roughnessParameter, nominal, upperValue, [lowerValue])` | Sets the nominal value and the upper and lower values of one roughness parameter. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-108) | Documented | `upperValue` and `lowerValue` are tolerances or limits, depending on the **Max/Min dimension** column of the feature window. Returns 0, or a negative number for an error. |
| `setRunID` | `setRunID(groupName, ...)` | Selects the mini-plans for the CNC start and replaces the saved selection. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-108) | Documented | `groupName` is the name of a characteristic group. The manual prints a stray degree sign before the name in its syntax line. |

## CMM Access

<sub>In the manual: “PCM functions: CMM-specific functions and travel commands”</sub>

| Name | Call | Description | Category | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- | --- | --- |
| `calculateRotosAngles` | — | — | CMM and travel | — | Neither label | — |
| `cmmCanUseNavigator` | `cmmCanUseNavigator()` | Whether VAST navigator is usable on this CMM. | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-109) | Documented | True when the CMM is suitable and has the option. The manual adds simulation mode as an alternative, but does not make clear whether the CMM must be suitable then too. |
| `cncBreak` | `cncBreak()` | Stops the CNC run. | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-109) | Documented | The manual says elsewhere (p. 1-25) that no printouts are generated. |
| `displayPositionCMM` | `displayPositionCMM()` | Opens the Position window and returns the machine coordinates it last showed. | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-109) | Documented | The user can set coordinates to zero in the window; the values shown after that are relative to the zero position. |
| `getActualSide` | `getActualSide()` | Current clearance plane. | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-110) | Documented | — |
| `getCNCMode` | `getCNCMode()` | How the CMM travels: manually or under CNC control. | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-110) | Documented | The value is `"manual"` or `"cnc"`. |
| `getNextStylusSystemName` | `getNextStylusSystemName()` | Name of the stylus system needed for the next stylus system change. | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-110) | Documented | — |
| `getPositionCMM` | `getPositionCMM()` | Where the probe is now, in machine coordinates. | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-110) | Documented | — |
| `getProbe` | `getProbe([stylus], [plate]).attribute` | One property of a stylus. | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-110) | Documented | The manual’s syntax line shows both names as required, but its text lets you omit the current stylus name, and its examples (p. 1-111) call `getProbe()` and `getProbe("probe_+Y")`. No example gives a plate without a stylus. |
| `getProbeRadiusFromActual` | `getProbeRadiusFromActual(feature, [pointIndex], [featureIndex])` | Radius in mm of the stylus that measured a point of a feature. | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-111) | Documented | `featureIndex` can only follow `pointIndex`. `pointIndex` is 1 by default; `featureIndex` selects a feature of a pattern. |
| `getRTData` | `getRTData(property)` | One property of the rotary table. | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-112) | Documented | `property` is a text such as `"rtId"`. The manual’s text says that the function returns data to the rotary table, but its table lists values read from it. |
| `getRTOffset` | `getRTOffset()` | Difference between the rotary table positions in the measurement plan and in machine coordinates. | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-113) | Documented | — |
| `getRTPosition` | `getRTPosition()` | Last position of the rotary table, as a relative value. | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-113) | Documented | The manual relates the value to features in the measurement plan and says that it can be set, but gives no way to set it here. It differs from the machine position, `getRTPositionCMM`, by the offset that `getRTOffset` returns (p. 1-113). |
| `getRTPositionCMM` | `getRTPositionCMM()` | Where the rotary table is, in the absolute coordinates of the machine. | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-113) | Documented | Read-only, unlike the value of `getRTPosition`. |
| `getRackAssignment` | `getRackAssignment()` | Active rack assignment. | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-112) | Documented | — |
| `getRotosAngles` | — | — | CMM and travel | — | Neither label | — |
| `getRunMode` | `getRunMode(state)` | Whether the CMM is in a given run state. | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-113) | Documented | `state` is a text such as `"simulation"`. |
| `getTemperatureCorrection` | `getTemperatureCorrection().attribute` | One property of the temperature correction. | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-113) | Documented | Four of the table temperatures exist only on certain machines with a thermal bending correction option (p. 1-114). |
| `isManProbeChange` | `isManProbeChange()` | Whether the stylus system is changed manually. | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-114) | Documented | — |
| `lowerableRT` | `lowerableRT(action)` | Raises or lowers the lowerable rotary table, or returns its status. | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-114) | Documented | `action` is `"UP"`, `"DOWN"` or `"STATUS"`. Without a lowerable rotary table, the call returns 9999 (p. 1-115). The manual’s syntax line prints a stray degree sign before the name. |
| `measVolumeIlluminationOff` | `measVolumeIlluminationOff()` | Switches off the measuring area lighting of an O-INSPECT machine. | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-115) | Documented | The manual recommends using it in the parameters of a feature. |
| `measVolumeIlluminationOn` | `measVolumeIlluminationOn()` | Switches on the measuring area lighting of an O-INSPECT machine. | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-115) | Documented | The manual recommends using it in the parameters of a feature. |
| `measureMTMValue` | `measureMTMValue()` | Measures the rotary table’s mass moment of inertia, load included. | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-115) | Documented | Needs a suitable rotary table that is installed and logged in. |
| `positionCMM` | `positionCMM(x, y, z, [axis1], [axis2], [axis3])` | Moves the probe straight to a position in machine coordinates, ignoring the clearance planes. | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-115) | Documented | The manual warns of a collision risk. It brackets `axis1`, `axis2` and `axis3` together, as one optional group: the order in which the axes move, such as `"Y","Z","X"` (p. 1-116). The default order is Z, Y, X. |
| `positionRS` | `positionRS(x, y, z, [coordinateSystem], [stylus])` | Moves the probe with a given stylus to a position in an alignment. | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-116) | Documented | The manual brackets `coordinateSystem` and `stylus` together, as one optional group. The base alignment is the default. |
| `readActualWPTemperature` | `readActualWPTemperature([sensors])` | Average current temperature of the chosen workpiece sensors, in degrees Celsius. | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-116) | Documented | `sensors` is a text of sensor numbers, such as `"1+2"` or `"1,3-5"`. Without it, the call uses the sensors chosen in the dialog. |
| `readWPTemperature` | `readWPTemperature()` | Reads and applies the workpiece temperature now instead of just before the first feature. | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-117) | Documented | Needs active temperature compensation. The manual allows it only once in a measurement plan. |
| `rtAxisDefinition` | `rtAxisDefinition(mode)` | Overrides whether the rotary table axis is loaded or qualified. | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-117) | Documented | `mode` is `"load"` or `"measure"`. |
| `searchDistance` | `searchDistance(distance)` | Sets how far before the nominal point the probe starts to search. | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-117) | Documented | `distance` is in units of 0.1 mm: `searchDistance(10.000)` sets 1 mm. The setting lasts until another call replaces it or a reset cancels it. |
| `setCNCMode` | `setCNCMode(mode)` | Switches the CMM between manual and CNC travel. | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-117) | Documented | `mode` is `"manual"` or `"cnc"`. |
| `setInspectionDrivingSpeed` | `setInspectionDrivingSpeed(speed)` | Sets the speed for travel between features. | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-118) | Documented | `speed` is in mm/s and cannot exceed the speed set at CNC start. |
| `setMTMValue` | `setMTMValue(inertia)` | Gives CALYPSO the mass moment of inertia to use for the rotary table with its load. | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-118) | Documented | `inertia` is in kg·m². |
| `setNavigationPath` | `setNavigationPath(direction, path)` | Chooses the travel path to or from the stylus system changer. | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-118) | Documented | `direction` is `"fromProbeChange"` or `"toProbeChange"`; `path` is the name of a defined path. If no path has that name, CALYPSO determines the path itself. |
| `setRotosAngles` | — | — | CMM and travel | — | Neither label | — |
| `setWPTemperature` | `setWPTemperature(temperature)` | Replaces the workpiece temperature in use with a given value. | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-118) | Documented | `temperature` is in °C. The command works only in the measurement plan defaults, with temperature compensation enabled there. |
| `stepRS` | `stepRS(x, y, z, [coordinateSystem])` | Moves the probe by a distance along each axis of an alignment, from its current position. | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-119) | Documented | The base alignment is the default. |

## System Access

<sub>In the manual: “PCM functions: System Commands”</sub>

| Name | Call | Description | Category | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- | --- | --- |
| `actCalypsoWindowName` | `actCalypsoWindowName()` | Window name that CALYPSO has in Windows. | System | “PCM functions: System Commands” (p. 1-119) | Documented | The manual’s syntax line has no parentheses (p. 1-119). This page adds them, as for every other call. |
| `closeSocket` | `closeSocket()` | Closes the channel through which another application reads CALYPSO data. | System | “PCM functions: System Commands” (p. 1-119) | Documented | Used with `openSocket` and `systemCallForResultAccess`. |
| `date` | `date()` | Current date, written in the format of the country’s language. | System | “PCM functions: System Commands” (p. 1-120) | Documented | — |
| `dateAndTime` | `dateAndTime()` | Current system date and time as text. | System | “PCM functions: System Commands” (p. 1-120) | Observed in CALYPSO | — |
| `dateInNumbers` | `dateInNumbers()` | Current date in figures. | System | “PCM functions: System Commands” (p. 1-120) | Documented | The manual calls the result numerical values, but its example shows one text, `12/07/03` (p. 1-120). |
| `expandCalypso` | `expandCalypso()` | Maximizes the CALYPSO window again or brings it to the front. | System | “PCM functions: System Commands” (p. 1-120) | Documented | The manual’s syntax line has no parentheses (p. 1-120). This page adds them, as for every other call. |
| `facsIsActive` | `facsIsActive()` | State of FACS: active or not. | System | “PCM functions: System Commands” (p. 1-120) | Documented | — |
| `language` | `language()` | Short code of the user interface language, such as de for German. | System | “PCM functions: System Commands” (p. 1-120) | Documented | The manual’s syntax line has a stray degree sign before the name; its example does not (p. 1-120). |
| `millisecondClockValue` | `millisecondClockValue()` | Current value of the CALYPSO millisecond counter. | System | “PCM functions: System Commands” (p. 1-120) | Documented | — |
| `minimumLengthOfNumber` | — | — | System | — | Neither label | — |
| `openSocket` | `openSocket()` | Opens the channel through which another application reads CALYPSO data. | System | “PCM functions: System Commands” (p. 1-121) | Documented | Used with `systemCallForResultAccess` and `closeSocket`. |
| `systemCall` | `systemCall(fileName)` | Runs an executable file while CALYPSO carries on. | System | “PCM functions: System Commands” (p. 1-121) | Documented | — |
| `systemCallForResultAccess` | `systemCallForResultAccess(command)` | Runs a command and waits for it, while the started application can read CALYPSO data. | System | “PCM functions: System Commands” (p. 1-121) | Documented | Use it between `openSocket` and `closeSocket`. |
| `systemCallIcon` | `systemCallIcon(fileName)` | Runs an executable file, minimized to an icon, and waits until it has finished. | System | “PCM functions: System Commands” (p. 1-122) | Documented | — |
| `systemCallWithWait` | `systemCallWithWait(fileName)` | Runs an executable file in a program window and waits until it has finished. | System | “PCM functions: System Commands” (p. 1-122) | Documented | — |
| `time` | `time()` | Time of day in hours, minutes, and seconds. | System | “PCM functions: System Commands” (p. 1-123) | Documented | — |
| `timeInSeconds` | `timeInSeconds()` | Time of day, given in seconds. | System | “PCM functions: System Commands” (p. 1-123) | Documented | The manual’s example shows the result as text, `"35246"`, and does not say when the count starts (p. 1-123). This page reads it as a count from midnight: 35246 seconds are 9:47:26, and the example for `time` on the same page is `9:46:28`. |
| `wait` | `wait(seconds)` | Stops the measurement plan run for a number of seconds. | System | “PCM functions: System Commands” (p. 1-123) | Documented | — |

## Protocol Access

<sub>In the manual: “PCM functions: Output in printout”, “PCM functions: Custom printout”</sub>

| Name | Call | Description | Category | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- | --- | --- |
| `defineProtocol` | `defineProtocol(parameter, value, ...)` | Sets one output property of the printout. | Protocol | “PCM functions: Output in printout” (p. 1-129) | Documented | Only the parameter `#medium` takes several values (p. 1-129). |
| `getRecHdForFil` | `getRecHdForFil(variable)` | Value of a printout header variable, with characters unsuitable for file names replaced. | Protocol | “PCM functions: Custom printout” (p. 1-123) | Documented | — |
| `getRecordHead` | `getRecordHead(variable)` | Current content of a variable in the printout header. | Protocol | “PCM functions: Custom printout” (p. 1-123) | Documented | — |
| `getRecordHeadM` | `getRecordHeadM(variable)` | Printout header value that belongs to the corresponding measurement. | Protocol | “PCM functions: Custom printout” (p. 1-124) | Documented | The manual does not say which measurement that is (p. 1-124). |
| `getRecordHeadUnchanged` | — | — | Protocol | — | Neither label | — |
| `presentationOff` | `presentationOff()` | Turns the custom printout off. | Protocol | “PCM functions: Custom printout” (p. 1-124) | Documented | — |
| `presentationOn` | `presentationOn()` | Turns the custom printout on. | Protocol | “PCM functions: Custom printout” (p. 1-124) | Documented | — |
| `setElementsForProtocol` | `setElementsForProtocol()` | Sets which characteristics are printed. | Protocol | “PCM functions: Custom printout” (p. 1-124) | Documented | The manual’s syntax line has neither parentheses nor parameters (p. 1-124). This page adds the parentheses, as for every other call. The text does not say how to name the characteristics. It refers to a command `displayGraphicsWhileSelection` that it explains nowhere. |
| `setProtocolOutput` | `setProtocolOutput(printoutType, output)` | Sets whether a type of printout is listed or printed, overriding the CNC start settings. | Protocol | “PCM functions: Custom printout” (p. 1-124) | Documented | `output` is `list` or `print`, as text. |
| `setProtocolSetting` | `setProtocolSetting(setting, value)` | Sets the output format or an attached page of the custom printout. | Protocol | “PCM functions: Custom printout” (p. 1-124) | Documented | `setting` is `outputFormat` or `userDefinedPages`, as text (p. 1-125). |
| `setRecordHead` | `setRecordHead(variable, value)` | Gives a variable in the printout header a new value. | Protocol | “PCM functions: Custom printout” (p. 1-125) | Documented | — |
| `setViewsForProtocol` | `setViewsForProtocol(viewName, ...)` | Sets which CAD views appear in the printout. | Protocol | “PCM functions: Custom printout” (p. 1-125) | Documented | — |

## Conditions / Loops

<sub>In the manual: “PCM functions: Conditions/Loops”</sub>

| Name | Call | Description | Category | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- | --- | --- |
| `for_next` | — | — | Control flow | “PCM functions: Conditions/Loops” (p. 1-125) | Observed in CALYPSO | — |
| `if_else_endif` | — | — | Control flow | “PCM functions: Conditions/Loops” (p. 1-126) | Observed in CALYPSO | Exercised by coupon bundle 1 (build 7.2.20, 2026-12-17). |
| `if_endif` | — | — | Control flow | “PCM functions: Conditions/Loops” (p. 1-126) | Observed in CALYPSO | Exercised by coupon bundle 2 (build 7.2.20, 2026-12-17). |
| `repeat_until` | — | — | Control flow | “PCM functions: Conditions/Loops” (p. 1-127) | Observed in CALYPSO | Exercised by coupon bundle 1 (build 7.2.20, 2026-12-17). |
| `selectCase_endSelect` | — | — | Control flow | “PCM functions: Conditions/Loops” (pp. 1-128–1-129) | Observed in CALYPSO | Exercised by coupon bundle 1 (build 7.2.20, 2026-12-17). |

## CAD

<sub>In the manual, for four of the names: “PCM functions: Measurement-specific and measurement plan-specific functions”</sub>

The manual documents four of these names, `clearCAD`, `loadCADFile`, `setShaded`, and `setWireframe`, among its measurement-specific functions; the remaining names are build-table presence only.

| Name | Call | Description | Category | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- | --- | --- |
| `clearCAD` | `clearCAD()` | Clears the CAD window. | CAD | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-84) | Documented | — |
| `deleteTechnologyPoints` | — | — | CAD | — | Neither label | — |
| `extractCADPoints` | — | — | CAD | — | Neither label | — |
| `loadCADFile` | `loadCADFile(path)` | Loads a CAD file of type SAB or SAT. | CAD | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-98) | Documented | `path` is the complete file path. |
| `moveCADModel` | — | — | CAD | — | Neither label | — |
| `reflectCADModel` | — | — | CAD | — | Neither label | — |
| `reorderBanner` | — | — | CAD | — | Neither label | — |
| `rotateCADModel` | — | — | CAD | — | Neither label | — |
| `saveView` | — | — | CAD | — | Neither label | — |
| `setArrowLength` | — | — | CAD | — | Neither label | — |
| `setCoordSysVisible` | — | — | CAD | — | Neither label | — |
| `setFit` | — | — | CAD | — | Neither label | — |
| `setShaded` | `setShaded()` | Shows the CAD model shaded. | CAD | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-109) | Documented | — |
| `setTarget` | — | — | CAD | — | Neither label | — |
| `setViewDirection` | — | — | CAD | — | Neither label | — |
| `setWireframe` | `setWireframe()` | Shows the CAD model as a wireframe. | CAD | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-109) | Documented | — |
| `showBanner` | — | — | CAD | — | Neither label | — |
| `stitchingCAD` | — | — | CAD | — | Neither label | — |

## Edit

None of these names is documented in the manual.

| Name | Call | Description | Category | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- | --- | --- |
| `addCircularPath` | — | — | Test-plan edit | — | Neither label | — |
| `computeId` | — | — | Test-plan edit | — | Neither label | — |
| `deleteCharacteristic` | — | — | Test-plan edit | — | Neither label | — |
| `deleteFeature` | — | — | Test-plan edit | — | Neither label | — |
| `deleteTechnology` | — | — | Test-plan edit | — | Neither label | — |
| `getFeatureElement` | — | — | Test-plan edit | — | Neither label | — |
| `getTechnology` | — | — | Test-plan edit | — | Neither label | — |
| `getTechnologySegment` | — | — | Test-plan edit | — | Neither label | — |
| `renameFeature` | — | — | Test-plan edit | — | Neither label | — |
| `setGeometryToCircle` | — | — | Test-plan edit | — | Neither label | — |
| `setGeometryToCone` | — | — | Test-plan edit | — | Neither label | — |
| `setGeometryToCylinder` | — | — | Test-plan edit | — | Neither label | — |
| `setNumberOfPoints` | — | — | Test-plan edit | — | Neither label | — |
| `setStep` | — | — | Test-plan edit | — | Neither label | — |

## Service

None of these names is documented in the manual.

| Name | Call | Description | Category | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- | --- | --- |
| `serviceCoeffizient` | — | — | Service | — | Neither label | — |
| `serviceEnd` | — | — | Service | — | Neither label | — |
| `serviceEndTemperatureProtElement` | — | — | Service | — | Neither label | — |
| `serviceEndTemperatureProtocol` | — | — | Service | — | Neither label | — |
| `serviceHeader` | — | — | Service | — | Neither label | — |
| `serviceSingleMeasurement` | — | — | Service | — | Neither label | — |
| `serviceStartTemperatureProtElement` | — | — | Service | — | Neither label | — |
| `serviceStartTemperatureProtocol` | — | — | Service | — | Neither label | — |
| `serviceTemperaturelement` | — | — | Service | — | Neither label | — |

## Not in the Editor’s List

The editor’s function window has no group for the names below.

### DMIS

None of these names is documented anywhere in the manual.

| Name | Call | Description | Category | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- | --- | --- |
| `DMIS` | — | — | DMIS | — | Neither label | — |
| `dmisoutput` | — | — | DMIS | — | Neither label | — |
| `goHome` | — | — | DMIS | — | Neither label | — |
| `inquireTextDMIS` | — | — | DMIS | — | Neither label | — |

### DMIS Preprocessor

These four names appear only in the DMIS preprocessor’s own function tables, not in the main function tables. `sqared` is a misspelled duplicate of `squared`.

| Name | Call | Description | Category | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- | --- | --- |
| `error` | — | — | DMIS preprocessor | — | Neither label | — |
| `P1` | — | — | DMIS preprocessor | — | Neither label | The manual’s examples use P1 as an ordinary parameter name (e.g. p. 1-68); it is not documented as a function. |
| `setProbe` | — | — | DMIS preprocessor | — | Neither label | — |
| `sqared` | — | — | DMIS preprocessor | — | Neither label | The build has it only in the DMIS preprocessor’s tables. This page reads it as a misspelled duplicate of `squared`. |

### Private

None of these names is documented in the manual.

| Name | Call | Description | Category | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- | --- | --- |
| `setOpticalOffset` | — | — | Private | — | Neither label | — |
| `setProbeOffset` | — | — | Private | — | Neither label | — |

### Internal

<sub>In the manual, for five of the names: “Bit operations”, “PCM functions: Input and output”, “PCM functions: CMM-specific functions and travel commands”</sub>

The build groups these names in an internal table. The manual documents five of them: `bitAnd`, `bitOr`, and `bitXor` under “Bit operations” (p. 1-63), `inquire` among the input and output functions (p. 1-67), and `rtPositionOffset` among the CMM-specific functions (p. 1-117). The rest are undocumented.

| Name | Call | Description | Category | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- | --- | --- |
| `activateProtocolling` | — | — | Internal | — | Neither label | — |
| `activateRTsquareCaaCorr` | — | — | Internal | — | Neither label | — |
| `activateTracing` | — | — | Internal | — | Neither label | — |
| `alignBSWithRt` | — | — | Internal | — | Neither label | — |
| `bitAnd` | `bitAnd(number1, number2)` | Bitwise AND of two integers. | Bit operations | “Bit operations” (p. 1-63) | Observed in CALYPSO | The manual has it under “Bit operations” (p. 1-63). The build lists it among its internal functions. |
| `bitOr` | `bitOr(number1, number2)` | Bitwise OR of two integers. | Bit operations | “Bit operations” (p. 1-63) | Observed in CALYPSO | The manual has it under “Bit operations” (p. 1-63), and its example spells it “bitOR”. The build lists it among its internal functions. |
| `bitXor` | `bitXor(number1, number2)` | Bitwise exclusive OR of two integers. | Bit operations | “Bit operations” (p. 1-63) | Observed in CALYPSO | The manual has it under “Bit operations” (p. 1-63). The build lists it among its internal functions. |
| `calculateCharacteristicList` | — | — | Internal | — | Neither label | — |
| `changeStylusNo` | — | — | Internal | — | Neither label | — |
| `changeStylusSystem` | — | — | Internal | — | Neither label | — |
| `checkTimes` | — | — | Internal | — | Neither label | — |
| `closeAllPlotts` | — | — | Internal | — | Neither label | — |
| `cmmInquire` | — | — | Internal | — | Neither label | — |
| `cmmosCommand` | — | — | Internal | — | Neither label | — |
| `deactivateRTsquareCaaCorr` | — | — | Internal | — | Neither label | — |
| `defineFunction` | — | — | Internal | — | Neither label | — |
| `deleteSTLPoints` | — | — | Internal | — | Neither label | — |
| `displayGrafics` | — | — | Internal | — | Neither label | — |
| `displayGraficsWhileSelections` | — | — | Internal | — | Neither label | — |
| `executeCode` | — | — | Internal | — | Neither label | — |
| `executeFunctionAtProbing` | — | — | Internal | — | Neither label | — |
| `executeFunctionBeforeProbing` | — | — | Internal | — | Neither label | — |
| `executeWS` | — | — | Internal | — | Neither label | — |
| `getActualCurveMaxSegDev` | — | — | Internal | — | Neither label | — |
| `getActualCurveMinSegDev` | — | — | Internal | — | Neither label | — |
| `getCheckNumber` | — | — | Internal | — | Neither label | — |
| `getComment` | — | — | Internal | — | Neither label | — |
| `getRackPorts` | — | — | Internal | — | Neither label | — |
| `getRotosID` | — | — | Internal | — | Neither label | — |
| `getSensProperty` | — | — | Internal | — | Neither label | — |
| `halt` | — | — | Internal | — | Neither label | — |
| `importResultFile` | — | — | Internal | — | Neither label | — |
| `inquire` | `inquire(prompt)` | Asks the user for a number in a dialog. | Internal | “PCM functions: Input and output” (p. 1-67) | Documented | Kept only for compatibility; the manual describes it as the same as `inquireNumber`. |
| `isRTsquareCaaCorrLoaded` | — | — | Internal | — | Neither label | — |
| `phillipsCL` | — | — | Internal | — | Neither label | — |
| `phillipsCR` | — | — | Internal | — | Neither label | — |
| `positionBS` | — | — | Internal | — | Neither label | — |
| `readProtHeadPara` | — | — | Internal | — | Neither label | — |
| `readSTLFile` | — | — | Internal | — | Neither label | — |
| `recall` | — | — | Internal | — | Neither label | — |
| `ret` | — | — | Internal | — | Neither label | — |
| `return` | — | — | Internal | — | Neither label | The manual’s “return mode” phrase (p. 1-77, under `selectFileDialog`) is unrelated; this name is never documented. |
| `rotateAbsolute` | — | — | Internal | — | Neither label | — |
| `rotateReference` | — | — | Internal | — | Neither label | — |
| `rotateWithDriveFree` | — | — | Internal | — | Neither label | — |
| `rtIsActive` | — | — | Internal | — | Neither label | — |
| `rtPositionOffset` | `rtPositionOffset(angle)` | Sets an offset angle for the rotary table, kept with the measurement plan. | Internal | “PCM functions: CMM-specific functions and travel commands” (p. 1-117) | Documented | `angle` is in radians. The manual describes the call in two ways: here it “moves” the rotary table to a position, but its example (pp. 1-56–1-57) puts the call in the presettings and says that the offset angle is saved in the measurement plan, even after the function is deleted. This page follows the example. The rotary table must be homed before the CNC run (p. 1-57). |
| `sdoInfo` | — | — | Internal | — | Neither label | — |
| `setBaseSystem` | — | — | Internal | — | Neither label | — |
| `setGroupRecordHead` | — | — | Internal | — | Neither label | — |
| `setLineProfileDefault` | — | — | Internal | — | Neither label | — |
| `setLineProfileDevBased` | — | — | Internal | — | Neither label | — |
| `setLineProfileTolBased` | — | — | Internal | — | Neither label | — |
| `setNewGeoStatToActualProbe` | — | — | Internal | — | Neither label | — |
| `setNewRadiusToActualProbe` | — | — | Internal | — | Neither label | — |
| `setRecordHeadForGroup` | — | — | Internal | — | Neither label | — |
| `setRotation` | — | — | Internal | — | Neither label | — |
| `setSensProperty` | — | — | Internal | — | Neither label | — |
| `settingGet` | — | — | Internal | — | Neither label | — |
| `settingPut` | — | — | Internal | — | Neither label | — |
| `squareRtCor` | — | — | Internal | — | Neither label | — |
| `switchToDeviation` | — | — | Internal | — | Neither label | — |
| `transformActualsToBaseSystem` | — | — | Internal | — | Neither label | — |
| `translate` | — | — | Internal | — | Neither label | — |
| `unzipFile` | — | — | Internal | — | Neither label | — |
| `viewElements` | — | — | Internal | — | Neither label | — |
| `writeNominalCurve` | — | — | Internal | — | Neither label | — |
| `zipDir` | — | — | Internal | — | Neither label | — |

## Provenance

- **Manual citations lead.** Each citation gives the section title and printed page in ZEISS’s *CALYPSO, Option 02: CALYPSO pcm — Operating Instructions*, version 2021 (document 61212-2721902), the same citation format the rest of this reference uses. Where a name’s group and the manual’s section differ, the citation names the manual’s section. A dash in the citation column means a text search across the manual’s PCM chapter found no documentation of the name.
- **Presence cross-check.** Every name was also cross-checked for presence against the 2021 build’s function tables. Names found only there are recorded as identifiers — runtime-observable names any PCM user can see — never as verbatim vendor source text, decompiled bodies, or quoted predictions.
- **The linter, the VS Code extension, the Notepad++ files, the Pygments lexer and the docs site read this page.** The linter's builtin catalog is generated from these tables by `cmd/catalogen`: each group becomes a catalog family, and the names listed outside the function tables become the near misses the linter must never accept as calls. The extension's highlighting grammar, completion and call hints come from the same tables, and so do the Notepad++ language and completion files the word table of the Pygments lexer, and the function pages of the docs site. A test fails when the page and a committed generated file drift apart, so a change to a section or row here is a change to them. The generator refuses a malformed row, or a function with a manual citation but no Call or Description, and names its line. Run `make generate` after editing the page.
- **Evidence statuses.** Every row reuses the [evidence labels](README.md#evidence-labels) defined for this reference; a row that carries neither label says so plainly.

## Evidence statuses

Every row carries one of the two [evidence labels](README.md#evidence-labels), or states plainly that it carries neither. As that definition allows for a catalog page, the observed check is stated once here for all rows: the **Observed in CALYPSO** rows were exercised by the combined [test coupon](../../GLOSSARY.md) run on an installed CALYPSO 2021 build, **Compute** on an idle scratch plan, 2026-12-08, or, where a row's notes say so, by coupon bundle 1 or coupon bundle 2 on CALYPSO 2021 build 7.2.20, **Compute** on an idle scratch plan, 2026-12-17.

The status describes the name, not the Call, Description, and Notes cells.

- **Observed in CALYPSO.** The name ran in one of those sessions; the row records that fact, and the observed behavior claims live on the function’s own page or on the other reference pages.
- **Documented.** The manual documents the name — the citation column gives the page — and catalog rows are unprobed unless a row states otherwise. This status is itself a discrepancy flag: every such row is manual-documented surface that no coupon run has covered yet.
- **Neither label.** The name carries no manual citation and no coupon run has exercised it. Its presence in the 2021 build’s function tables is the identifier-level fact the row records; the status is itself a discrepancy flag for documentation gaps and tooling targets.

## Counts

| Group | Names | Manual-cited | Observed in CALYPSO | Neither label |
| --- | --- | --- | --- | --- |
| Built-in function names in the 2021 build’s tables | 330 | 209 | 53 | 121 |
| Names that run without a function-table row | 1 | 0 | 1 | 0 |
| Control-flow keywords | 5 | 5 | 5 | 0 |
| DMIS-preprocessor-only names | 4 | 0 | 0 | 4 |
| Documented logical operators without a function-table row | 2 | 2 | 2 | 0 |
| **All rows** | **342** | **216** | **61** | **125** |

The combined coupon run on an installed CALYPSO 2021 build (2026-12-08) exercised 45 of the 216 manual-documented rows. On build 7.2.20 (2026-12-17), coupon bundle 1 exercised 10 more and coupon bundle 2 another 5; the remaining 156 documented rows are unprobed. Coupon bundle 1 also ran `getActualCurvePoint`, which has neither a manual citation nor a function-table row.
