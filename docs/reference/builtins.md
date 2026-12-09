# Built-in functions

This page catalogs every PCM name that ZEISS CALYPSO 2021 recognizes as a built-in function or control-flow keyword. Names are grouped into family sections; the Category column carries the finer grouping the manual or the build uses within that family. Each row gives the name, its category, its manual citation, its evidence status, and discrepancy notes. The catalog records names, citations, and statuses only — behavior claims live on the individual reference pages.

## Provenance

- **Manual citations lead.** Each citation gives the section title and printed page in ZEISS’s *CALYPSO, Option 02: CALYPSO pcm — Operating Instructions*, version 2021 (document 61212-2721902), the same citation format the rest of this reference uses. Where the build’s family and the manual’s section differ — a name documented in a section other than its build family — the citation names the manual’s section. A dash in the citation column means a text search across the manual’s PCM chapter found no documentation of the name.
- **Presence cross-check.** Every name was also cross-checked for presence against the 2021 build’s function tables. Names found only there are recorded as identifiers — runtime-observable names any PCM user can see — never as verbatim vendor source text, decompiled bodies, or quoted predictions.
- **Evidence statuses** follow the [evidence labels](README.md#evidence-labels).

## Evidence statuses

- **Observed — 2026-12-08 coupon.** The name was exercised by the combined coupon run of 2026-12-08: checked on CALYPSO 2021 with **Compute** on an idle scratch plan. The status records that the name ran in that session; the observed behavior claims live on the individual pages.
- **Documented (unprobed).** The manual documents the name, and the 2026-12-08 coupon did not exercise it. This status is itself a discrepancy flag: every such row is manual-documented surface that no coupon has covered yet.
- **No manual citation found.** The name exists in the 2021 build’s function tables, but the manual never documents it. This status is itself a discrepancy flag for documentation gaps and tooling targets.

## Counts

| Group | Names | Manual-cited | Observed | No manual citation found |
| --- | --- | --- | --- | --- |
| Built-in function names in the 2021 build’s tables | 330 | 209 | 44 | 121 |
| Control-flow keywords | 5 | 5 | 1 | 0 |
| DMIS-preprocessor-only names | 4 | 0 | 0 | 4 |
| Documented logical operators without a function-table row | 2 | 2 | 0 | 0 |
| **All rows** | **341** | **216** | **45** | **125** |

The coupon exercised 45 of the 216 manual-documented rows; the remaining 171 documented rows are unprobed.

## Mathematical functions

| Name | Category | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- |
| `abs` | General math | “Other functions” (p. 1-64) | Observed — 2026-12-08 coupon | — |
| `angle` | Angle conversion | “Mathematical functions in PCM” (p. 1-62) | Observed — 2026-12-08 coupon | — |
| `arccos` | Trigonometric | “Trigonometric Functions” (p. 1-62) | Documented (unprobed) | — |
| `arcsin` | Trigonometric | “Trigonometric Functions” (p. 1-62) | Observed — 2026-12-08 coupon | — |
| `arctan` | Trigonometric | “Trigonometric Functions” (p. 1-62) | Observed — 2026-12-08 coupon | — |
| `arctan2` | Trigonometric | “Trigonometric Functions” (p. 1-62) | Observed — 2026-12-08 coupon | — |
| `calculatePointOnHelix` | Geometry generator | “Generating functions” (p. 1-65) | Documented (unprobed) | Documented under the spelling “calculatePointOnHelx” (p. 1-65); the 2021 build’s table spells it with “-li-”. |
| `convert` | General math | — | No manual citation found | — |
| `cos` | Trigonometric | “Trigonometric Functions” (p. 1-62) | Documented (unprobed) | — |
| `deg` | Angle conversion | “Mathematical functions in PCM” (p. 1-62) | Observed — 2026-12-08 coupon | — |
| `exp` | General math | “Other functions” (p. 1-63) | Observed — 2026-12-08 coupon | — |
| `int` | General math | “Other functions” (p. 1-64) | Observed — 2026-12-08 coupon | — |
| `ln` | General math | “Other functions” (p. 1-64) | Observed — 2026-12-08 coupon | — |
| `log` | General math | “Other functions” (p. 1-64) | Observed — 2026-12-08 coupon | — |
| `max` | General math | “Other functions” (p. 1-64) | Observed — 2026-12-08 coupon | — |
| `min` | General math | “Other functions” (p. 1-64) | Observed — 2026-12-08 coupon | — |
| `mod` | General math | “Other functions” (p. 1-64) | Observed — 2026-12-08 coupon | — |
| `not` | Logical operator | “Logical operators” (p. 1-63) | Observed — 2026-12-08 coupon | Documented as a logical operator (p. 1-63); the build’s math table lists it among its functions. |
| `point` | Geometry generator | “Generating functions” (p. 1-65) | Documented (unprobed) | — |
| `rad` | Angle conversion | “Mathematical functions in PCM” (p. 1-62) | Observed — 2026-12-08 coupon | — |
| `round` | General math | “Other functions” (p. 1-64) | Observed — 2026-12-08 coupon | — |
| `sign` | General math | “Other functions” (p. 1-64) | Observed — 2026-12-08 coupon | — |
| `signWithZero` | General math | “Other functions” (p. 1-64) | Observed — 2026-12-08 coupon | The manual’s table row is hyphen-wrapped as “signWith-Zero” (p. 1-64); the build name is unbroken. |
| `sin` | Trigonometric | “Trigonometric Functions” (p. 1-62) | Documented (unprobed) | — |
| `sqrt` | General math | “Other functions” (p. 1-63) | Observed — 2026-12-08 coupon | — |
| `squared` | General math | “Other functions” (p. 1-63) | Observed — 2026-12-08 coupon | — |
| `tan` | Trigonometric | “Trigonometric Functions” (p. 1-62) | Documented (unprobed) | — |
| `vector` | Geometry generator | “Generating functions” (p. 1-65) | Documented (unprobed) | — |

## Compatibility trigonometric functions

| Name | Category | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- |
| `cosRad` | Radian trigonometric variant | “Trigonometric Functions” (p. 1-62) | Documented (unprobed) | — |
| `ord` | Boolean conversion | “Other functions” (p. 1-64) | Observed — 2026-12-08 coupon | — |
| `radArccos` | Radian trigonometric variant | “Trigonometric Functions” (p. 1-62) | Documented (unprobed) | — |
| `radArcsin` | Radian trigonometric variant | “Trigonometric Functions” (p. 1-62) | Documented (unprobed) | — |
| `radArctan` | Radian trigonometric variant | “Trigonometric Functions” (p. 1-62) | Documented (unprobed) | — |
| `radArctan2` | Radian trigonometric variant | “Trigonometric Functions” (p. 1-62) | Documented (unprobed) | — |
| `sinRad` | Radian trigonometric variant | “Trigonometric Functions” (p. 1-62) | Documented (unprobed) | — |
| `tanRad` | Radian trigonometric variant | “Trigonometric Functions” (p. 1-62) | Documented (unprobed) | — |

## Character string functions

| Name | Category | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- |
| `asc` | String | “Character string functions in PCM” (p. 1-65) | Observed — 2026-12-08 coupon | — |
| `chr` | String | “Character string functions in PCM” (p. 1-65) | Observed — 2026-12-08 coupon | — |
| `cr` | String | “Character string functions in PCM” (p. 1-65) | Observed — 2026-12-08 coupon | — |
| `format` | String | “Character string functions in PCM” (p. 1-65) | Observed — 2026-12-08 coupon | — |
| `formatL` | String | “Character string functions in PCM” (p. 1-65) | Documented (unprobed) | — |
| `formatR` | String | “Character string functions in PCM” (p. 1-65) | Documented (unprobed) | — |
| `inStr` | String | “Character string functions in PCM” (p. 1-65) | Observed — 2026-12-08 coupon | The 2026-12-08 coupon confirmed the manual’s optional start index first (p. 1-65); a start-index-last call returned the 9999 fallback. |
| `len` | String | “Character string functions in PCM” (p. 1-65) | Observed — 2026-12-08 coupon | — |
| `mid` | String | “Character string functions in PCM” (p. 1-65) | Observed — 2026-12-08 coupon | — |
| `qm` | String | “Character string functions in PCM” (p. 1-66) | Observed — 2026-12-08 coupon | — |
| `strElement` | String | “Character string functions in PCM” (p. 1-66) | Documented (unprobed) | — |
| `subStr` | String | “Character string functions in PCM” (p. 1-66) | Observed — 2026-12-08 coupon | — |
| `text` | String | “Character string functions in PCM” (p. 1-66) | Observed — 2026-12-08 coupon | — |
| `val` | String | “Character string functions in PCM” (p. 1-66) | Observed — 2026-12-08 coupon | — |

## Input and output

| Name | Category | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- |
| `confirm` | Dialog and output | “PCM functions: Input and output” (p. 1-66) | Documented (unprobed) | — |
| `display` | Dialog and output | “PCM functions: Input and output” (p. 1-67) | Documented (unprobed) | — |
| `inquireList` | Dialog and output | “PCM functions: Input and output” (p. 1-67) | Documented (unprobed) | — |
| `inquireNumber` | Dialog and output | “PCM functions: Input and output” (p. 1-68) | Documented (unprobed) | — |
| `inquireParameterList` | Dialog and output | “PCM functions: Input and output” (p. 1-69) | Documented (unprobed) | — |
| `inquirePasswordText` | Dialog and output | “PCM functions: Input and output” (p. 1-69) | Documented (unprobed) | — |
| `inquireText` | Dialog and output | “PCM functions: Input and output” (p. 1-69) | Documented (unprobed) | — |
| `list` | List | “PCM functions: Input and output” (p. 1-70) | Documented (unprobed) | — |
| `message` | Dialog and output | “PCM functions: Input and output” (p. 1-70) | Documented (unprobed) | — |
| `print` | Dialog and output | “PCM functions: Input and output” (p. 1-70) | Documented (unprobed) | — |
| `redrawCAD` | Dialog and output | “PCM functions: Input and output” (p. 1-70) | Documented (unprobed) | — |

## File commands

| Name | Category | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- |
| `addToFile` | File | “PCM functions: File commands” (p. 1-71) | Observed — 2026-12-08 coupon | — |
| `addToFileUtf8` | File | — | No manual citation found | — |
| `copyFile` | File | “PCM functions: File commands” (p. 1-71) | Observed — 2026-12-08 coupon | — |
| `deleteFile` | File | “PCM functions: File commands” (p. 1-71) | Observed — 2026-12-08 coupon | — |
| `directoryPath` | File | “PCM functions: File commands” (p. 1-71) | Documented (unprobed) | — |
| `exportCharacteristicsHierarchy` | File | “PCM functions: File commands” (p. 1-72) | Documented (unprobed) | — |
| `exportFrequencyParameters` | File | — | No manual citation found | — |
| `exportPoints` | File | “PCM functions: File commands” (p. 1-72) | Documented (unprobed) | — |
| `fileExists` | File | “PCM functions: File commands” (p. 1-73) | Documented (unprobed) | — |
| `generateTableColumn` | File | “PCM functions: File commands” (p. 1-73) | Documented (unprobed) | — |
| `getActualInspectionDir` | File | “PCM functions: File commands” (p. 1-73) | Documented (unprobed) | — |
| `getRESULTS` | File | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-96) | Observed — 2026-12-08 coupon | — |
| `getWD` | File | “PCM functions: File commands” (p. 1-73) | Observed — 2026-12-08 coupon | — |
| `readCTFile` | File | “PCM functions: File commands” (p. 1-73) | Documented (unprobed) | — |
| `readListFile` | File | “PCM functions: File commands” (p. 1-74) | Documented (unprobed) | — |
| `readPCMFile` | File | “PCM functions: File commands” (p. 1-74) | Documented (unprobed) | — |
| `readUserAttributes` | File | “PCM functions: File commands” (p. 1-75) | Documented (unprobed) | — |
| `renameFile` | File | “PCM functions: File commands” (p. 1-75) | Documented (unprobed) | — |
| `runPCMFile` | File | “PCM functions: File commands” (p. 1-75) | Documented (unprobed) | — |
| `saveViewToFile` | File | “PCM functions: File commands” (p. 1-76) | Documented (unprobed) | — |
| `selectFileDialog` | File | “PCM functions: File commands” (p. 1-76) | Documented (unprobed) | — |
| `waitForFile` | File | “PCM functions: File commands” (p. 1-77) | Documented (unprobed) | — |
| `writeActualsToFile` | File | “PCM functions: File commands” (p. 1-78) | Documented (unprobed) | — |
| `writeActualsToVDA` | File | “PCM functions: File commands” (p. 1-79) | Documented (unprobed) | — |
| `writeBliskFinishFile` | File | “PCM functions: File commands” (p. 1-80) | Documented (unprobed) | — |
| `writeBliskStartFile` | File | “PCM functions: File commands” (p. 1-80) | Documented (unprobed) | — |
| `writeCurveDistanceAsPlaneToFile` | File | “PCM functions: File commands” (p. 1-80) | Documented (unprobed) | — |
| `writeDiffCoordSysToFile` | File | “PCM functions: File commands” (p. 1-81) | Documented (unprobed) | — |
| `writePointsCloudToFile` | File | “PCM functions: File commands” (p. 1-82) | Documented (unprobed) | — |
| `writeUserAttributes` | File | “PCM functions: File commands” (p. 1-82) | Documented (unprobed) | — |

