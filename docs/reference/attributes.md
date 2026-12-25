# Attributes

An attribute is a named part of a value, written after a dot: `getActual("CheckBore").diameter`, `corner.x`. This page lists every attribute name the CALYPSO 2021 PCM manual gives, and the functions it gives each one for.

**Documented:** write every name exactly as listed. PCM is case-sensitive (“PCM syntax,” p. 1-60).

## How to read the tables

- **Functions** names the [built-in functions](builtins.md) whose result has the attribute. A name with a different meaning for another function has a row for each meaning.
- **Evidence status** uses the [evidence labels](README.md#evidence-labels). Every row is **Documented**: the manual gives the name, and no run on an installed build is recorded here.
- **Manual citation** names the section and printed page of the CALYPSO 2021 PCM manual.
- **Notes** records what the manual leaves unclear. A dash means there is nothing to add.
- **The generator reads this page.** `cmd/catalogen` checks every row and refuses a function that the built-in functions page does not list. It builds the VS Code extension's highlighting grammar and completion data, the Notepad++ language and completion files, and the word table of the Pygments lexer, from the tables, and a Go test fails when those files are out of date. Run `make generate` after editing the page.

A name CALYPSO accepts but the manual does not give as an attribute is not here. Names the manual passes as quoted text are not attributes either, such as `"Radius"` in `getActualCurvePointCoord` (p. 1-91) and `"inTolerance"` in `inspectionToleranceState` (p. 1-97).

## Features, alignments, and bore patterns

**Documented:** the manual prints this table for `getActual` and refers `getNominal` (p. 1-95) and `measure` (p. 1-99) to it. An attribute works only for a feature it fits (p. 1-87).

| Attribute | Functions | Description | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- | --- |
| `a1` | `getActual`, `getNominal`, `measure` | First angle. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-87) | Documented | — |
| `a2` | `getActual`, `getNominal`, `measure` | Second angle. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-87) | Documented | — |
| `angleForDisplay` | `getActual`, `getNominal`, `measure` | Angle. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-87) | Documented | — |
| `angleSegment` | `getActual`, `getNominal`, `measure` | Angle range. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-87) | Documented | — |
| `apexAngle` | `getActual`, `getNominal`, `measure` | Full angle of a cone. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-88) | Documented | — |
| `apexAngleHalf` | `getActual`, `getNominal`, `measure` | Half the angle of a cone. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-88) | Documented | — |
| `boreIsMissing` | `getActual`, `getNominal`, `measure` | True when the bore is missing, false when it exists. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-88) | Documented | — |
| `coordPolAngle` | `getActual`, `getNominal`, `measure` | Polar angle. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-88) | Documented | — |
| `coordPolHeight` | `getActual`, `getNominal`, `measure` | Height in polar coordinates. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-88) | Documented | — |
| `coordPolRadius` | `getActual`, `getNominal`, `measure` | Polar radius. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-88) | Documented | — |
| `Deviation` | `getActual`, `getNominal`, `measure` | Deviation, in the tolerance mode that is set. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-88) | Documented | Printed with a capital. See [the note on capitals](#capital-letters). |
| `diameter` | `getActual`, `getNominal`, `measure` | Diameter. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-88) | Documented | — |
| `diameter2` | `getActual`, `getNominal`, `measure` | Second diameter of an ellipse. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-88) | Documented | — |
| `Distance` | `getActual`, `getNominal`, `measure` | A symmetry point's distance. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-88) | Documented | Printed with a capital. See [the note on capitals](#capital-letters). |
| `elementIsMissing` | `getActual`, `getNominal`, `measure` | True when the feature could not be measured, false when it was measured. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-88) | Documented | — |
| `endAngleUAxis` | `getActual`, `getNominal`, `measure` | Angle of the second touch point, for a circle in a contour best fit. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-88) | Documented | — |
| `endPointA` | `getActual`, `getNominal`, `measure` | Polar angle of the end point. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-88) | Documented | — |
| `endPointH` | `getActual`, `getNominal`, `measure` | Height along Z of the end point, in polar coordinates. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-88) | Documented | — |
| `endPointR` | `getActual`, `getNominal`, `measure` | Polar radius of the end point. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-88) | Documented | — |
| `endPointX` | `getActual`, `getNominal`, `measure` | X value of a 2D line's end point. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-88) | Documented | — |
| `endPointY` | `getActual`, `getNominal`, `measure` | Y value of a 2D line's end point. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-88) | Documented | — |
| `endPointZ` | `getActual`, `getNominal`, `measure` | Z value of a 2D line's end point. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-88) | Documented | — |
| `expansionA` | `getActual`, `getNominal`, `measure` | Length of a rectangle or slot. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-88) | Documented | — |
| `expansionB` | `getActual`, `getNominal`, `measure` | Width of a rectangle or slot. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-88) | Documented | — |
| `focus1A` | `getActual`, `getNominal`, `measure` | Polar angle of the first focal point. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-88) | Documented | — |
| `focus1H` | `getActual`, `getNominal`, `measure` | Height along Z of the first focal point, in polar coordinates. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-88) | Documented | — |
| `focus1R` | `getActual`, `getNominal`, `measure` | Polar radius of the first focal point. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-88) | Documented | — |
| `focus1X` | `getActual`, `getNominal`, `measure` | X value of an ellipse's first focal point. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-88) | Documented | — |
| `focus1Y` | `getActual`, `getNominal`, `measure` | Y value of an ellipse's first focal point. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-88) | Documented | — |
| `focus1Z` | `getActual`, `getNominal`, `measure` | Z value of an ellipse's first focal point. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-88) | Documented | — |
| `focus2A` | `getActual`, `getNominal`, `measure` | Polar angle of the second focal point. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-88) | Documented | — |
| `focus2H` | `getActual`, `getNominal`, `measure` | Height along Z of the second focal point, in polar coordinates. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-88) | Documented | — |
| `focus2R` | `getActual`, `getNominal`, `measure` | Polar radius of the second focal point. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-88) | Documented | — |
| `focus2X` | `getActual`, `getNominal`, `measure` | X value of an ellipse's second focal point. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-89) | Documented | — |
| `focus2Y` | `getActual`, `getNominal`, `measure` | Y value of an ellipse's second focal point. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-89) | Documented | — |
| `focus2Z` | `getActual`, `getNominal`, `measure` | Z value of an ellipse's second focal point. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-89) | Documented | — |
| `form` | `getActual`, `getNominal`, `measure` | Form error. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-89) | Documented | — |
| `gap` | `getActual`, `getNominal`, `measure` | Thickness of the gap between a contour and its fitted circle. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-89) | Documented | — |
| `getCamLift` | `getActual`, `getNominal`, `measure` | Largest lift of a curve or cam. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-89) | Documented | — |
| `getCamLiftAngle` | `getActual`, `getNominal`, `measure` | Polar angle of the largest lift, in the curve's polar alignment. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-89) | Documented | — |
| `getCamLiftAngleAccPnt` | `getActual`, `getNominal`, `measure` | Polar angle of the largest cam lift, counted from the first nominal point in ascending direction. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-89) | Documented | — |
| `getCamLiftIndex` | `getActual`, `getNominal`, `measure` | Number of the nominal point that has the largest curve lift. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-89) | Documented | — |
| `getOffsetKind` | `getActual`, `getNominal`, `measure` | Tolerance offset of the zone shape. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-89) | Documented | The name suggests a kind, but the manual's entry mentions an offset. The entries of `getOffsetKind` and `getOffsetValue` may be swapped. |
| `getOffsetValue` | `getActual`, `getNominal`, `measure` | Zone shape of the curve form. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-89) | Documented | The name suggests an offset value, but the manual's entry does not mention one. The entries of `getOffsetKind` and `getOffsetValue` may be swapped. |
| `inclinationAngle` | `getActual`, `getNominal`, `measure` | Inclination angle. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-89) | Documented | — |
| `len` | `getActual`, `getNominal`, `measure` | Length. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-89) | Documented | The built-in function `len` is a different thing: it counts the characters of a text. |
| `length` | `getActual`, `getNominal`, `measure` | Curve length. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-89) | Documented | — |
| `lowTolAtMaxDev` | `getActual`, `getNominal`, `measure` | Lower tolerance at the curve point with the largest deviation. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-89) | Documented | — |
| `lowTolAtMinDev` | `getActual`, `getNominal`, `measure` | Lower tolerance at the curve point with the smallest deviation. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-89) | Documented | — |
| `materialDetected` | `getActual`, `getNominal`, `measure` | True when material is present, false when it is absent, 9999 after an error. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-89) | Documented | — |
| `maxDev` | `getActual`, `getNominal`, `measure` | Largest deviation. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-89) | Documented | — |
| `mean` | `getActual`, `getNominal`, `measure` | Mean value of the additional feature Point Set. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-89) | Documented | — |
| `midPoint` | `getActual`, `getNominal`, `measure` | Center of a circle or 2D line. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-89) | Documented | — |
| `minDev` | `getActual`, `getNominal`, `measure` | Smallest deviation. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-89) | Documented | — |
| `radius` | `getActual`, `getNominal`, `measure` | Radius. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-89) | Documented | — |
| `radiusD2` | `getActual`, `getNominal`, `measure` | Second radius. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-89) | Documented | — |
| `rotationAngle` | `getActual`, `getNominal`, `measure` | Rotation angle. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-89) | Documented | — |
| `rotX` | `getActual`, `getNominal`, `measure` | Rotation about the X axis. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-89) | Documented | — |
| `rotY` | `getActual`, `getNominal`, `measure` | Rotation about the Y axis. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-89) | Documented | — |
| `rotZ` | `getActual`, `getNominal`, `measure` | Rotation about the Z axis. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-89) | Documented | — |
| `sigma` | `getActual`, `getNominal`, `measure` | Deviation. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-89) | Documented | The manual does not say which deviation. |
| `transX` | `getActual`, `getNominal`, `measure` | Shift along X. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-90) | Documented | — |
| `transY` | `getActual`, `getNominal`, `measure` | Shift along Y. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-90) | Documented | — |
| `transZ` | `getActual`, `getNominal`, `measure` | Shift along Z. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-90) | Documented | — |
| `uppTolAtMaxDev` | `getActual`, `getNominal`, `measure` | Upper tolerance at the curve point with the largest deviation. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-90) | Documented | — |
| `uppTolAtMinDev` | `getActual`, `getNominal`, `measure` | Upper tolerance at the curve point with the smallest deviation. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-90) | Documented | — |
| `x` | `getActual`, `getNominal`, `measure` | X value of the reference point, or of the origin for an alignment or bore pattern. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-90) | Documented | — |
| `xMaxDev` | `getActual`, `getNominal`, `measure` | Largest deviation along X. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-90) | Documented | — |
| `xMinDev` | `getActual`, `getNominal`, `measure` | Smallest deviation along X. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-90) | Documented | — |
| `y` | `getActual`, `getNominal`, `measure` | Y value of the reference point, or of the origin for an alignment or bore pattern. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-90) | Documented | — |
| `yMaxDev` | `getActual`, `getNominal`, `measure` | Largest deviation along Y. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-90) | Documented | — |
| `yMinDev` | `getActual`, `getNominal`, `measure` | Smallest deviation along Y. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-90) | Documented | — |
| `z` | `getActual`, `getNominal`, `measure` | Z value of the reference point, or of the origin for an alignment or bore pattern. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-90) | Documented | — |
| `zMaxDev` | `getActual`, `getNominal`, `measure` | Largest deviation along Z. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-90) | Documented | — |
| `zMinDev` | `getActual`, `getNominal`, `measure` | Smallest deviation along Z. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-90) | Documented | — |

