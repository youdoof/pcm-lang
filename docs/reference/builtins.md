# Built-in functions

This page catalogs every PCM name that ZEISS CALYPSO 2021 recognizes as a built-in function or control-flow keyword. Names are grouped into family sections; the Category column carries the finer grouping the manual or the build uses within that family. Each row gives the name, how to call it, what it does in one line, its category, its manual citation, its evidence status, and discrepancy notes. **Call and Description are Documented from the row’s citation unless Notes says otherwise.** Fuller behavior claims live on the individual reference pages. The statement words, operators, and built-in values have [their own page](keywords.md).

## How to read Call and Description

- **A dash** means that nothing is recorded here. A name the manual does not document never gets a guessed call form.
- **Parameter names** describe the value to pass. They are this page’s own short names, not always the manual’s.
- **`[name]`** is an optional parameter. The commas stay outside the brackets; when you leave out the first or last parameter, leave out its comma too. Optional parameters stand where the manual puts them, which is not always last.
- **`...`** repeats the parameter before it as often as needed.
- **`.attribute`** after the call stands for the attribute to read from the result.
- **Several call forms** stand on separate lines of the cell. Notes explains optional parameters that depend on each other.

## Provenance

- **Manual citations lead.** Each citation gives the section title and printed page in ZEISS’s *CALYPSO, Option 02: CALYPSO pcm — Operating Instructions*, version 2021 (document 61212-2721902), the same citation format the rest of this reference uses. Where the build’s family and the manual’s section differ — a name documented in a section other than its build family — the citation names the manual’s section. A dash in the citation column means a text search across the manual’s PCM chapter found no documentation of the name.
- **Presence cross-check.** Every name was also cross-checked for presence against the 2021 build’s function tables. Names found only there are recorded as identifiers — runtime-observable names any PCM user can see — never as verbatim vendor source text, decompiled bodies, or quoted predictions.
- **The linter reads this page.** The linter's builtin catalog is generated from these tables by `cmd/catalogen`: each family section becomes a catalog family, and the names listed outside the function tables become the near misses the linter must never accept as calls. A test fails when the page and the committed catalog drift apart, so a change to a section or row here is a change to the catalog. The generator refuses a malformed row and names its line. Run `go generate ./internal/lint` after editing the page.
- **Evidence statuses.** Every row reuses the [evidence labels](README.md#evidence-labels) defined for this reference; a row that carries neither label says so plainly.

## Evidence statuses

Every row carries one of the two [evidence labels](README.md#evidence-labels), or states plainly that it carries neither. As that definition allows for a catalog page, the observed check is stated once here for all rows: the **Observed in CALYPSO** rows were exercised by the combined [test coupon](../../GLOSSARY.md) run on an installed CALYPSO 2021 build, **Compute** on an idle scratch plan, 2026-12-08, or, where a row's notes say so, by coupon bundle 1 or coupon bundle 2 on CALYPSO 2021 build 7.2.20, **Compute** on an idle scratch plan, 2026-12-17.

The status describes the name, not the Call and Description cells.

- **Observed in CALYPSO.** The name ran in one of those sessions; the row records that fact, and the observed behavior claims live on the individual pages.
- **Documented.** The manual documents the name — the citation column gives the page — and catalog rows are unprobed unless a row states otherwise. This status is itself a discrepancy flag: every such row is manual-documented surface that no coupon run has covered yet.
- **Neither label.** The name carries no manual citation and no coupon run has exercised it. Its presence in the 2021 build’s function tables is the identifier-level fact the row records; the status is itself a discrepancy flag for documentation gaps and tooling targets.

## Counts

| Group | Names | Manual-cited | Observed in CALYPSO | Neither label |
| --- | --- | --- | --- | --- |
| Built-in function names in the 2021 build’s tables | 330 | 209 | 53 | 121 |
| Names that run without a function-table row | 1 | 0 | 1 | 0 |
| Control-flow keywords | 5 | 5 | 5 | 0 |
| DMIS-preprocessor-only names | 4 | 0 | 0 | 4 |
| Documented logical operators without a function-table row | 2 | 2 | 0 | 0 |
| **All rows** | **342** | **216** | **59** | **125** |

The combined coupon run on an installed CALYPSO 2021 build (2026-12-08) exercised 45 of the 216 manual-documented rows, and coupon bundle 1 (build 7.2.20, 2026-12-17) exercised 10 more; the remaining 161 documented rows are unprobed. Coupon bundle 1 also ran `getActualCurvePoint`, which has neither a manual citation nor a function-table row.

## Mathematical functions

| Name | Call | Description | Category | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- | --- | --- |
| `abs` | — | — | General math | “Other functions” (p. 1-64) | Observed in CALYPSO | — |
| `angle` | — | — | Angle conversion | “Mathematical functions in PCM” (p. 1-62) | Observed in CALYPSO | — |
| `arccos` | — | — | Trigonometric | “Trigonometric Functions” (p. 1-62) | Documented | — |
| `arcsin` | — | — | Trigonometric | “Trigonometric Functions” (p. 1-62) | Observed in CALYPSO | — |
| `arctan` | — | — | Trigonometric | “Trigonometric Functions” (p. 1-62) | Observed in CALYPSO | — |
| `arctan2` | — | — | Trigonometric | “Trigonometric Functions” (p. 1-62) | Observed in CALYPSO | — |
| `calculatePointOnHelix` | — | — | Geometry generator | “Generating functions” (p. 1-65) | Documented | Documented under the spelling “calculatePointOnHelx” (p. 1-65); the 2021 build’s table spells it with “-li-”. |
| `convert` | — | — | General math | — | Neither label | — |
| `cos` | — | — | Trigonometric | “Trigonometric Functions” (p. 1-62) | Documented | — |
| `deg` | — | — | Angle conversion | “Mathematical functions in PCM” (p. 1-62) | Observed in CALYPSO | — |
| `exp` | — | — | General math | “Other functions” (p. 1-63) | Observed in CALYPSO | — |
| `int` | — | — | General math | “Other functions” (p. 1-64) | Observed in CALYPSO | — |
| `ln` | — | — | General math | “Other functions” (p. 1-64) | Observed in CALYPSO | — |
| `log` | — | — | General math | “Other functions” (p. 1-64) | Observed in CALYPSO | — |
| `max` | — | — | General math | “Other functions” (p. 1-64) | Observed in CALYPSO | — |
| `min` | — | — | General math | “Other functions” (p. 1-64) | Observed in CALYPSO | — |
| `mod` | — | — | General math | “Other functions” (p. 1-64) | Observed in CALYPSO | — |
| `not` | — | — | Logical operator | “Logical operators” (p. 1-63) | Observed in CALYPSO | Documented as a logical operator (p. 1-63); the build’s math table lists it among its functions. |
| `point` | — | — | Geometry generator | “Generating functions” (p. 1-65) | Documented | — |
| `rad` | — | — | Angle conversion | “Mathematical functions in PCM” (p. 1-62) | Observed in CALYPSO | — |
| `round` | — | — | General math | “Other functions” (p. 1-64) | Observed in CALYPSO | — |
| `sign` | — | — | General math | “Other functions” (p. 1-64) | Observed in CALYPSO | — |
| `signWithZero` | — | — | General math | “Other functions” (p. 1-64) | Observed in CALYPSO | The manual’s table row is hyphen-wrapped as “signWith-Zero” (p. 1-64); the build name is unbroken. |
| `sin` | — | — | Trigonometric | “Trigonometric Functions” (p. 1-62) | Observed in CALYPSO | Exercised by coupon bundle 1 (build 7.2.20, 2026-12-17). |
| `sqrt` | — | — | General math | “Other functions” (p. 1-63) | Observed in CALYPSO | — |
| `squared` | — | — | General math | “Other functions” (p. 1-63) | Observed in CALYPSO | — |
| `tan` | — | — | Trigonometric | “Trigonometric Functions” (p. 1-62) | Documented | — |
| `vector` | — | — | Geometry generator | “Generating functions” (p. 1-65) | Documented | — |

## Compatibility trigonometric functions

| Name | Call | Description | Category | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- | --- | --- |
| `cosRad` | — | — | Radian trigonometric variant | “Trigonometric Functions” (p. 1-62) | Documented | — |
| `ord` | — | — | Boolean conversion | “Other functions” (p. 1-64) | Observed in CALYPSO | — |
| `radArccos` | — | — | Radian trigonometric variant | “Trigonometric Functions” (p. 1-62) | Documented | — |
| `radArcsin` | — | — | Radian trigonometric variant | “Trigonometric Functions” (p. 1-62) | Documented | — |
| `radArctan` | — | — | Radian trigonometric variant | “Trigonometric Functions” (p. 1-62) | Documented | — |
| `radArctan2` | — | — | Radian trigonometric variant | “Trigonometric Functions” (p. 1-62) | Documented | — |
| `sinRad` | — | — | Radian trigonometric variant | “Trigonometric Functions” (p. 1-62) | Documented | — |
| `tanRad` | — | — | Radian trigonometric variant | “Trigonometric Functions” (p. 1-62) | Documented | — |

## Character string functions

| Name | Call | Description | Category | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- | --- | --- |
| `asc` | `asc(character)` | ASCII code of a character. | String | “Character string functions in PCM” (p. 1-65) | Observed in CALYPSO | — |
| `chr` | `chr(code)` | Character with a given ASCII code. | String | “Character string functions in PCM” (p. 1-65) | Observed in CALYPSO | — |
| `cr` | `cr()` | Line break as text. | String | “Character string functions in PCM” (p. 1-65) | Observed in CALYPSO | — |
| `format` | `format(number)` | Number as text. | String | “Character string functions in PCM” (p. 1-65) | Observed in CALYPSO | The manual’s example `format(3278,45)` (p. 1-66) writes a decimal comma, although its syntax rules make the point the decimal separator (p. 1-60). |
| `formatL` | `formatL(number, [length], [places])` | Number rounded to a set number of decimal places, as left-aligned text of a minimum length. | String | “Character string functions in PCM” (p. 1-65) | Documented | `places` can only follow `length`. The decimal point does not count toward `length`. |
| `formatR` | `formatR(number, [length], [places])` | Number rounded to a set number of decimal places, as right-aligned text of a minimum length. | String | “Character string functions in PCM” (p. 1-65) | Documented | `places` can only follow `length`. The decimal point does not count toward `length`. |
| `inStr` | `inStr([startIndex], text, search)` | Position of the first match of one text in another. | String | “Character string functions in PCM” (p. 1-65) | Observed in CALYPSO | The 2026-12-08 run confirmed the manual’s optional start index first (p. 1-65); a start-index-last call returned the 9999 fallback. |
| `len` | `len(text)` | Number of characters in a text. | String | “Character string functions in PCM” (p. 1-65) | Observed in CALYPSO | — |
| `mid` | `mid(text, startIndex, [length])` | Part of a text from a start position, up to a given length or to the end. | String | “Character string functions in PCM” (p. 1-65) | Observed in CALYPSO | — |
| `qm` | `qm()` | Double quotation mark as text. | String | “Character string functions in PCM” (p. 1-66) | Observed in CALYPSO | — |
| `strElement` | `strElement(index, separator, text)` | One element of a text that a separator divides, chosen by its position. | String | “Character string functions in PCM” (p. 1-66) | Observed in CALYPSO | Exercised by coupon bundle 1 (build 7.2.20, 2026-12-17). In the manual’s second example (p. 1-66), `strElement(4,"e","here,we,are,again")`, the fourth element between the separators is `,ar`, but the manual prints `ar`. |
| `subStr` | `subStr(text, startIndex, endIndex)` | Part of a text from one position to another, both included. | String | “Character string functions in PCM” (p. 1-66) | Observed in CALYPSO | — |
| `text` | `text(value1, [value2], [value3])` | All given values joined into one text. | String | “Character string functions in PCM” (p. 1-66) | Observed in CALYPSO | The manual brackets `value2` and `value3` together, as one optional group. |
| `val` | `val(text)` | Number that a text represents. | String | “Character string functions in PCM” (p. 1-66) | Observed in CALYPSO | The manual’s example `val("3278,45")` (p. 1-66) writes a decimal comma, although its syntax rules make the point the decimal separator (p. 1-60). |

## Input and output

| Name | Call | Description | Category | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- | --- | --- |
| `confirm` | — | — | Dialog and output | “PCM functions: Input and output” (p. 1-66) | Documented | — |
| `display` | — | — | Dialog and output | “PCM functions: Input and output” (p. 1-67) | Documented | — |
| `inquireList` | — | — | Dialog and output | “PCM functions: Input and output” (p. 1-67) | Documented | — |
| `inquireNumber` | — | — | Dialog and output | “PCM functions: Input and output” (p. 1-68) | Documented | — |
| `inquireParameterList` | — | — | Dialog and output | “PCM functions: Input and output” (p. 1-69) | Documented | — |
| `inquirePasswordText` | — | — | Dialog and output | “PCM functions: Input and output” (p. 1-69) | Documented | — |
| `inquireText` | — | — | Dialog and output | “PCM functions: Input and output” (p. 1-69) | Documented | — |
| `list` | — | — | List | “PCM functions: Input and output” (p. 1-70) | Documented | — |
| `message` | — | — | Dialog and output | “PCM functions: Input and output” (p. 1-70) | Observed in CALYPSO | Exercised by coupon bundle 2 (build 7.2.20, 2026-12-17). |
| `print` | — | — | Dialog and output | “PCM functions: Input and output” (p. 1-70) | Documented | — |
| `redrawCAD` | — | — | Dialog and output | “PCM functions: Input and output” (p. 1-70) | Documented | — |

## File commands

| Name | Call | Description | Category | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- | --- | --- |
| `addToFile` | — | — | File | “PCM functions: File commands” (p. 1-71) | Observed in CALYPSO | — |
| `addToFileUtf8` | — | — | File | — | Neither label | — |
| `copyFile` | — | — | File | “PCM functions: File commands” (p. 1-71) | Observed in CALYPSO | — |
| `deleteFile` | — | — | File | “PCM functions: File commands” (p. 1-71) | Observed in CALYPSO | — |
| `directoryPath` | — | — | File | “PCM functions: File commands” (p. 1-71) | Documented | — |
| `exportCharacteristicsHierarchy` | — | — | File | “PCM functions: File commands” (p. 1-72) | Documented | — |
| `exportFrequencyParameters` | — | — | File | — | Neither label | — |
| `exportPoints` | — | — | File | “PCM functions: File commands” (p. 1-72) | Documented | — |
| `fileExists` | — | — | File | “PCM functions: File commands” (p. 1-73) | Documented | — |
| `generateTableColumn` | — | — | File | “PCM functions: File commands” (p. 1-73) | Documented | — |
| `getActualInspectionDir` | — | — | File | “PCM functions: File commands” (p. 1-73) | Documented | — |
| `getRESULTS` | — | — | File | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-96) | Observed in CALYPSO | — |
| `getWD` | — | — | File | “PCM functions: File commands” (p. 1-73) | Observed in CALYPSO | — |
| `readCTFile` | — | — | File | “PCM functions: File commands” (p. 1-73) | Documented | — |
| `readListFile` | — | — | File | “PCM functions: File commands” (p. 1-74) | Documented | — |
| `readPCMFile` | — | — | File | “PCM functions: File commands” (p. 1-74) | Documented | — |
| `readUserAttributes` | — | — | File | “PCM functions: File commands” (p. 1-75) | Documented | — |
| `renameFile` | — | — | File | “PCM functions: File commands” (p. 1-75) | Observed in CALYPSO | Exercised by coupon bundle 1 (build 7.2.20, 2026-12-17). |
| `runPCMFile` | — | — | File | “PCM functions: File commands” (p. 1-75) | Observed in CALYPSO | Exercised by coupon bundle 1 (build 7.2.20, 2026-12-17). |
| `saveViewToFile` | — | — | File | “PCM functions: File commands” (p. 1-76) | Documented | — |
| `selectFileDialog` | — | — | File | “PCM functions: File commands” (p. 1-76) | Documented | — |
| `waitForFile` | — | — | File | “PCM functions: File commands” (p. 1-77) | Documented | — |
| `writeActualsToFile` | — | — | File | “PCM functions: File commands” (p. 1-78) | Documented | — |
| `writeActualsToVDA` | — | — | File | “PCM functions: File commands” (p. 1-79) | Documented | — |
| `writeBliskFinishFile` | — | — | File | “PCM functions: File commands” (p. 1-80) | Documented | — |
| `writeBliskStartFile` | — | — | File | “PCM functions: File commands” (p. 1-80) | Documented | — |
| `writeCurveDistanceAsPlaneToFile` | — | — | File | “PCM functions: File commands” (p. 1-80) | Documented | — |
| `writeDiffCoordSysToFile` | — | — | File | “PCM functions: File commands” (p. 1-81) | Documented | — |
| `writePointsCloudToFile` | — | — | File | “PCM functions: File commands” (p. 1-82) | Documented | — |
| `writeUserAttributes` | — | — | File | “PCM functions: File commands” (p. 1-82) | Documented | — |

## Measurement-specific and measurement plan-specific functions

| Name | Call | Description | Category | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- | --- | --- |
| `addCF` | `addCF(characteristicName, ...)`<br>`addCF(list)` | Adds characteristics to the scope of measurement. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-83) | Documented | `characteristicName` can also name a group. |
| `addME` | `addME(featureName, ...)` | Adds features to the scope of measurement. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-83) | Documented | Only takes effect when **Order of run** is set to **From Feature List**. |
| `baseSystem` | `baseSystem().attribute` | One value of the base alignment, such as an origin coordinate or a rotation angle. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-83) | Documented | — |
| `clearParameter` | `clearParameter([parameterName], ...)` | Deletes the named variables, or all variables that were not entered directly. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-84) | Documented | — |
| `compute` | `compute(expression)` | Value of an expression or parameter name that is given as text. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-85) | Documented | — |
| `defineCFAttribute` | — | — | Measurement plan | — | Neither label | Found only in the build’s flat CMM-relevance table, outside the category tables. |
| `defineFunctionEnd` | `defineFunctionEnd(returnValue)` | Ends the definition of a function and sets the value it returns. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-85) | Observed in CALYPSO | The manual’s example (p. 1-87) passes the name of a parameter in quotation marks: `defineFunctionEnd("C")`. |
| `defineFunctionStart` | `defineFunctionStart(functionName)` | Starts the definition of a function. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-85) | Observed in CALYPSO | — |
| `defineRecheckPartNumber` | `defineRecheckPartNumber(expression)` | Sets the expression that identifies a part when it is measured again. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-85) | Documented | The manual’s example passes the expression as text, but prints unescaped quotation marks inside that text: `"getRunID()+getRecordHead("order")"`. |
| `differenceSystem` | `differenceSystem().attribute` | Change in one value of an iterative alignment between its last two iterations. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-85) | Documented | — |
| `endInspection` | `endInspection()` | Ends the measurement plan run after the current characteristic or feature and creates the reports. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-86) | Observed in CALYPSO | Exercised by coupon bundle 1 (build 7.2.20, 2026-12-17). |
| `executeFunctionNamed` | `executeFunctionNamed(functionName)` | Runs a function that the script defined earlier and returns its value. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-86) | Observed in CALYPSO | — |
| `getActual` | `getActual()`<br>`getActual(featureName, [loopIndex], [stepNumber]).attribute` | Actual value of the current characteristic, or of a feature, alignment, or bore pattern. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-87) | Observed in CALYPSO | Exercised by coupon bundle 1 (build 7.2.20, 2026-12-17). To pass `stepNumber` without `loopIndex`, keep the empty place between the commas: `getActual("StepCylinder1",,4).diameter`. `stepNumber` applies only to stepped and parallel cylinders. |
| `getActualCurvePoint` | — | Returns 9999 when the given feature name does not exist. | Measurement plan | — | Observed in CALYPSO | Not in the build's function tables, yet a call runs without the `Function: … not defined` dialog: exercised by coupon bundle 1 (build 7.2.20, 2026-12-17). The description comes from that run: the call named a feature that does not exist, warned that a parameter is not defined, and returned `9999`. What the function returns for an existing feature is not known. |
| `getActualCurvePointCoord` | `getActualCurvePointCoord(curveName, coordinate, [loopIndex], pointNumber)` | Actual coordinate, angle, radius, or height of one curve point. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-91) | Documented | `coordinate` is `"X"`, `"Y"`, `"Z"`, `"Angle"`, `"Radius"`, or `"Height"`. |
| `getActualCurvePointDev` | `getActualCurvePointDev(curveName, [loopIndex], pointNumber)` | Deviation of a curve at one point. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-91) | Documented | — |
| `getActualCurvePointDevX` | `getActualCurvePointDevX(curveName, [loopIndex], pointNumber)` | Deviation of one curve point in the X direction. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-92) | Documented | — |
| `getActualCurvePointDevY` | `getActualCurvePointDevY(curveName, [loopIndex], pointNumber)` | Deviation of one curve point in the Y direction. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-92) | Documented | — |
| `getActualCurvePointDevZ` | `getActualCurvePointDevZ(curveName, [loopIndex], pointNumber)` | Deviation of one curve point in the Z direction. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-92) | Documented | — |
| `getActualCurvePointLowTol` | `getActualCurvePointLowTol(curveName, [loopIndex], pointNumber)` | Lower tolerance of a curve at one point. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-92) | Documented | — |
| `getActualCurvePointUppTol` | `getActualCurvePointUppTol(curveName, [loopIndex], pointNumber)` | Upper tolerance of a curve at one point. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-92) | Documented | The manual’s syntax line (p. 1-93) prints the name `getActualCurvePointLowTol` by mistake; its examples use `getActualCurvePointUppTol`. |
| `getActualProfilePointCoord` | — | — | Measurement plan | — | Neither label | — |
| `getActualProfilePointDev` | — | — | Measurement plan | — | Neither label | — |
| `getCFAttribute` | `getCFAttribute([characteristicName], attributeName)` | Current value of an attribute of a characteristic. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-93) | Documented | Without `characteristicName`, the call works only inside functions. |
| `getCFGroupname` | `getCFGroupname([characteristicName])` | Name of the highest-level group that a characteristic belongs to. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-93) | Documented | Without `characteristicName`, the call works only inside functions. |
| `getCFGroupname2` | `getCFGroupname2([characteristicName])` | Name of the lowest-level group that a characteristic belongs to. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-93) | Documented | Without `characteristicName`, the call works only inside functions. |
| `getCFNames` | — | — | Measurement plan | — | Neither label | — |
| `getCornerPointFromCAD` | `getCornerPointFromCAD(extremum)` | Minimum or maximum corner point of the CAD model in the base alignment, as a vector. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-93) | Documented | `extremum` is `"min"` or `"max"`. |
| `getFunctionObjectName` | `getFunctionObjectName()` | Name of the current characteristic. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-94) | Documented | — |
| `getGroupNames` | — | — | Measurement plan | — | Neither label | — |
| `getMaxActual` | `getMaxActual(bestFitName).deviation`<br>`getMaxActual(characteristicName, [loopIndex]).actual`<br>`getMaxActual(characteristicName, [loopIndex]).angleOfRadiusPoint` | Largest deviation in a bore pattern best fit, or the maximum of a two-point measurement or its angle. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-94) | Documented | `.actual` reads a two-point diameter or width; `.angleOfRadiusPoint` reads the angle of a two-point diameter. The manual prints one pair of quotation marks around the name and the loop index together, `"element_name[,loop_index]"`; this page reads them as two parameters, as in `getActual`. Give the characteristic’s name without its `^Max` suffix. |
| `getMinActual` | `getMinActual(characteristicName, [loopIndex]).actual`<br>`getMinActual(characteristicName, [loopIndex]).angleOfRadiusPoint` | Minimum of a two-point diameter or width, or the angle of the minimum diameter. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-94) | Documented | The manual prints one pair of quotation marks around the name and the loop index together, `"element_name[,loop_index]"`; this page reads them as two parameters, as in `getActual`. Give the characteristic’s name without its `^Min` suffix. |
| `getNominal` | `getNominal(featureName, [loopIndex], [stepNumber]).attribute` | Nominal value of a feature. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-95) | Documented | To pass `stepNumber` without `loopIndex`, keep the empty place between the commas, as in `getActual`. |
| `getNominalCurvePointCoord` | `getNominalCurvePointCoord(curveName, coordinate, pointNumber)` | Nominal coordinate, angle, radius, or height of one curve point. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-95) | Documented | `coordinate` is `"X"`, `"Y"`, `"Z"`, `"Angle"`, `"Radius"`, or `"Height"`. Unlike `getActualCurvePointCoord`, the manual shows no loop index. |
| `getParameterNamed` | `getParameterNamed(parameterName)` | Value of the parameter whose name is given as text. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-95) | Documented | The manual’s second example (p. 1-96) assigns to `Basic color`, although its syntax rules do not permit blanks in names (p. 1-60). |
| `getRecheckMode` | `getRecheckMode()` | Whether repeat measurements are on: 1 for on, 0 for off. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-96) | Documented | — |
| `getRunID` | `getRunID()` | Name of the mini-plan selected for the CNC start. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-96) | Documented | — |
| `getStartSetting` | `getStartSetting(setting)` | Value of one CNC start setting. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-96) | Documented | `setting` is a name from the manual’s table (pp. 1-96–1-97), such as `"runMode"`. The table prints Boolean return values both as `True` and as `TRUE`. |
| `inspectionToleranceState` | `inspectionToleranceState([toleranceStatus])` | Number of characteristics or alignments with a given status, or the tolerance status of the whole plan. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-97) | Documented | The manual’s syntax line shows the parameter as required, but its text and example (p. 1-98) leave it out to read the status of the plan. Its introduction says that the function counts features; its table says characteristics and alignments. |
| `isParameterDefined` | `isParameterDefined(parameterName, [loopIndex])` | Whether a variable, or one component of a list, is defined. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-98) | Observed in CALYPSO | Exercised by coupon bundle 2 (build 7.2.20, 2026-12-17). The manual closes the optional part with `}` instead of `]`. |
| `measure` | `measure()`<br>`measure(featureName, [loopIndex]).attribute` | Actual value of the current characteristic, or of a feature, alignment, or bore pattern. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-99) | Documented | The manual prints the heading as `Measure`, but writes `measure` in every call. It describes the function in the same words as `getActual` and states no difference. |
| `measuringForce` | `measuringForce([force], [featureName])` | Sets or returns the measuring force of a feature or the measurement plan, in millinewtons. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-99) | Documented | With `force`, the call sets the measuring force; without it, the call returns the force. |
| `numberOfPointDistanceExceed` | `numberOfPointDistanceExceed(curveFormName, referenceValue)` | Number of curve points whose deviation is greater than a reference value. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-100) | Documented | The manual’s example passes `0.025`, but its explanation says 0.0025. |
| `numberOfPointDistanceLessThan` | `numberOfPointDistanceLessThan(curveFormName, referenceValue)` | Number of curve points whose deviation is smaller than a reference value. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-100) | Documented | — |
| `outputMultiQdas` | `outputMultiQdas(attributeName)` | Creates a separate Q-DAS evaluation based on a characteristic attribute. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-100) | Documented | — |
| `setCF` | `setCF(characteristicName, ...)`<br>`setCF(list)` | Replaces the scope of measurement with the given characteristics. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-101) | Documented | `characteristicName` can also name a group. |
| `setCFAttribute` | `setCFAttribute(attributeName, value)` | Sets an attribute of the current characteristic to a value. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-101) | Documented | — |
| `setCurveJump` | — | — | Measurement plan | — | Neither label | — |
| `setElementStrategy` | `setElementStrategy([featureName], strategyName)` | Selects the strategy for a feature. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-101) | Documented | In a feature’s input parameters, the call acts on that feature; in those of the measurement plan, on the named feature. The manual prints the comma outside the brackets, `([feature_name],strategy_name)`, and does not say whether it stays when `featureName` is left out. The manual prints a stray degree sign before the name in its syntax line. |
| `setFilter` | `setFilter(name, [subelement], filterMethod, [filterType], [criterion], [limit1], [limit2], [connectSegments])` | Sets the filter for a feature, characteristic, or alignment. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-101) | Observed in CALYPSO | Exercised by coupon bundle 1 (build 7.2.20, 2026-12-17). `subelement` is needed when `name` is not a feature. The manual’s syntax line marks no parameter as optional and does not show the one or two numbers after `criterion`; the optional parameters here follow its text and examples (p. 1-103). `"off"` and `"fromFeature"` stand alone as `filterMethod`. |
| `setGeometryInnerOuter` | `setGeometryInnerOuter(featureId)` | Defines a feature as an inner or outer element. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-104) | Documented | `featureId` is the text `INNER` or `OUTER`, not the name of a feature. The call acts only on the feature whose input parameters contain it. |
| `setInspectionStrategy` | `setInspectionStrategy(strategyName)` | Selects the strategy for the whole measurement plan. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-104) | Documented | The call must stand in the input parameters of the measurement plan. |
| `setLineScanGlobalSetting` | — | — | Measurement plan | — | Neither label | — |
| `setMissingBore` | `setMissingBore([featureName], searchDistance)` | Sets the search distance before the first probing and slows the travel up to it. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-104) | Documented | `featureName` can be left out in the input parameters of the current feature. |
| `setOutlier` | `setOutlier(name, [subelement], innerFactor, [outerFactor], [dataReduction], [pointCount], [toFeature], [iterations], [criterion], [limit1], [limit2])` | Sets the outlier elimination for a feature, characteristic, or alignment. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-104) | Documented | `subelement` is needed when `name` is not a feature. The manual’s syntax line (p. 1-105) marks no parameter as optional and does not show `pointCount`, `toFeature`, or the two numbers after `criterion`; the call here follows its text and examples (pp. 1-106–1-107). `pointCount` and `toFeature` are used only when `dataReduction` is `"adjacentPoints"`. `"off"` and `"fromFeature"` stand alone in place of `innerFactor`. |
| `setParameterNamed` | `setParameterNamed(parameterName, value, [loopIndex])` | Assigns a value to the variable whose name is given. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-107) | Documented | The manual closes the optional part with `}` instead of `]`. Its example calls `setParameterNamed(Adress type,Adresse)`, although its text names the variable `Address type` and its syntax rules do not permit blanks in names (p. 1-60). |
| `setRecheckMode` | `setRecheckMode(recheck, [reset], [maximum])` | Turns repeat measurements on or off for the measurement plan. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-107) | Documented | `recheck` is 1 for on and 0 for off. The manual brackets `reset` and `maximum` separately, but does not say how to pass `maximum` without `reset`. |
| `setRoughnessValue` | `setRoughnessValue(characteristicName, roughnessParameter, nominal, upperValue, [lowerValue])` | Sets the nominal value and the tolerances or limits of one roughness parameter. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-108) | Documented | Returns 0, or a negative number for an error. |
| `setRunID` | `setRunID(groupName, ...)` | Selects the mini-plans for the CNC start and replaces the saved selection. | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-108) | Documented | `groupName` is the name of a characteristic group. The manual prints a stray degree sign before the name in its syntax line. |