## Measurement-specific and measurement plan-specific functions

| Name | Category | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- |
| `addCF` | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-83) | Documented (unprobed) | — |
| `addME` | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-83) | Documented (unprobed) | — |
| `baseSystem` | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-83) | Documented (unprobed) | — |
| `clearParameter` | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-84) | Documented (unprobed) | — |
| `compute` | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-85) | Documented (unprobed) | — |
| `defineCFAttribute` | Measurement plan | — | No manual citation found | Found only in the build’s flat CMM-relevance table, outside the category tables. |
| `defineFunctionEnd` | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-87) | Observed — 2026-12-08 coupon | — |
| `defineFunctionStart` | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-85) | Observed — 2026-12-08 coupon | — |
| `defineRecheckPartNumber` | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-85) | Documented (unprobed) | — |
| `differenceSystem` | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-85) | Documented (unprobed) | — |
| `endInspection` | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-86) | Documented (unprobed) | — |
| `executeFunctionNamed` | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-86) | Observed — 2026-12-08 coupon | — |
| `getActual` | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-87) | Documented (unprobed) | — |
| `getActualCurvePointCoord` | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-91) | Documented (unprobed) | — |
| `getActualCurvePointDev` | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-91) | Documented (unprobed) | — |
| `getActualCurvePointDevX` | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-92) | Documented (unprobed) | — |
| `getActualCurvePointDevY` | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-92) | Documented (unprobed) | — |
| `getActualCurvePointDevZ` | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-92) | Documented (unprobed) | — |
| `getActualCurvePointLowTol` | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-92) | Documented (unprobed) | — |
| `getActualCurvePointUppTol` | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-92) | Documented (unprobed) | — |
| `getActualProfilePointCoord` | Measurement plan | — | No manual citation found | — |
| `getActualProfilePointDev` | Measurement plan | — | No manual citation found | — |
| `getCFAttribute` | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-93) | Documented (unprobed) | — |
| `getCFGroupname` | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-93) | Documented (unprobed) | — |
| `getCFGroupname2` | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-93) | Documented (unprobed) | — |
| `getCFNames` | Measurement plan | — | No manual citation found | — |
| `getCornerPointFromCAD` | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-93) | Documented (unprobed) | — |
| `getFunctionObjectName` | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-94) | Documented (unprobed) | — |
| `getGroupNames` | Measurement plan | — | No manual citation found | — |
| `getMaxActual` | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-94) | Documented (unprobed) | — |
| `getMinActual` | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-94) | Documented (unprobed) | — |
| `getNominal` | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-95) | Documented (unprobed) | — |
| `getNominalCurvePointCoord` | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-95) | Documented (unprobed) | — |
| `getParameterNamed` | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-95) | Documented (unprobed) | — |
| `getRecheckMode` | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-96) | Documented (unprobed) | — |
| `getRunID` | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-96) | Documented (unprobed) | — |
| `getStartSetting` | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-96) | Documented (unprobed) | — |
| `inspectionToleranceState` | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-97) | Documented (unprobed) | — |
| `isParameterDefined` | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-98) | Documented (unprobed) | — |
| `measure` | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-99) | Documented (unprobed) | — |
| `measuringForce` | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-99) | Documented (unprobed) | — |
| `numberOfPointDistanceExceed` | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-100) | Documented (unprobed) | — |
| `numberOfPointDistanceLessThan` | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-100) | Documented (unprobed) | — |
| `outputMultiQdas` | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-100) | Documented (unprobed) | — |
| `setCF` | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-101) | Documented (unprobed) | — |
| `setCFAttribute` | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-101) | Documented (unprobed) | — |
| `setCurveJump` | Measurement plan | — | No manual citation found | — |
| `setElementStrategy` | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-101) | Documented (unprobed) | — |
| `setFilter` | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-101) | Documented (unprobed) | — |
| `setGeometryInnerOuter` | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-104) | Documented (unprobed) | — |
| `setInspectionStrategy` | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-104) | Documented (unprobed) | — |
| `setLineScanGlobalSetting` | Measurement plan | — | No manual citation found | — |
| `setMissingBore` | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-104) | Documented (unprobed) | — |
| `setOutlier` | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-104) | Documented (unprobed) | — |
| `setParameterNamed` | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-107) | Documented (unprobed) | — |
| `setRecheckMode` | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-107) | Documented (unprobed) | — |
| `setRoughnessValue` | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-108) | Documented (unprobed) | — |
| `setRunID` | Measurement plan | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-108) | Documented (unprobed) | — |