### Capital letters

**Documented:** the `getActual` table prints `Deviation` and `Distance` with a capital letter (p. 1-88). The manual writes `.deviation` in lower case only in the call form of `getMaxActual` (p. 1-94), which is a different function. Since PCM is case-sensitive, this page treats `Deviation` and `deviation` as two names, each listed for the function the manual gives it for. The manual never writes `.distance`, so only `Distance` is listed. Whether CALYPSO also accepts the other spelling is unverified (not verified on an installed 2021 build).

## Characteristics

| Attribute | Functions | Description | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- | --- |
| `actual` | `getActual` | Actual value of a characteristic; the example reads a roundness. | “Example for PCM: Rechecking characteristic in case of deviation from tolerance” (p. 1-47) | Documented | Only in an example. The table of `getActual` attributes does not list it. |

## Surface measurement with ROTOS

**Documented:** the manual prints this table and the next one under `getActual`, each for one ROTOS feature (pp. 1-90–1-91). It refers `getNominal` and `measure` to “the table above” without saying whether that includes these two, so only `getActual` is listed.

| Attribute | Functions | Description | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- | --- |
| `Pt` | `getActual` | Profile depth. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-90) | Documented | — |
| `Pz` | `getActual` | Profile depth, averaged. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-90) | Documented | — |
| `Ra` | `getActual` | Roughness, arithmetic mean. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-90) | Documented | — |
| `RdeltaC` | `getActual` | R profile plateau ratio. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-90) | Documented | — |
| `Rmr` | `getActual` | Share of material in the profile. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-90) | Documented | — |
| `Rp` | `getActual` | Smoothing depth, averaged. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-90) | Documented | — |
| `Rq` | `getActual` | Roughness, root mean square. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-90) | Documented | — |
| `Rt` | `getActual` | Largest roughness depth. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-90) | Documented | — |
| `Rv` | `getActual` | Groove depth, averaged. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-90) | Documented | — |
| `Rz` | `getActual` | Roughness depth, averaged. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-90) | Documented | — |
| `Wa` | `getActual` | Waviness, arithmetic mean. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-90) | Documented | — |
| `Wmr` | `getActual` | Material ratio on the W profile. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-90) | Documented | — |
| `WmrC` | `getActual` | Material ratio on the W profile, for basic abrasion. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-90) | Documented | — |
| `Wt` | `getActual` | Peak to valley. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-91) | Documented | — |
| `Wz` | `getActual` | Peak to valley, averaged. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-91) | Documented | — |