## CMM-specific functions and travel commands

| Name | Call | Description | Category | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- | --- | --- |
| `calculateRotosAngles` | — | — | CMM and travel | — | Neither label | — |
| `cmmCanUseNavigator` | — | — | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-109) | Documented | — |
| `cncBreak` | — | — | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-109) | Documented | — |
| `displayPositionCMM` | — | — | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-109) | Documented | — |
| `getActualSide` | — | — | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-110) | Documented | — |
| `getCNCMode` | — | — | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-110) | Documented | — |
| `getNextStylusSystemName` | — | — | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-110) | Documented | — |
| `getPositionCMM` | — | — | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-110) | Documented | — |
| `getProbe` | — | — | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-110) | Documented | — |
| `getProbeRadiusFromActual` | — | — | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-111) | Documented | — |
| `getRTData` | — | — | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-112) | Documented | — |
| `getRTOffset` | — | — | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-113) | Documented | — |
| `getRTPosition` | — | — | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-113) | Documented | — |
| `getRTPositionCMM` | — | — | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-113) | Documented | — |
| `getRackAssignment` | — | — | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-112) | Documented | — |
| `getRotosAngles` | — | — | CMM and travel | — | Neither label | — |
| `getRunMode` | — | — | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-113) | Documented | — |
| `getTemperatureCorrection` | — | — | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-113) | Documented | — |
| `isManProbeChange` | — | — | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-114) | Documented | — |
| `lowerableRT` | — | — | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-112) | Documented | — |
| `measVolumeIlluminationOff` | — | — | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-115) | Documented | — |
| `measVolumeIlluminationOn` | — | — | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-115) | Documented | — |
| `measureMTMValue` | — | — | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-115) | Documented | — |
| `positionCMM` | — | — | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-115) | Documented | — |
| `positionRS` | — | — | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-116) | Documented | — |
| `readActualWPTemperature` | — | — | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-116) | Documented | — |
| `readWPTemperature` | — | — | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-117) | Documented | — |
| `rtAxisDefinition` | — | — | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-117) | Documented | — |
| `searchDistance` | — | — | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-117) | Documented | — |
| `setCNCMode` | — | — | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-117) | Documented | — |
| `setInspectionDrivingSpeed` | — | — | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-118) | Documented | — |
| `setMTMValue` | — | — | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-118) | Documented | — |
| `setNavigationPath` | — | — | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-118) | Documented | — |
| `setRotosAngles` | — | — | CMM and travel | — | Neither label | — |
| `setWPTemperature` | — | — | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-118) | Documented | — |
| `stepRS` | — | — | CMM and travel | “PCM functions: System Commands” (p. 1-119) | Documented | — |