## CMM-specific functions and travel commands

| Name | Category | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- |
| `calculateRotosAngles` | CMM and travel | — | No manual citation found | — |
| `cmmCanUseNavigator` | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-109) | Documented (unprobed) | — |
| `cncBreak` | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-109) | Documented (unprobed) | — |
| `displayPositionCMM` | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-109) | Documented (unprobed) | — |
| `getActualSide` | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-110) | Documented (unprobed) | — |
| `getCNCMode` | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-110) | Documented (unprobed) | — |
| `getNextStylusSystemName` | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-110) | Documented (unprobed) | — |
| `getPositionCMM` | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-110) | Documented (unprobed) | — |
| `getProbe` | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-110) | Documented (unprobed) | — |
| `getProbeRadiusFromActual` | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-111) | Documented (unprobed) | — |
| `getRTData` | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-112) | Documented (unprobed) | — |
| `getRTOffset` | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-113) | Documented (unprobed) | — |
| `getRTPosition` | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-113) | Documented (unprobed) | — |
| `getRTPositionCMM` | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-113) | Documented (unprobed) | — |
| `getRackAssignment` | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-112) | Documented (unprobed) | — |
| `getRotosAngles` | CMM and travel | — | No manual citation found | — |
| `getRunMode` | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-113) | Documented (unprobed) | — |
| `getTemperatureCorrection` | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-113) | Documented (unprobed) | — |
| `isManProbeChange` | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-114) | Documented (unprobed) | — |
| `lowerableRT` | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-112) | Documented (unprobed) | — |
| `measVolumeIlluminationOff` | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-115) | Documented (unprobed) | — |
| `measVolumeIlluminationOn` | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-115) | Documented (unprobed) | — |
| `measureMTMValue` | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-115) | Documented (unprobed) | — |
| `positionCMM` | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-115) | Documented (unprobed) | — |
| `positionRS` | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-116) | Documented (unprobed) | — |
| `readActualWPTemperature` | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-116) | Documented (unprobed) | — |
| `readWPTemperature` | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-117) | Documented (unprobed) | — |
| `rtAxisDefinition` | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-117) | Documented (unprobed) | — |
| `searchDistance` | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-117) | Documented (unprobed) | — |
| `setCNCMode` | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-117) | Documented (unprobed) | — |
| `setInspectionDrivingSpeed` | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-118) | Documented (unprobed) | — |
| `setMTMValue` | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-118) | Documented (unprobed) | — |
| `setNavigationPath` | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-118) | Documented (unprobed) | — |
| `setRotosAngles` | CMM and travel | — | No manual citation found | — |
| `setWPTemperature` | CMM and travel | “PCM functions: CMM-specific functions and travel commands” (p. 1-118) | Documented (unprobed) | — |
| `stepRS` | CMM and travel | “PCM functions: System Commands” (p. 1-119) | Documented (unprobed) | — |