## Qualification with ROTOS

**Documented:** the manual gives the five measurements as one entry, the range `meas1 ... meas5`, for the nth measurement (p. 1-91). It stands for the five names `meas1`, `meas2`, `meas3`, `meas4` and `meas5`, which have a row each here. The range itself is not something to write in a script.

| Attribute | Functions | Description | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- | --- |
| `average` | `getActual` | Average deviation from the calibrated value, in percent. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-91) | Documented | — |
| `meas1` | `getActual` | Deviation of the first measurement from the calibrated value, in percent. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-91) | Documented | — |
| `meas2` | `getActual` | Deviation of the second measurement from the calibrated value, in percent. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-91) | Documented | Printed only as part of the range `meas1 ... meas5`. |
| `meas3` | `getActual` | Deviation of the third measurement from the calibrated value, in percent. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-91) | Documented | Printed only as part of the range `meas1 ... meas5`. |
| `meas4` | `getActual` | Deviation of the fourth measurement from the calibrated value, in percent. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-91) | Documented | Printed only as part of the range `meas1 ... meas5`. |
| `meas5` | `getActual` | Deviation of the fifth measurement from the calibrated value, in percent. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-91) | Documented | — |

## Largest and smallest values

| Attribute | Functions | Description | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- | --- |
| `actual` | `getMaxActual` | Largest 2-point diameter or 2-point width. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-94) | Documented | — |
| `actual` | `getMinActual` | Smallest 2-point diameter or 2-point width. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-94) | Documented | — |
| `angleOfRadiusPoint` | `getMaxActual` | Angle at which the 2-point diameter is largest. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-94) | Documented | — |
| `angleOfRadiusPoint` | `getMinActual` | Angle at which the 2-point diameter is smallest. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-94) | Documented | — |
| `deviation` | `getMaxActual` | Largest deviation among all position evaluations of a bore pattern best fit. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-94) | Documented | Lower case here. See [the note on capitals](#capital-letters). |

## Base alignment and iterative alignment

| Attribute | Functions | Description | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- | --- |
| `x` | `baseSystem` | X value of the base alignment. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-84) | Documented | — |
| `y` | `baseSystem` | Y value of the base alignment. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-84) | Documented | — |
| `z` | `baseSystem` | Z value of the base alignment. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-84) | Documented | — |
| `valueA` | `baseSystem` | `valueA` value of the base alignment. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-84) | Documented | The manual does not say what `valueA` measures. |
| `euler1` | `baseSystem` | Angle of inclination `euler1` of the base alignment, in radians. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-84) | Documented | — |
| `euler2` | `baseSystem` | Angle of inclination `euler2` of the base alignment, in radians. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-84) | Documented | — |
| `euler3` | `baseSystem` | Angle of inclination `euler3` of the base alignment, in radians. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-84) | Documented | — |
| `x` | `differenceSystem` | Difference between the last two X values. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-86) | Documented | — |
| `y` | `differenceSystem` | Difference between the last two Y values. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-86) | Documented | — |
| `z` | `differenceSystem` | Difference between the last two Z values. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-86) | Documented | — |
| `valueA` | `differenceSystem` | Difference between the last two `valueA` values. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-86) | Documented | The manual does not say what `valueA` measures. |
| `euler1` | `differenceSystem` | Difference between the last two `euler1` angles of inclination, in radians. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-86) | Documented | — |
| `euler2` | `differenceSystem` | Difference between the last two `euler2` angles of inclination, in radians. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-86) | Documented | — |
| `euler3` | `differenceSystem` | Difference between the last two `euler3` angles of inclination, in radians. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-86) | Documented | — |