## DMIS functions

None of these names is documented anywhere in the manual.

| Name | Call | Description | Category | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- | --- | --- |
| `DMIS` | — | — | DMIS | — | Neither label | — |
| `dmisoutput` | — | — | DMIS | — | Neither label | — |
| `goHome` | — | — | DMIS | — | Neither label | — |
| `inquireTextDMIS` | — | — | DMIS | — | Neither label | — |

## System commands

| Name | Call | Description | Category | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- | --- | --- |
| `actCalypsoWindowName` | — | — | System | “PCM functions: System Commands” (p. 1-119) | Documented | — |
| `closeSocket` | — | — | System | “PCM functions: System Commands” (p. 1-119) | Documented | — |
| `date` | — | — | System | “PCM functions: System Commands” (p. 1-120) | Documented | — |
| `dateAndTime` | — | — | System | “PCM functions: System Commands” (p. 1-120) | Observed in CALYPSO | — |
| `dateInNumbers` | — | — | System | “PCM functions: System Commands” (p. 1-120) | Documented | — |
| `expandCalypso` | — | — | System | “PCM functions: System Commands” (p. 1-120) | Documented | — |
| `facsIsActive` | — | — | System | “PCM functions: System Commands” (p. 1-120) | Documented | — |
| `language` | — | — | System | “PCM functions: System Commands” (p. 1-120) | Documented | — |
| `millisecondClockValue` | — | — | System | “PCM functions: System Commands” (p. 1-120) | Documented | — |
| `minimumLengthOfNumber` | — | — | System | — | Neither label | — |
| `openSocket` | — | — | System | “PCM functions: System Commands” (p. 1-121) | Documented | — |
| `systemCall` | — | — | System | “PCM functions: System Commands” (p. 1-121) | Documented | — |
| `systemCallForResultAccess` | — | — | System | “PCM functions: System Commands” (p. 1-121) | Documented | — |
| `systemCallIcon` | — | — | System | “PCM functions: System Commands” (p. 1-122) | Documented | — |
| `systemCallWithWait` | — | — | System | “PCM functions: System Commands” (p. 1-122) | Documented | — |
| `time` | — | — | System | “PCM functions: System Commands” (p. 1-123) | Documented | — |
| `timeInSeconds` | — | — | System | “PCM functions: System Commands” (p. 1-123) | Documented | — |
| `wait` | — | — | System | “PCM functions: System Commands” (p. 1-123) | Documented | — |