## DMIS functions

None of these names is documented anywhere in the manual.

| Name | Category | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- |
| `DMIS` | DMIS | — | No manual citation found | — |
| `dmisoutput` | DMIS | — | No manual citation found | — |
| `goHome` | DMIS | — | No manual citation found | — |
| `inquireTextDMIS` | DMIS | — | No manual citation found | — |

## System commands

| Name | Category | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- |
| `actCalypsoWindowName` | System | “PCM functions: System Commands” (p. 1-119) | Documented (unprobed) | — |
| `closeSocket` | System | “PCM functions: System Commands” (p. 1-119) | Documented (unprobed) | — |
| `date` | System | “PCM functions: System Commands” (p. 1-120) | Documented (unprobed) | — |
| `dateAndTime` | System | “PCM functions: System Commands” (p. 1-120) | Observed — 2026-12-08 coupon | — |
| `dateInNumbers` | System | “PCM functions: System Commands” (p. 1-120) | Documented (unprobed) | — |
| `expandCalypso` | System | “PCM functions: System Commands” (p. 1-120) | Documented (unprobed) | — |
| `facsIsActive` | System | “PCM functions: System Commands” (p. 1-120) | Documented (unprobed) | — |
| `language` | System | “PCM functions: System Commands” (p. 1-120) | Documented (unprobed) | — |
| `millisecondClockValue` | System | “PCM functions: System Commands” (p. 1-120) | Documented (unprobed) | — |
| `minimumLengthOfNumber` | System | — | No manual citation found | — |
| `openSocket` | System | “PCM functions: System Commands” (p. 1-121) | Documented (unprobed) | — |
| `systemCall` | System | “PCM functions: System Commands” (p. 1-121) | Documented (unprobed) | — |
| `systemCallForResultAccess` | System | “PCM functions: System Commands” (p. 1-121) | Documented (unprobed) | — |
| `systemCallIcon` | System | “PCM functions: System Commands” (p. 1-122) | Documented (unprobed) | — |
| `systemCallWithWait` | System | “PCM functions: System Commands” (p. 1-122) | Documented (unprobed) | — |
| `time` | System | “PCM functions: System Commands” (p. 1-123) | Documented (unprobed) | — |
| `timeInSeconds` | System | “PCM functions: System Commands” (p. 1-123) | Documented (unprobed) | — |
| `wait` | System | “PCM functions: System Commands” (p. 1-123) | Documented (unprobed) | — |