## Styli

| Attribute | Functions | Description | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- | --- |
| `anglePosA1` | `getProbe` | Angle A1. | “PCM functions: CMM-specific functions and travel commands” (p. 1-110) | Documented | — |
| `anglePosA2` | `getProbe` | Angle A2. | “PCM functions: CMM-specific functions and travel commands” (p. 1-110) | Documented | — |
| `calibMode` | `getProbe` | Calibration mode. | “PCM functions: CMM-specific functions and travel commands” (p. 1-110) | Documented | — |
| `calibration` | `getProbe` | Whether the stylus is calibrated. | “PCM functions: CMM-specific functions and travel commands” (p. 1-110) | Documented | — |
| `confName` | `getProbe` | Name of the configuration. | “PCM functions: CMM-specific functions and travel commands” (p. 1-110) | Documented | — |
| `diameter` | `getProbe` | Diameter of the stylus. | “PCM functions: CMM-specific functions and travel commands” (p. 1-110) | Documented | — |
| `probeDate` | `getProbe` | Date of the last calibration. | “PCM functions: CMM-specific functions and travel commands” (p. 1-110) | Documented | — |
| `probeForce` | `getProbe` | Qualification force used for the calibration. | “PCM functions: CMM-specific functions and travel commands” (p. 1-110) | Documented | — |
| `probeName` | `getProbe` | Name of the stylus. | “PCM functions: CMM-specific functions and travel commands” (p. 1-111) | Documented | — |
| `probeTemp` | `getProbe` | Temperature at calibration. | “PCM functions: CMM-specific functions and travel commands” (p. 1-111) | Documented | — |
| `probeVector` | `getProbe` | Stylus coordinates, as a vector with `x`, `y` and `z`. | “PCM functions: CMM-specific functions and travel commands” (p. 1-111) | Documented | — |
| `radius` | `getProbe` | Radius of the stylus. | “PCM functions: CMM-specific functions and travel commands” (p. 1-111) | Documented | — |
| `shaftDirection` | `getProbe` | Direction of the shaft. | “PCM functions: CMM-specific functions and travel commands” (p. 1-111) | Documented | — |
| `shaftLen` | `getProbe` | Length of the shaft. | “PCM functions: CMM-specific functions and travel commands” (p. 1-111) | Documented | — |
| `shaftRadius` | `getProbe` | Radius of the shaft. | “PCM functions: CMM-specific functions and travel commands” (p. 1-111) | Documented | — |
| `stdProbeDev` | `getProbe` | Deviation of the stylus. | “PCM functions: CMM-specific functions and travel commands” (p. 1-111) | Documented | — |