## Protocol and custom printout

| Name | Call | Description | Category | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- | --- | --- |
| `defineProtocol` | — | — | Protocol | “PCM functions: Output in printout” (p. 1-129) | Documented | — |
| `getRecHdForFil` | — | — | Protocol | “PCM functions: Custom printout” (p. 1-123) | Documented | — |
| `getRecordHead` | — | — | Protocol | “PCM functions: Custom printout” (p. 1-123) | Documented | — |
| `getRecordHeadM` | — | — | Protocol | “PCM functions: Custom printout” (p. 1-124) | Documented | — |
| `getRecordHeadUnchanged` | — | — | Protocol | — | Neither label | — |
| `presentationOff` | — | — | Protocol | “PCM functions: Custom printout” (p. 1-124) | Documented | — |
| `presentationOn` | — | — | Protocol | “PCM functions: Custom printout” (p. 1-124) | Documented | — |
| `setElementsForProtocol` | — | — | Protocol | “PCM functions: Custom printout” (p. 1-124) | Documented | — |
| `setProtocolOutput` | — | — | Protocol | “PCM functions: Custom printout” (p. 1-124) | Documented | — |
| `setProtocolSetting` | — | — | Protocol | “PCM functions: Custom printout” (p. 1-124) | Documented | — |
| `setRecordHead` | — | — | Protocol | “PCM functions: Conditions/Loops” (p. 1-125) | Documented | — |
| `setViewsForProtocol` | — | — | Protocol | “PCM functions: Conditions/Loops” (p. 1-125) | Documented | — |