## Protocol and custom printout

| Name | Category | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- |
| `defineProtocol` | Protocol | “PCM functions: Output in printout” (p. 1-129) | Documented (unprobed) | — |
| `getRecHdForFil` | Protocol | “PCM functions: Custom printout” (p. 1-123) | Documented (unprobed) | — |
| `getRecordHead` | Protocol | “PCM functions: Custom printout” (p. 1-123) | Documented (unprobed) | — |
| `getRecordHeadM` | Protocol | “PCM functions: Custom printout” (p. 1-124) | Documented (unprobed) | — |
| `getRecordHeadUnchanged` | Protocol | — | No manual citation found | — |
| `presentationOff` | Protocol | “PCM functions: Custom printout” (p. 1-124) | Documented (unprobed) | — |
| `presentationOn` | Protocol | “PCM functions: Custom printout” (p. 1-124) | Documented (unprobed) | — |
| `setElementsForProtocol` | Protocol | “PCM functions: Custom printout” (p. 1-124) | Documented (unprobed) | — |
| `setProtocolOutput` | Protocol | “PCM functions: Custom printout” (p. 1-124) | Documented (unprobed) | — |
| `setProtocolSetting` | Protocol | “PCM functions: Custom printout” (p. 1-124) | Documented (unprobed) | — |
| `setRecordHead` | Protocol | “PCM functions: Conditions/Loops” (p. 1-125) | Documented (unprobed) | — |
| `setViewsForProtocol` | Protocol | “PCM functions: Conditions/Loops” (p. 1-125) | Documented (unprobed) | — |