## Temperature correction

| Attribute | Functions | Description | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- | --- |
| `temperatureCorrection` | `getTemperatureCorrection` | Whether temperature correction is active. | “PCM functions: CMM-specific functions and travel commands” (p. 1-114) | Documented | — |
| `coefficientPart` | `getTemperatureCorrection` | Thermal expansion coefficient of the workpiece. | “PCM functions: CMM-specific functions and travel commands” (p. 1-114) | Documented | — |
| `temperaturePart1` | `getTemperatureCorrection` | Temperature at workpiece sensor 1. | “PCM functions: CMM-specific functions and travel commands” (p. 1-114) | Documented | — |
| `temperaturePart2` | `getTemperatureCorrection` | Temperature at workpiece sensor 2. | “PCM functions: CMM-specific functions and travel commands” (p. 1-114) | Documented | — |
| `temperatureProbe` | `getTemperatureCorrection` | Temperature at the temperature stylus. | “PCM functions: CMM-specific functions and travel commands” (p. 1-114) | Documented | — |
| `temperatureTableFrontBottom` | `getTemperatureCorrection` | Temperature at the front of the table, bottom sensor. | “PCM functions: CMM-specific functions and travel commands” (p. 1-114) | Documented | Only on PRISMO ultra and ACCURA II machines with the TFK option. |
| `temperatureTableFrontTop` | `getTemperatureCorrection` | Temperature at the front of the table, top sensor. | “PCM functions: CMM-specific functions and travel commands” (p. 1-114) | Documented | Only on PRISMO ultra and ACCURA II machines with the TFK option. |
| `temperatureTableRearBottom` | `getTemperatureCorrection` | Temperature at the rear of the table, bottom sensor. | “PCM functions: CMM-specific functions and travel commands” (p. 1-114) | Documented | Only on PRISMO ultra and ACCURA II machines with the TFK option. |
| `temperatureTableRearTop` | `getTemperatureCorrection` | Temperature at the rear of the table, top sensor. | “PCM functions: CMM-specific functions and travel commands” (p. 1-114) | Documented | Only on PRISMO ultra and ACCURA II machines with the TFK option. |
| `temperatureX1` | `getTemperatureCorrection` | Temperature at sensor 1 of the X scale. | “PCM functions: CMM-specific functions and travel commands” (p. 1-114) | Documented | — |
| `temperatureX2` | `getTemperatureCorrection` | Temperature at sensor 2 of the X scale. | “PCM functions: CMM-specific functions and travel commands” (p. 1-114) | Documented | — |
| `temperatureX` | `getTemperatureCorrection` | Temperature of the X axis scale. | “PCM functions: CMM-specific functions and travel commands” (p. 1-114) | Documented | — |
| `temperatureY` | `getTemperatureCorrection` | Temperature of the Y axis scale. | “PCM functions: CMM-specific functions and travel commands” (p. 1-114) | Documented | — |
| `temperatureZ` | `getTemperatureCorrection` | Temperature of the Z axis scale. | “PCM functions: CMM-specific functions and travel commands” (p. 1-114) | Documented | — |
| `tempWp` | `getTemperatureCorrection` | Workpiece temperature that the CNC run uses. | “PCM functions: CMM-specific functions and travel commands” (p. 1-114) | Documented | — |

