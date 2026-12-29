# Names without a page

The PCM names that ZEISS CALYPSO 2021 recognizes and that have no [function file](functions/): functions the manual does not document, DMIS names, word operators, and block names. The names come from the 2021 build’s function tables, unless a note says otherwise.

- **Group** is one of the [function groups](function-groups.md).
- **Description** says in one sentence what the name does. A dash means that nothing is recorded here. The [keywords page](keywords.md) describes the word operators and the words that the block names are made of.
- **Evidence status** is an [evidence label](README.md#evidence-labels), and describes the name alone. **Observed in CALYPSO** means that the name ran on an installed CALYPSO 2021 build, with **Compute** on an idle scratch plan: in the combined [test coupon](../../GLOSSARY.md) run of 2026-12-08, unless its notes name another run. A dash means that the manual does not document the name and that no run has exercised it.
- **Callable** is `no` when no call reaches the name, and `DMIS preprocessor only` when only the DMIS preprocessor has it. A dash means that nothing recorded here speaks against a call.
- **Notes** say what else is known. “The build …” states what the 2021 build’s function tables hold, and nothing about behavior. “This page …” marks this page’s own reading, which no run has checked.

A table without one of these columns would have a dash there in every row.

## Undocumented functions

| Name | Group | Description | Evidence status | Callable | Notes |
| --- | --- | --- | --- | --- | --- |
| `convert` | Mathematical Functions | — | — | — | — |
| `addToFileUtf8` | File Handling | — | — | — | — |
| `exportFrequencyParameters` | File Handling | — | — | — | — |
| `defineCFAttribute` | Measurement Functions | — | — | no | The build has it only in a flat CMM-relevance table, outside the category tables. |
| `getActualCurvePoint` | Measurement Functions | Returns 9999 when the given feature name does not exist. | Observed in CALYPSO | — | The build has no function-table row for it. Exercised by coupon bundle 1 (build 7.2.20, 2026-12-17). **Observed in CALYPSO:** the call ran without the `Function: … not defined` dialog. The description comes from that run too: the call named a feature that does not exist, warned that a parameter is not defined, and returned `9999`. What the function returns for an existing feature is not known. |
| `getActualProfilePointCoord` | Measurement Functions | — | — | — | — |
| `getActualProfilePointDev` | Measurement Functions | — | — | — | — |
| `getCFNames` | Measurement Functions | — | — | — | — |
| `getGroupNames` | Measurement Functions | — | — | — | — |
| `setCurveJump` | Measurement Functions | — | — | — | — |
| `setLineScanGlobalSetting` | Measurement Functions | — | — | — | — |
| `calculateRotosAngles` | CMM Access | — | — | — | — |
| `getRotosAngles` | CMM Access | — | — | — | — |
| `setRotosAngles` | CMM Access | — | — | — | — |
| `minimumLengthOfNumber` | System Access | — | — | — | — |
| `getRecordHeadUnchanged` | Protocol Access | — | — | — | — |
| `deleteTechnologyPoints` | CAD | — | — | — | — |
| `extractCADPoints` | CAD | — | — | — | — |
| `moveCADModel` | CAD | — | — | — | — |
| `reflectCADModel` | CAD | — | — | — | — |
| `reorderBanner` | CAD | — | — | — | — |
| `rotateCADModel` | CAD | — | — | — | — |
| `saveView` | CAD | — | — | — | — |
| `setArrowLength` | CAD | — | — | — | — |
| `setCoordSysVisible` | CAD | — | — | — | — |
| `setFit` | CAD | — | — | — | — |
| `setTarget` | CAD | — | — | — | — |
| `setViewDirection` | CAD | — | — | — | — |
| `showBanner` | CAD | — | — | — | — |
| `stitchingCAD` | CAD | — | — | — | — |
| `addCircularPath` | Edit | — | — | — | — |
| `computeId` | Edit | — | — | — | — |
| `deleteCharacteristic` | Edit | — | — | — | — |
| `deleteFeature` | Edit | — | — | — | — |
| `deleteTechnology` | Edit | — | — | — | — |
| `getFeatureElement` | Edit | — | — | — | — |
| `getTechnology` | Edit | — | — | — | — |
| `getTechnologySegment` | Edit | — | — | — | — |
| `renameFeature` | Edit | — | — | — | — |
| `setGeometryToCircle` | Edit | — | — | — | — |
| `setGeometryToCone` | Edit | — | — | — | — |
| `setGeometryToCylinder` | Edit | — | — | — | — |
| `setNumberOfPoints` | Edit | — | — | — | — |
| `setStep` | Edit | — | — | — | — |
| `serviceCoeffizient` | Service | — | — | — | — |
| `serviceEnd` | Service | — | — | — | — |
| `serviceEndTemperatureProtElement` | Service | — | — | — | — |
| `serviceEndTemperatureProtocol` | Service | — | — | — | — |
| `serviceHeader` | Service | — | — | — | — |
| `serviceSingleMeasurement` | Service | — | — | — | — |
| `serviceStartTemperatureProtElement` | Service | — | — | — | — |
| `serviceStartTemperatureProtocol` | Service | — | — | — | — |
| `serviceTemperaturelement` | Service | — | — | — | — |
| `setOpticalOffset` | Private | — | — | — | — |
| `setProbeOffset` | Private | — | — | — | — |
| `activateProtocolling` | Internal | — | — | — | — |
| `activateRTsquareCaaCorr` | Internal | — | — | — | — |
| `activateTracing` | Internal | — | — | — | — |
| `alignBSWithRt` | Internal | — | — | — | — |
| `calculateCharacteristicList` | Internal | — | — | — | — |
| `changeStylusNo` | Internal | — | — | — | — |
| `changeStylusSystem` | Internal | — | — | — | — |
| `checkTimes` | Internal | — | — | — | — |
| `closeAllPlotts` | Internal | — | — | — | — |
| `cmmInquire` | Internal | — | — | — | — |
| `cmmosCommand` | Internal | — | — | — | — |
| `deactivateRTsquareCaaCorr` | Internal | — | — | — | — |
| `defineFunction` | Internal | — | — | — | — |
| `deleteSTLPoints` | Internal | — | — | — | — |
| `displayGrafics` | Internal | — | — | — | — |
| `displayGraficsWhileSelections` | Internal | — | — | — | — |
| `executeCode` | Internal | — | — | — | — |
| `executeFunctionAtProbing` | Internal | — | — | — | — |
| `executeFunctionBeforeProbing` | Internal | — | — | — | — |
| `executeWS` | Internal | — | — | — | — |
| `getActualCurveMaxSegDev` | Internal | — | — | — | — |
| `getActualCurveMinSegDev` | Internal | — | — | — | — |
| `getCheckNumber` | Internal | — | — | — | — |
| `getComment` | Internal | — | — | — | — |
| `getRackPorts` | Internal | — | — | — | — |
| `getRotosID` | Internal | — | — | — | — |
| `getSensProperty` | Internal | — | — | — | — |
| `halt` | Internal | — | — | — | — |
| `importResultFile` | Internal | — | — | — | — |
| `isRTsquareCaaCorrLoaded` | Internal | — | — | — | — |
| `phillipsCL` | Internal | — | — | — | — |
| `phillipsCR` | Internal | — | — | — | — |
| `positionBS` | Internal | — | — | — | — |
| `readProtHeadPara` | Internal | — | — | — | — |
| `readSTLFile` | Internal | — | — | — | — |
| `recall` | Internal | — | — | — | — |
| `ret` | Internal | — | — | — | — |
| `return` | Internal | — | — | — | The manual’s “return mode” phrase (p. 1-77, under `selectFileDialog`) is unrelated; this name is never documented. |
| `rotateAbsolute` | Internal | — | — | — | — |
| `rotateReference` | Internal | — | — | — | — |
| `rotateWithDriveFree` | Internal | — | — | — | — |
| `rtIsActive` | Internal | — | — | — | — |
| `sdoInfo` | Internal | — | — | — | — |
| `setBaseSystem` | Internal | — | — | — | — |
| `setGroupRecordHead` | Internal | — | — | — | — |
| `setLineProfileDefault` | Internal | — | — | — | — |
| `setLineProfileDevBased` | Internal | — | — | — | — |
| `setLineProfileTolBased` | Internal | — | — | — | — |
| `setNewGeoStatToActualProbe` | Internal | — | — | — | — |
| `setNewRadiusToActualProbe` | Internal | — | — | — | — |
| `setRecordHeadForGroup` | Internal | — | — | — | — |
| `setRotation` | Internal | — | — | — | — |
| `setSensProperty` | Internal | — | — | — | — |
| `settingGet` | Internal | — | — | — | — |
| `settingPut` | Internal | — | — | — | — |
| `squareRtCor` | Internal | — | — | — | — |
| `switchToDeviation` | Internal | — | — | — | — |
| `transformActualsToBaseSystem` | Internal | — | — | — | — |
| `translate` | Internal | — | — | — | — |
| `unzipFile` | Internal | — | — | — | — |
| `viewElements` | Internal | — | — | — | — |
| `writeNominalCurve` | Internal | — | — | — | — |
| `zipDir` | Internal | — | — | — | — |

## DMIS names

| Name | Group | Callable | Notes |
| --- | --- | --- | --- |
| `DMIS` | DMIS | — | — |
| `dmisoutput` | DMIS | — | — |
| `goHome` | DMIS | — | — |
| `inquireTextDMIS` | DMIS | — | — |
| `error` | DMIS Preprocessor | DMIS preprocessor only | — |
| `P1` | DMIS Preprocessor | DMIS preprocessor only | The manual’s examples use P1 as an ordinary parameter name (e.g. p. 1-68); it is not documented as a function. |
| `setProbe` | DMIS Preprocessor | DMIS preprocessor only | — |
| `sqared` | DMIS Preprocessor | DMIS preprocessor only | The build has it only in the DMIS preprocessor’s tables. This page reads it as a misspelled duplicate of `squared`. |

## Word operators

| Name | Group | Evidence status | Callable | Notes |
| --- | --- | --- | --- | --- |
| `and` | Operators | Observed in CALYPSO | no | The build has no function-table row for it. Exercised by coupon bundle 2 (build 7.2.20, 2026-12-17). **Observed in CALYPSO:** `true or false and false` stored `false`, and `true and 5` stored `5`; see [Operator precedence](core-syntax.md#operator-precedence-and-parentheses). |
| `not` | Operators | Observed in CALYPSO | — | The manual lists it as a logical operator (p. 1-63). The build’s math table lists it among its functions. |
| `or` | Operators | Observed in CALYPSO | no | The build has no function-table row for it. Exercised by coupon bundle 2 (build 7.2.20, 2026-12-17). **Observed in CALYPSO:** `true or false and false` stored `false`, and `5 or 3` stored `7`; see [Operator precedence](core-syntax.md#operator-precedence-and-parentheses). |

## Block names

| Name | Group | Evidence status | Notes |
| --- | --- | --- | --- |
| `for_next` | Conditions / Loops | Observed in CALYPSO | — |
| `if_else_endif` | Conditions / Loops | Observed in CALYPSO | Exercised by coupon bundle 1 (build 7.2.20, 2026-12-17). |
| `if_endif` | Conditions / Loops | Observed in CALYPSO | Exercised by coupon bundle 2 (build 7.2.20, 2026-12-17). |
| `repeat_until` | Conditions / Loops | Observed in CALYPSO | Exercised by coupon bundle 1 (build 7.2.20, 2026-12-17). |
| `selectCase_endSelect` | Conditions / Loops | Observed in CALYPSO | Exercised by coupon bundle 1 (build 7.2.20, 2026-12-17). |