## CAD functions

Only `clearCAD` and `loadCADFile` are documented in the manual; the remaining names are build-table presence only.

| Name | Category | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- |
| `clearCAD` | CAD | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-84) | Documented (unprobed) | — |
| `deleteTechnologyPoints` | CAD | — | No manual citation found | — |
| `extractCADPoints` | CAD | — | No manual citation found | — |
| `loadCADFile` | CAD | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-98) | Documented (unprobed) | — |
| `moveCADModel` | CAD | — | No manual citation found | — |
| `reflectCADModel` | CAD | — | No manual citation found | — |
| `reorderBanner` | CAD | — | No manual citation found | — |
| `rotateCADModel` | CAD | — | No manual citation found | — |
| `saveView` | CAD | — | No manual citation found | — |
| `setArrowLength` | CAD | — | No manual citation found | — |
| `setCoordSysVisible` | CAD | — | No manual citation found | — |
| `setFit` | CAD | — | No manual citation found | — |
| `setShaded` | CAD | “PCM functions: CMM-specific functions and travel commands” (p. 1-109) | Documented (unprobed) | — |
| `setTarget` | CAD | — | No manual citation found | — |
| `setViewDirection` | CAD | — | No manual citation found | — |
| `setWireframe` | CAD | “PCM functions: CMM-specific functions and travel commands” (p. 1-109) | Documented (unprobed) | — |
| `showBanner` | CAD | — | No manual citation found | — |
| `stitchingCAD` | CAD | — | No manual citation found | — |

## Test-plan edit functions

None of these names is documented in the manual.