## CAD functions

Only `clearCAD` and `loadCADFile` are documented in the manual; the remaining names are build-table presence only.

| Name | Call | Description | Category | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- | --- | --- |
| `clearCAD` | — | — | CAD | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-84) | Documented | — |
| `deleteTechnologyPoints` | — | — | CAD | — | Neither label | — |
| `extractCADPoints` | — | — | CAD | — | Neither label | — |
| `loadCADFile` | — | — | CAD | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-98) | Documented | — |
| `moveCADModel` | — | — | CAD | — | Neither label | — |
| `reflectCADModel` | — | — | CAD | — | Neither label | — |
| `reorderBanner` | — | — | CAD | — | Neither label | — |
| `rotateCADModel` | — | — | CAD | — | Neither label | — |
| `saveView` | — | — | CAD | — | Neither label | — |
| `setArrowLength` | — | — | CAD | — | Neither label | — |
| `setCoordSysVisible` | — | — | CAD | — | Neither label | — |
| `setFit` | — | — | CAD | — | Neither label | — |
| `setShaded` | — | — | CAD | “PCM functions: CMM-specific functions and travel commands” (p. 1-109) | Documented | — |
| `setTarget` | — | — | CAD | — | Neither label | — |
| `setViewDirection` | — | — | CAD | — | Neither label | — |
| `setWireframe` | — | — | CAD | “PCM functions: CMM-specific functions and travel commands” (p. 1-109) | Documented | — |
| `showBanner` | — | — | CAD | — | Neither label | — |
| `stitchingCAD` | — | — | CAD | — | Neither label | — |