## Points and vectors

**Documented:** a parameter that holds a point or a vector has these attributes (p. 1-12). The Functions column names the function that makes such a value.

| Attribute | Functions | Description | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- | --- |
| `x` | `point`, `vector` | X value. | “Return values” (p. 1-12) | Documented | — |
| `y` | `point`, `vector` | Y value. | “Return values” (p. 1-12) | Documented | — |
| `z` | `point`, `vector` | Z value. | “Return values” (p. 1-12) | Documented | — |
| `nx` | `point` | X value of the point's normal vector. | “Return values” (p. 1-12) | Documented | — |
| `ny` | `point` | Y value of the point's normal vector. | “Return values” (p. 1-12) | Documented | — |
| `nz` | `point` | Z value of the point's normal vector. | “Return values” (p. 1-12) | Documented | — |

## Selected file

**Documented:** `selectFileDialog` returns an object with these attributes when its return mode is 3 (p. 1-77).

| Attribute | Functions | Description | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- | --- |
| `head` | `selectFileDialog` | One of the three queries on the returned file object. | “PCM functions: File commands” (p. 1-77) | Documented | The manual names the query and does not explain it. |
| `tail` | `selectFileDialog` | One of the three queries on the returned file object. | “PCM functions: File commands” (p. 1-77) | Documented | The manual names the query and does not explain it. |
| `asString` | `selectFileDialog` | One of the three queries on the returned file object. | “PCM functions: File commands” (p. 1-77) | Documented | The manual names the query and does not explain it. |