| Name | Category | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- |
| `addCircularPath` | Test-plan edit | — | No manual citation found | — |
| `computeId` | Test-plan edit | — | No manual citation found | — |
| `deleteCharacteristic` | Test-plan edit | — | No manual citation found | — |
| `deleteFeature` | Test-plan edit | — | No manual citation found | — |
| `deleteTechnology` | Test-plan edit | — | No manual citation found | — |
| `getFeatureElement` | Test-plan edit | — | No manual citation found | — |
| `getTechnology` | Test-plan edit | — | No manual citation found | — |
| `getTechnologySegment` | Test-plan edit | — | No manual citation found | — |
| `renameFeature` | Test-plan edit | — | No manual citation found | — |
| `setGeometryToCircle` | Test-plan edit | — | No manual citation found | — |
| `setGeometryToCone` | Test-plan edit | — | No manual citation found | — |
| `setGeometryToCylinder` | Test-plan edit | — | No manual citation found | — |
| `setNumberOfPoints` | Test-plan edit | — | No manual citation found | — |
| `setStep` | Test-plan edit | — | No manual citation found | — |

## Service functions

None of these names is documented in the manual.

| Name | Category | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- |
| `serviceCoeffizient` | Service | — | No manual citation found | — |
| `serviceEnd` | Service | — | No manual citation found | — |
| `serviceEndTemperatureProtElement` | Service | — | No manual citation found | — |
| `serviceEndTemperatureProtocol` | Service | — | No manual citation found | — |
| `serviceHeader` | Service | — | No manual citation found | — |
| `serviceSingleMeasurement` | Service | — | No manual citation found | — |
| `serviceStartTemperatureProtElement` | Service | — | No manual citation found | — |
| `serviceStartTemperatureProtocol` | Service | — | No manual citation found | — |
| `serviceTemperaturelement` | Service | — | No manual citation found | — |

## Private functions

None of these names is documented in the manual.

| Name | Category | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- |
| `setOpticalOffset` | Private | — | No manual citation found | — |
| `setProbeOffset` | Private | — | No manual citation found | — |

## Internal functions

The build groups these names in an internal table. Most are undocumented; `bitAnd`, `bitOr`, and `bitXor` are the exceptions documented under “Bit operations” (p. 1-63).