## Test-plan edit functions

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

## Service functions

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

## Private functions

None of these names is documented in the manual.

| Name | Call | Description | Category | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- | --- | --- |
| `setOpticalOffset` | — | — | Private | — | Neither label | — |
| `setProbeOffset` | — | — | Private | — | Neither label | — |

## Internal functions

The build groups these names in an internal table. Most are undocumented; `bitAnd`, `bitOr`, and `bitXor` are the exceptions documented under “Bit operations” (p. 1-63).

| Name | Call | Description | Category | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- | --- | --- |
| `activateProtocolling` | — | — | Internal | — | Neither label | — |
| `activateRTsquareCaaCorr` | — | — | Internal | — | Neither label | — |
| `activateTracing` | — | — | Internal | — | Neither label | — |
| `alignBSWithRt` | — | — | Internal | — | Neither label | — |
| `bitAnd` | — | — | Bit operations | “Bit operations” (p. 1-63) | Observed in CALYPSO | Documented under “Bit operations” (p. 1-63) although the build lists it among its internal functions. |
| `bitOr` | — | — | Bit operations | “Bit operations” (p. 1-63) | Observed in CALYPSO | Documented under “Bit operations” (p. 1-63) although the build lists it among its internal functions; the manual’s example spells it “bitOR”. |
| `bitXor` | — | — | Bit operations | “Bit operations” (p. 1-63) | Observed in CALYPSO | Documented under “Bit operations” (p. 1-63) although the build lists it among its internal functions. |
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
| `inquire` | — | — | Internal | “PCM functions: Input and output” (p. 1-67) | Documented | — |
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
| `rtPositionOffset` | — | — | Internal | “PCM functions: CMM-specific functions and travel commands” (p. 1-117) | Documented | — |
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

