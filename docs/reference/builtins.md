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
| `abs` | `abs(value)` | Absolute value of a number. | General math | “Other functions” (p. 1-64) | Observed in CALYPSO | — |
| `angle` | `angle(degrees, minutes, seconds)` | Angle in degrees, minutes, and seconds as decimal degrees. | Angle conversion | “Mathematical functions in PCM” (p. 1-62) | Observed in CALYPSO | The manual’s syntax line shows a single argument; the line below its table gives the three parts, separated by commas. The [observed](expressions.md#how-computed-values-display) call `angle(1,30,0)` used that form. |
| `arccos` | `arccos(value)` | Arc cosine of a number, in degrees. | Trigonometric | “Trigonometric Functions” (p. 1-62) | Documented | — |
| `arcsin` | `arcsin(value)` | Arc sine of a number, in degrees. | Trigonometric | “Trigonometric Functions” (p. 1-62) | Observed in CALYPSO | — |
| `arctan` | `arctan(value)` | Arc tangent of a number, in degrees. | Trigonometric | “Trigonometric Functions” (p. 1-62) | Observed in CALYPSO | — |
| `arctan2` | `arctan2(dividend, divisor)` | Arc tangent of the quotient of two numbers, in degrees. | Trigonometric | “Trigonometric Functions” (p. 1-62) | Observed in CALYPSO | — |
| `calculatePointOnHelix` | `calculatePointOnHelix(radius, index, lead, trapezoidAngle, coneAngle)` | Point on a cylindrical or conical helix or a tapered thread. | Geometry generator | “Generating functions” (p. 1-65) | Documented | Documented under the spelling “calculatePointOnHelx” (p. 1-65); the 2021 build’s table spells it with “-li-”. The manual describes the result as “points”, does not say what `index` counts, and names no unit for the angles. |
| `convert` | — | — | General math | — | Neither label | — |
| `cos` | `cos(degrees)` | Cosine of an angle in degrees. | Trigonometric | “Trigonometric Functions” (p. 1-62) | Documented | — |
| `deg` | `deg(radians)` | Angle in radians as decimal degrees. | Angle conversion | “Mathematical functions in PCM” (p. 1-62) | Observed in CALYPSO | — |
| `exp` | `exp(value)` | The number e raised to a given power. | General math | “Other functions” (p. 1-63) | Observed in CALYPSO | — |
| `int` | `int(value)` | Whole-number part of a number. | General math | “Other functions” (p. 1-64) | Observed in CALYPSO | — |
| `ln` | `ln(value)` | Natural logarithm of a number. | General math | “Other functions” (p. 1-64) | Observed in CALYPSO | — |
| `log` | `log(value)` | Base-10 logarithm of a number. | General math | “Other functions” (p. 1-64) | Observed in CALYPSO | — |
| `max` | `max(value, ...)` | Largest of the given values. | General math | “Other functions” (p. 1-64) | Observed in CALYPSO | — |
| `min` | `min(value, ...)` | Smallest of the given values. | General math | “Other functions” (p. 1-64) | Observed in CALYPSO | — |
| `mod` | `mod(dividend, divisor)` | Remainder after dividing one number by another. | General math | “Other functions” (p. 1-64) | Observed in CALYPSO | — |
| `not` | — | — | Logical operator | “Logical operators” (p. 1-63) | Observed in CALYPSO | Documented as a logical operator (p. 1-63); the build’s math table lists it among its functions. |
| `point` | `point(x, y, z, [normalX], [normalY], [normalZ])` | Point at given coordinates, with an optional normal vector. | Geometry generator | “Generating functions” (p. 1-65) | Documented | The manual brackets the three normal components together, as one optional group. Two calls in a parameter table (p. 1-5), such as `point(-20.30,40,0,0,1)`, have only five arguments; the period is probably a misprinted comma. |
| `rad` | `rad(degrees)` | Angle in degrees as radians. | Angle conversion | “Mathematical functions in PCM” (p. 1-62) | Observed in CALYPSO | — |
| `round` | `round(value, [places])` | Number rounded to a set number of decimal places. | General math | “Other functions” (p. 1-64) | Observed in CALYPSO | Without `places`, the result has no decimal places. |
| `sign` | `sign([number], value)` | Number multiplied by the sign of a value, where zero counts as positive. | General math | “Other functions” (p. 1-64) | Observed in CALYPSO | Without `number`, 1 is used. |
| `signWithZero` | `signWithZero([number], value)` | Number multiplied by the sign of a value, or zero when the value is zero. | General math | “Other functions” (p. 1-64) | Observed in CALYPSO | The manual’s table row is hyphen-wrapped as “signWith-Zero” (p. 1-64); the build name is unbroken. Without `number`, 1 is used. |
| `sin` | `sin(degrees)` | Sine of an angle in degrees. | Trigonometric | “Trigonometric Functions” (p. 1-62) | Observed in CALYPSO | Exercised by coupon bundle 1 (build 7.2.20, 2026-12-17). |
| `sqrt` | `sqrt(value)` | Square root of a number. | General math | “Other functions” (p. 1-63) | Observed in CALYPSO | — |
| `squared` | `squared(value)` | Square of a number. | General math | “Other functions” (p. 1-63) | Observed in CALYPSO | — |
| `tan` | `tan(degrees)` | Tangent of an angle in degrees. | Trigonometric | “Trigonometric Functions” (p. 1-62) | Documented | — |
| `vector` | `vector(x, y, z)` | Vector with given components. | Geometry generator | “Generating functions” (p. 1-65) | Documented | — |

## Compatibility trigonometric functions

| Name | Call | Description | Category | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- | --- | --- |
| `cosRad` | `cosRad(radians)` | Cosine of an angle in radians. | Radian trigonometric variant | “Trigonometric Functions” (p. 1-62) | Documented | — |
| `ord` | `ord(boolean)` | Boolean value as a number: 1 for true, 0 for false. | Boolean conversion | “Other functions” (p. 1-64) | Observed in CALYPSO | — |
| `radArccos` | `radArccos(value)` | Arc cosine of a number, in radians. | Radian trigonometric variant | “Trigonometric Functions” (p. 1-62) | Documented | — |
| `radArcsin` | `radArcsin(value)` | Arc sine of a number, in radians. | Radian trigonometric variant | “Trigonometric Functions” (p. 1-62) | Documented | — |
| `radArctan` | `radArctan(value)` | Arc tangent of a number, in radians. | Radian trigonometric variant | “Trigonometric Functions” (p. 1-62) | Documented | — |
| `radArctan2` | `radArctan2(dividend, divisor)` | Arc tangent of the quotient of two numbers, in radians. | Radian trigonometric variant | “Trigonometric Functions” (p. 1-62) | Documented | — |
| `sinRad` | `sinRad(radians)` | Sine of an angle in radians. | Radian trigonometric variant | “Trigonometric Functions” (p. 1-62) | Documented | — |
| `tanRad` | `tanRad(radians)` | Tangent of an angle in radians. | Radian trigonometric variant | “Trigonometric Functions” (p. 1-62) | Documented | — |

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
| `addCF` | — | — | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-83) | Documented | — |
| `addME` | — | — | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-83) | Documented | — |
| `baseSystem` | — | — | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-83) | Documented | — |
| `clearParameter` | — | — | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-84) | Documented | — |
| `compute` | — | — | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-85) | Documented | — |
| `defineCFAttribute` | — | — | Measurement plan | — | Neither label | Found only in the build’s flat CMM-relevance table, outside the category tables. |
| `defineFunctionEnd` | — | — | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-87) | Observed in CALYPSO | — |
| `defineFunctionStart` | — | — | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-85) | Observed in CALYPSO | — |
| `defineRecheckPartNumber` | — | — | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-85) | Documented | — |
| `differenceSystem` | — | — | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-85) | Documented | — |
| `endInspection` | — | — | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-86) | Observed in CALYPSO | Exercised by coupon bundle 1 (build 7.2.20, 2026-12-17). |
| `executeFunctionNamed` | — | — | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-86) | Observed in CALYPSO | — |
| `getActual` | — | — | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-87) | Observed in CALYPSO | Exercised by coupon bundle 1 (build 7.2.20, 2026-12-17). |
| `getActualCurvePoint` | — | — | Measurement plan | — | Observed in CALYPSO | Not in the build's function tables, yet a call runs without the `Function: … not defined` dialog: exercised by coupon bundle 1 (build 7.2.20, 2026-12-17). |
| `getActualCurvePointCoord` | — | — | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-91) | Documented | — |
| `getActualCurvePointDev` | — | — | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-91) | Documented | — |
| `getActualCurvePointDevX` | — | — | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-92) | Documented | — |
| `getActualCurvePointDevY` | — | — | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-92) | Documented | — |
| `getActualCurvePointDevZ` | — | — | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-92) | Documented | — |
| `getActualCurvePointLowTol` | — | — | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-92) | Documented | — |
| `getActualCurvePointUppTol` | — | — | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-92) | Documented | — |
| `getActualProfilePointCoord` | — | — | Measurement plan | — | Neither label | — |
| `getActualProfilePointDev` | — | — | Measurement plan | — | Neither label | — |
| `getCFAttribute` | — | — | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-93) | Documented | — |
| `getCFGroupname` | — | — | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-93) | Documented | — |
| `getCFGroupname2` | — | — | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-93) | Documented | — |
| `getCFNames` | — | — | Measurement plan | — | Neither label | — |
| `getCornerPointFromCAD` | — | — | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-93) | Documented | — |
| `getFunctionObjectName` | — | — | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-94) | Documented | — |
| `getGroupNames` | — | — | Measurement plan | — | Neither label | — |
| `getMaxActual` | — | — | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-94) | Documented | — |
| `getMinActual` | — | — | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-94) | Documented | — |
| `getNominal` | — | — | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-95) | Documented | — |
| `getNominalCurvePointCoord` | — | — | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-95) | Documented | — |
| `getParameterNamed` | — | — | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-95) | Documented | — |
| `getRecheckMode` | — | — | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-96) | Documented | — |
| `getRunID` | — | — | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-96) | Documented | — |
| `getStartSetting` | — | — | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-96) | Documented | — |
| `inspectionToleranceState` | — | — | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-97) | Documented | — |
| `isParameterDefined` | — | — | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-98) | Observed in CALYPSO | Exercised by coupon bundle 2 (build 7.2.20, 2026-12-17). |
| `measure` | — | — | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-99) | Documented | — |
| `measuringForce` | — | — | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-99) | Documented | — |
| `numberOfPointDistanceExceed` | — | — | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-100) | Documented | — |
| `numberOfPointDistanceLessThan` | — | — | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-100) | Documented | — |
| `outputMultiQdas` | — | — | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-100) | Documented | — |
| `setCF` | — | — | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-101) | Documented | — |
| `setCFAttribute` | — | — | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-101) | Documented | — |
| `setCurveJump` | — | — | Measurement plan | — | Neither label | — |
| `setElementStrategy` | — | — | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-101) | Documented | — |
| `setFilter` | — | — | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-101) | Observed in CALYPSO | Exercised by coupon bundle 1 (build 7.2.20, 2026-12-17). |
| `setGeometryInnerOuter` | — | — | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-104) | Documented | — |
| `setInspectionStrategy` | — | — | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-104) | Documented | — |
| `setLineScanGlobalSetting` | — | — | Measurement plan | — | Neither label | — |
| `setMissingBore` | — | — | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-104) | Documented | — |
| `setOutlier` | — | — | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-104) | Documented | — |
| `setParameterNamed` | — | — | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-107) | Documented | — |
| `setRecheckMode` | — | — | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-107) | Documented | — |
| `setRoughnessValue` | — | — | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-108) | Documented | — |
| `setRunID` | — | — | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-108) | Documented | — |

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
