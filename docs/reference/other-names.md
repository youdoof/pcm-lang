# Names without a page

The PCM names that ZEISS CALYPSO 2021 recognizes and that have no [function file](functions/): functions that nobody has written up yet and the manual does not document, DMIS names, word operators, and block names.

- **Description** says in one sentence what the name does. A dash means that nothing is recorded here. The [keywords page](keywords.md) describes the word operators and the words that the block names are made of.
- **Evidence status** is an [evidence label](README.md#evidence-labels), and describes the name alone. **Observed in CALYPSO** means that the name ran in CALYPSO 2021. Its notes link to the record. **Not tested** means that the manual does not document the name and that no run has exercised it.
- **Callable** is `no` when no call reaches the name, and `DMIS preprocessor only` when only the DMIS preprocessor has it. A dash means that nothing recorded here speaks against a call.
- **Notes** say what else is known.

A table without one of these columns says the same for every row: Not tested as the evidence status, and a dash in the other two.

## Undocumented functions

| Name | Description | Evidence status | Callable | Notes |
| --- | --- | --- | --- | --- |
| `activateProtocolling` | — | Not tested | — | — |
| `activateRTsquareCaaCorr` | — | Not tested | — | — |
| `activateTracing` | — | Not tested | — | — |
| `addCircularPath` | — | Not tested | — | — |
| `addToFileUtf8` | — | Not tested | — | — |
| `alignBSWithRt` | — | Not tested | — | — |
| `calculateCharacteristicList` | — | Not tested | — | — |
| `calculateRotosAngles` | — | Not tested | — | — |
| `checkTimes` | — | Not tested | — | — |
| `closeAllPlotts` | — | Not tested | — | — |
| `cmmInquire` | — | Not tested | — | — |
| `computeId` | — | Not tested | — | — |
| `deactivateRTsquareCaaCorr` | — | Not tested | — | — |
| `defineCFAttribute` | — | Not tested | no | — |
| `defineFunction` | — | Not tested | — | — |
| `deleteCharacteristic` | — | Not tested | — | — |
| `deleteFeature` | — | Not tested | — | — |
| `deleteSTLPoints` | — | Not tested | — | — |
| `deleteTechnology` | — | Not tested | — | — |
| `deleteTechnologyPoints` | — | Not tested | — | — |
| `displayGrafics` | — | Not tested | — | — |
| `displayGraficsWhileSelections` | — | Not tested | — | — |
| `executeFunctionAtProbing` | — | Not tested | — | — |
| `executeFunctionBeforeProbing` | — | Not tested | — | — |
| `exportFrequencyParameters` | — | Not tested | — | — |
| `extractCADPoints` | — | Not tested | — | — |
| `getActualCurveMaxSegDev` | — | Not tested | — | — |
| `getActualCurveMinSegDev` | — | Not tested | — | — |
| `getActualCurvePoint` | Returns 9999 when the given feature name does not exist. | Observed in CALYPSO | — | **Observed in CALYPSO:** The call ran without the `Function: … not defined` dialog and gave `9999` ([record](../evidence/functions/getActual.md#getactualcurvepoint-with-a-name-that-is-not-in-the-plan)). What the function returns for an existing feature is not known. |
| `getActualProfilePointCoord` | — | Not tested | — | — |
| `getActualProfilePointDev` | — | Not tested | — | — |
| `getCFNames` | — | Not tested | — | — |
| `getCheckNumber` | — | Not tested | — | — |
| `getComment` | — | Not tested | — | — |
| `getFeatureElement` | — | Not tested | — | — |
| `getGroupNames` | — | Not tested | — | — |
| `getRecordHeadUnchanged` | — | Not tested | — | — |
| `getRotosAngles` | — | Not tested | — | — |
| `getRotosID` | — | Not tested | — | — |
| `getSensProperty` | — | Not tested | — | — |
| `getTechnology` | — | Not tested | — | — |
| `getTechnologySegment` | — | Not tested | — | — |
| `halt` | — | Not tested | — | — |
| `importResultFile` | — | Not tested | — | — |
| `isRTsquareCaaCorrLoaded` | — | Not tested | — | — |
| `minimumLengthOfNumber` | — | Not tested | — | — |
| `moveCADModel` | — | Not tested | — | — |
| `phillipsCL` | — | Not tested | — | — |
| `phillipsCR` | — | Not tested | — | — |
| `positionBS` | — | Not tested | — | — |
| `readProtHeadPara` | — | Not tested | — | — |
| `readSTLFile` | — | Not tested | — | — |
| `recall` | — | Not tested | — | — |
| `reflectCADModel` | — | Not tested | — | — |
| `renameFeature` | — | Not tested | — | — |
| `reorderBanner` | — | Not tested | — | — |
| `ret` | — | Not tested | — | — |
| `return` | — | Not tested | — | The manual’s “return mode” phrase (p. 1-77, under `selectFileDialog`) is unrelated; this name is never documented. |
| `rotateCADModel` | — | Not tested | — | — |
| `rtIsActive` | — | Not tested | — | — |
| `saveView` | — | Not tested | — | — |
| `sdoInfo` | — | Not tested | — | — |
| `serviceCoeffizient` | — | Not tested | — | — |
| `serviceEnd` | — | Not tested | — | — |
| `serviceEndTemperatureProtElement` | — | Not tested | — | — |
| `serviceEndTemperatureProtocol` | — | Not tested | — | — |
| `serviceHeader` | — | Not tested | — | — |
| `serviceSingleMeasurement` | — | Not tested | — | — |
| `serviceStartTemperatureProtElement` | — | Not tested | — | — |
| `serviceStartTemperatureProtocol` | — | Not tested | — | — |
| `serviceTemperaturelement` | — | Not tested | — | — |
| `setArrowLength` | — | Not tested | — | — |
| `setBaseSystem` | — | Not tested | — | — |
| `setCurveJump` | — | Not tested | — | — |
| `setGeometryToCircle` | — | Not tested | — | — |
| `setGeometryToCone` | — | Not tested | — | — |
| `setGeometryToCylinder` | — | Not tested | — | — |
| `setGroupRecordHead` | — | Not tested | — | — |
| `setLineProfileDefault` | — | Not tested | — | — |
| `setLineProfileDevBased` | — | Not tested | — | — |
| `setLineProfileTolBased` | — | Not tested | — | — |
| `setLineScanGlobalSetting` | — | Not tested | — | — |
| `setNumberOfPoints` | — | Not tested | — | — |
| `setOpticalOffset` | — | Not tested | — | — |
| `setProbeOffset` | — | Not tested | — | — |
| `setRecordHeadForGroup` | — | Not tested | — | — |
| `setRotation` | — | Not tested | — | — |
| `setRotosAngles` | — | Not tested | — | — |
| `setSensProperty` | — | Not tested | — | — |
| `setStep` | — | Not tested | — | — |
| `setTarget` | — | Not tested | — | — |
| `setViewDirection` | — | Not tested | — | — |
| `settingGet` | — | Not tested | — | — |
| `settingPut` | — | Not tested | — | — |
| `showBanner` | — | Not tested | — | — |
| `squareRtCor` | — | Not tested | — | — |
| `stitchingCAD` | — | Not tested | — | — |
| `switchToDeviation` | — | Not tested | — | — |
| `transformActualsToBaseSystem` | — | Not tested | — | — |
| `translate` | — | Not tested | — | — |
| `viewElements` | — | Not tested | — | — |
| `writeNominalCurve` | — | Not tested | — | — |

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
| `sqared` | DMIS preprocessor only | **Not verified:** The name may be a misspelling of `squared`. |

## Word operators

| Name | Evidence status | Callable | Notes |
| --- | --- | --- | --- |
| `and` | Observed in CALYPSO | no | **Observed in CALYPSO:** `true or false and false` stored `false` ([record](../evidence/core-syntax.md#which-operator-goes-first)), and `true and 5` stored `5` ([record](../evidence/core-syntax.md#and-and-or-with-numbers)). |
| `not` | Observed in CALYPSO | — | The manual lists it as a logical operator (p. 1-63). **Observed in CALYPSO:** `(not false)` gave `true` ([record](../evidence/core-syntax.md#spaces-that-change-the-result)). |
| `or` | Observed in CALYPSO | no | **Observed in CALYPSO:** `true or false and false` stored `false` ([record](../evidence/core-syntax.md#which-operator-goes-first)), and `5 or 3` stored `7` ([record](../evidence/core-syntax.md#and-and-or-with-numbers)). |

## Block names

| Name | Evidence status | Notes |
| --- | --- | --- |
| `for_next` | Observed in CALYPSO | [Record](../evidence/control-flow.md#the-end-value-is-read-once) |
| `if_else_endif` | Observed in CALYPSO | [Record](../evidence/control-flow.md#an-until-condition-that-is-not-a-boolean) |
| `if_endif` | Observed in CALYPSO | [Record](../evidence/control-flow.md#a-jump-back-to-a-label-outside-any-block) |
| `repeat_until` | Observed in CALYPSO | [Record](../evidence/control-flow.md#for-repeat-and-selectcase-in-capitals) |
| `selectCase_endSelect` | Observed in CALYPSO | [Record](../evidence/core-syntax.md#spaces-that-change-the-result) |
