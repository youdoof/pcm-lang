# Names without a page

The PCM names that ZEISS CALYPSO 2021 recognizes and that have no [function file](functions/): functions that nobody has written up yet and the manual does not document, DMIS names, word operators, and block names. The names come from the 2021 build’s function tables, unless a note says otherwise.

- **Description** says in one sentence what the name does. A dash means that nothing is recorded here. The [keywords page](keywords.md) describes the word operators and the words that the block names are made of.
- **Evidence status** is an [evidence label](README.md#evidence-labels), and describes the name alone. **Observed in CALYPSO** means that the name ran on an installed CALYPSO 2021 build, with **Compute** on an idle scratch plan: in the combined [test coupon](../../GLOSSARY.md) run of 2026-12-08, unless its notes name another run. A dash means that the manual does not document the name and that no run has exercised it.
- **Callable** is `no` when no call reaches the name, and `DMIS preprocessor only` when only the DMIS preprocessor has it. A dash means that nothing recorded here speaks against a call.
- **Notes** say what else is known. “The build …” states what the 2021 build’s function tables hold, and nothing about behavior. “This page …” marks this page’s own reading, which no run has checked.

A table without one of these columns would have a dash there in every row.

## Undocumented functions

| Name | Description | Evidence status | Callable | Notes |
| --- | --- | --- | --- | --- |
| `activateProtocolling` | — | — | — | — |
| `activateRTsquareCaaCorr` | — | — | — | — |
| `activateTracing` | — | — | — | — |
| `addCircularPath` | — | — | — | — |
| `addToFileUtf8` | — | — | — | — |
| `alignBSWithRt` | — | — | — | — |
| `calculateCharacteristicList` | — | — | — | — |
| `calculateRotosAngles` | — | — | — | — |
| `checkTimes` | — | — | — | — |
| `closeAllPlotts` | — | — | — | — |
| `cmmInquire` | — | — | — | — |
| `computeId` | — | — | — | — |
| `deactivateRTsquareCaaCorr` | — | — | — | — |
| `defineCFAttribute` | — | — | no | The build has it only in a flat CMM-relevance table, outside the category tables. |
| `defineFunction` | — | — | — | — |
| `deleteCharacteristic` | — | — | — | — |
| `deleteFeature` | — | — | — | — |
| `deleteSTLPoints` | — | — | — | — |
| `deleteTechnology` | — | — | — | — |
| `deleteTechnologyPoints` | — | — | — | — |
| `displayGrafics` | — | — | — | — |
| `displayGraficsWhileSelections` | — | — | — | — |
| `executeFunctionAtProbing` | — | — | — | — |
| `executeFunctionBeforeProbing` | — | — | — | — |
| `exportFrequencyParameters` | — | — | — | — |
| `extractCADPoints` | — | — | — | — |
| `getActualCurveMaxSegDev` | — | — | — | — |
| `getActualCurveMinSegDev` | — | — | — | — |
| `getActualCurvePoint` | Returns 9999 when the given feature name does not exist. | Observed in CALYPSO | — | The build has no function-table row for it. Exercised by coupon bundle 1 (build 7.2.20, 2026-12-17). **Observed in CALYPSO:** the call ran without the `Function: … not defined` dialog. The description comes from that run too: the call named a feature that does not exist, warned that a parameter is not defined, and returned `9999`. What the function returns for an existing feature is not known. |
| `getActualProfilePointCoord` | — | — | — | — |
| `getActualProfilePointDev` | — | — | — | — |
| `getCFNames` | — | — | — | — |
| `getCheckNumber` | — | — | — | — |
| `getComment` | — | — | — | — |
| `getFeatureElement` | — | — | — | — |
| `getGroupNames` | — | — | — | — |
| `getRecordHeadUnchanged` | — | — | — | — |
| `getRotosAngles` | — | — | — | — |
| `getRotosID` | — | — | — | — |
| `getSensProperty` | — | — | — | — |
| `getTechnology` | — | — | — | — |
| `getTechnologySegment` | — | — | — | — |
| `halt` | — | — | — | — |
| `importResultFile` | — | — | — | — |
| `isRTsquareCaaCorrLoaded` | — | — | — | — |
| `minimumLengthOfNumber` | — | — | — | — |
| `moveCADModel` | — | — | — | — |
| `phillipsCL` | — | — | — | — |
| `phillipsCR` | — | — | — | — |
| `positionBS` | — | — | — | — |
| `readProtHeadPara` | — | — | — | — |
| `readSTLFile` | — | — | — | — |
| `recall` | — | — | — | — |
| `reflectCADModel` | — | — | — | — |
| `renameFeature` | — | — | — | — |
| `reorderBanner` | — | — | — | — |
| `ret` | — | — | — | — |
| `return` | — | — | — | The manual’s “return mode” phrase (p. 1-77, under `selectFileDialog`) is unrelated; this name is never documented. |
| `rotateCADModel` | — | — | — | — |
| `rtIsActive` | — | — | — | — |
| `saveView` | — | — | — | — |
| `sdoInfo` | — | — | — | — |
| `serviceCoeffizient` | — | — | — | — |
| `serviceEnd` | — | — | — | — |
| `serviceEndTemperatureProtElement` | — | — | — | — |
| `serviceEndTemperatureProtocol` | — | — | — | — |
| `serviceHeader` | — | — | — | — |
| `serviceSingleMeasurement` | — | — | — | — |
| `serviceStartTemperatureProtElement` | — | — | — | — |
| `serviceStartTemperatureProtocol` | — | — | — | — |
| `serviceTemperaturelement` | — | — | — | — |
| `setArrowLength` | — | — | — | — |
| `setBaseSystem` | — | — | — | — |
| `setCurveJump` | — | — | — | — |
| `setGeometryToCircle` | — | — | — | — |
| `setGeometryToCone` | — | — | — | — |
| `setGeometryToCylinder` | — | — | — | — |
| `setGroupRecordHead` | — | — | — | — |
| `setLineProfileDefault` | — | — | — | — |
| `setLineProfileDevBased` | — | — | — | — |
| `setLineProfileTolBased` | — | — | — | — |
| `setLineScanGlobalSetting` | — | — | — | — |
| `setNumberOfPoints` | — | — | — | — |
| `setOpticalOffset` | — | — | — | — |
| `setProbeOffset` | — | — | — | — |
| `setRecordHeadForGroup` | — | — | — | — |
| `setRotation` | — | — | — | — |
| `setRotosAngles` | — | — | — | — |
| `setSensProperty` | — | — | — | — |
| `setStep` | — | — | — | — |
| `setTarget` | — | — | — | — |
| `setViewDirection` | — | — | — | — |
| `settingGet` | — | — | — | — |
| `settingPut` | — | — | — | — |
| `showBanner` | — | — | — | — |
| `squareRtCor` | — | — | — | — |
| `stitchingCAD` | — | — | — | — |
| `switchToDeviation` | — | — | — | — |
| `transformActualsToBaseSystem` | — | — | — | — |
| `translate` | — | — | — | — |
| `viewElements` | — | — | — | — |
| `writeNominalCurve` | — | — | — | — |

## DMIS names

| Name | Callable | Notes |
| --- | --- | --- |
| `DMIS` | — | — |
| `dmisoutput` | — | — |
| `goHome` | — | — |
| `inquireTextDMIS` | — | — |
| `error` | DMIS preprocessor only | — |
| `P1` | DMIS preprocessor only | The manual’s examples use P1 as an ordinary parameter name (e.g. p. 1-68); it is not documented as a function. |
| `setProbe` | DMIS preprocessor only | — |
| `sqared` | DMIS preprocessor only | The build has it only in the DMIS preprocessor’s tables. This page reads it as a misspelled duplicate of `squared`. |

## Word operators

| Name | Evidence status | Callable | Notes |
| --- | --- | --- | --- |
| `and` | Observed in CALYPSO | no | The build has no function-table row for it. Exercised by coupon bundle 2 (build 7.2.20, 2026-12-17). **Observed in CALYPSO:** `true or false and false` stored `false`, and `true and 5` stored `5`; see [Operator precedence](core-syntax.md#operator-precedence-and-parentheses). |
| `not` | Observed in CALYPSO | — | The manual lists it as a logical operator (p. 1-63). The build’s math table lists it among its functions. |
| `or` | Observed in CALYPSO | no | The build has no function-table row for it. Exercised by coupon bundle 2 (build 7.2.20, 2026-12-17). **Observed in CALYPSO:** `true or false and false` stored `false`, and `5 or 3` stored `7`; see [Operator precedence](core-syntax.md#operator-precedence-and-parentheses). |

## Block names

| Name | Evidence status | Notes |
| --- | --- | --- |
| `for_next` | Observed in CALYPSO | — |
| `if_else_endif` | Observed in CALYPSO | Exercised by coupon bundle 1 (build 7.2.20, 2026-12-17). |
| `if_endif` | Observed in CALYPSO | Exercised by coupon bundle 2 (build 7.2.20, 2026-12-17). |
| `repeat_until` | Observed in CALYPSO | Exercised by coupon bundle 1 (build 7.2.20, 2026-12-17). |
| `selectCase_endSelect` | Observed in CALYPSO | Exercised by coupon bundle 1 (build 7.2.20, 2026-12-17). |