| Name | Category | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- |
| `activateProtocolling` | Internal | — | No manual citation found | — |
| `activateRTsquareCaaCorr` | Internal | — | No manual citation found | — |
| `activateTracing` | Internal | — | No manual citation found | — |
| `alignBSWithRt` | Internal | — | No manual citation found | — |
| `bitAnd` | Bit operations | “Bit operations” (p. 1-63) | Observed — 2026-12-08 coupon | Documented under “Bit operations” (p. 1-63) although the build lists it among its internal functions. |
| `bitOr` | Bit operations | “Bit operations” (p. 1-63) | Observed — 2026-12-08 coupon | Documented under “Bit operations” (p. 1-63) although the build lists it among its internal functions; the manual’s example spells it “bitOR”. |
| `bitXor` | Bit operations | “Bit operations” (p. 1-63) | Observed — 2026-12-08 coupon | Documented under “Bit operations” (p. 1-63) although the build lists it among its internal functions. |
| `calculateCharacteristicList` | Internal | — | No manual citation found | — |
| `changeStylusNo` | Internal | — | No manual citation found | — |
| `changeStylusSystem` | Internal | — | No manual citation found | — |
| `checkTimes` | Internal | — | No manual citation found | — |
| `closeAllPlotts` | Internal | — | No manual citation found | — |
| `cmmInquire` | Internal | — | No manual citation found | — |
| `cmmosCommand` | Internal | — | No manual citation found | — |
| `deactivateRTsquareCaaCorr` | Internal | — | No manual citation found | — |
| `defineFunction` | Internal | — | No manual citation found | — |
| `deleteSTLPoints` | Internal | — | No manual citation found | — |
| `displayGrafics` | Internal | — | No manual citation found | — |
| `displayGraficsWhileSelections` | Internal | — | No manual citation found | — |
| `executeCode` | Internal | — | No manual citation found | — |
| `executeFunctionAtProbing` | Internal | — | No manual citation found | — |
| `executeFunctionBeforeProbing` | Internal | — | No manual citation found | — |
| `executeWS` | Internal | — | No manual citation found | — |
| `getActualCurveMaxSegDev` | Internal | — | No manual citation found | — |
| `getActualCurveMinSegDev` | Internal | — | No manual citation found | — |
| `getCheckNumber` | Internal | — | No manual citation found | — |
| `getComment` | Internal | — | No manual citation found | — |
| `getRackPorts` | Internal | — | No manual citation found | — |
| `getRotosID` | Internal | — | No manual citation found | — |
| `getSensProperty` | Internal | — | No manual citation found | — |
| `halt` | Internal | — | No manual citation found | — |
| `importResultFile` | Internal | — | No manual citation found | — |
| `inquire` | Internal | “PCM functions: Input and output” (p. 1-67) | Documented (unprobed) | — |
| `isRTsquareCaaCorrLoaded` | Internal | — | No manual citation found | — |
| `phillipsCL` | Internal | — | No manual citation found | — |
| `phillipsCR` | Internal | — | No manual citation found | — |
| `positionBS` | Internal | — | No manual citation found | — |
| `readProtHeadPara` | Internal | — | No manual citation found | — |
| `readSTLFile` | Internal | — | No manual citation found | — |
| `recall` | Internal | — | No manual citation found | — |
| `ret` | Internal | — | No manual citation found | — |
| `return` | Internal | — | No manual citation found | The manual’s “return mode” phrase (p. 1-77, under `selectFileDialog`) is unrelated; this name is never documented. |
| `rotateAbsolute` | Internal | — | No manual citation found | — |
| `rotateReference` | Internal | — | No manual citation found | — |
| `rotateWithDriveFree` | Internal | — | No manual citation found | — |
| `rtIsActive` | Internal | — | No manual citation found | — |
| `rtPositionOffset` | Internal | “PCM functions: CMM-specific functions and travel commands” (p. 1-117) | Documented (unprobed) | — |
| `sdoInfo` | Internal | — | No manual citation found | — |
| `setBaseSystem` | Internal | — | No manual citation found | — |
| `setGroupRecordHead` | Internal | — | No manual citation found | — |
| `setLineProfileDefault` | Internal | — | No manual citation found | — |
| `setLineProfileDevBased` | Internal | — | No manual citation found | — |
| `setLineProfileTolBased` | Internal | — | No manual citation found | — |
| `setNewGeoStatToActualProbe` | Internal | — | No manual citation found | — |
| `setNewRadiusToActualProbe` | Internal | — | No manual citation found | — |
| `setRecordHeadForGroup` | Internal | — | No manual citation found | — |
| `setRotation` | Internal | — | No manual citation found | — |
| `setSensProperty` | Internal | — | No manual citation found | — |
| `settingGet` | Internal | — | No manual citation found | — |
| `settingPut` | Internal | — | No manual citation found | — |
| `squareRtCor` | Internal | — | No manual citation found | — |
| `switchToDeviation` | Internal | — | No manual citation found | — |
| `transformActualsToBaseSystem` | Internal | — | No manual citation found | — |
| `translate` | Internal | — | No manual citation found | — |
| `unzipFile` | Internal | — | No manual citation found | — |
| `viewElements` | Internal | — | No manual citation found | — |
| `writeNominalCurve` | Internal | — | No manual citation found | — |
| `zipDir` | Internal | — | No manual citation found | — |

## Control-flow keywords

| Name | Category | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- |
| `for_next` | Control flow | “PCM functions: Conditions/Loops” (p. 1-125) | Observed — 2026-12-08 coupon | — |
| `if_else_endif` | Control flow | “PCM functions: Conditions/Loops” (p. 1-126) | Documented (unprobed) | — |
| `if_endif` | Control flow | “PCM functions: Conditions/Loops” (p. 1-126) | Documented (unprobed) | — |
| `repeat_until` | Control flow | “PCM functions: Conditions/Loops” (p. 1-127) | Documented (unprobed) | — |
| `selectCase_endSelect` | Control flow | “PCM functions: Conditions/Loops” (pp. 1-128–1-129) | Documented (unprobed) | — |

## DMIS preprocessor tables

These four names appear only in the DMIS preprocessor’s own function tables, not in the main function tables. `sqared` is a misspelled duplicate of `squared`.

| Name | Category | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- |
| `error` | DMIS preprocessor | — | No manual citation found | — |
| `P1` | DMIS preprocessor | — | No manual citation found | The manual’s examples use P1 as an ordinary parameter name (e.g. p. 1-68); it is not documented as a function. |
| `setProbe` | DMIS preprocessor | — | No manual citation found | — |
| `sqared` | DMIS preprocessor | — | No manual citation found | Misspelled duplicate of `squared`; found only in the DMIS preprocessor’s tables. |

## Logical operators without function-table rows

| Name | Category | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- |
| `and` | Logical operator | “Logical operators” (pp. 1-62–1-63) | Documented (unprobed) | No row in the build’s function tables. |
| `or` | Logical operator | “Logical operators” (pp. 1-62–1-63) | Documented (unprobed) | No row in the build’s function tables. |