## Control-flow keywords

| Name | Call | Description | Category | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- | --- | --- |
| `for_next` | — | — | Control flow | “PCM functions: Conditions/Loops” (p. 1-125) | Observed in CALYPSO | — |
| `if_else_endif` | — | — | Control flow | “PCM functions: Conditions/Loops” (p. 1-126) | Observed in CALYPSO | Exercised by coupon bundle 1 (build 7.2.20, 2026-12-17). |
| `if_endif` | — | — | Control flow | “PCM functions: Conditions/Loops” (p. 1-126) | Observed in CALYPSO | Exercised by coupon bundle 2 (build 7.2.20, 2026-12-17). |
| `repeat_until` | — | — | Control flow | “PCM functions: Conditions/Loops” (p. 1-127) | Observed in CALYPSO | Exercised by coupon bundle 1 (build 7.2.20, 2026-12-17). |
| `selectCase_endSelect` | — | — | Control flow | “PCM functions: Conditions/Loops” (pp. 1-128–1-129) | Observed in CALYPSO | Exercised by coupon bundle 1 (build 7.2.20, 2026-12-17). |

## DMIS preprocessor tables

These four names appear only in the DMIS preprocessor’s own function tables, not in the main function tables. `sqared` is a misspelled duplicate of `squared`.

| Name | Call | Description | Category | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- | --- | --- |
| `error` | — | — | DMIS preprocessor | — | Neither label | — |
| `P1` | — | — | DMIS preprocessor | — | Neither label | The manual’s examples use P1 as an ordinary parameter name (e.g. p. 1-68); it is not documented as a function. |
| `setProbe` | — | — | DMIS preprocessor | — | Neither label | — |
| `sqared` | — | — | DMIS preprocessor | — | Neither label | Misspelled duplicate of `squared`; found only in the DMIS preprocessor’s tables. |

## Logical operators without function-table rows

| Name | Call | Description | Category | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- | --- | --- |
| `and` | — | — | Logical operator | “Logical operators” (pp. 1-62–1-63) | Documented | No row in the build’s function tables. |
| `or` | — | — | Logical operator | “Logical operators” (pp. 1-62–1-63) | Documented | No row in the build’s function tables. |
