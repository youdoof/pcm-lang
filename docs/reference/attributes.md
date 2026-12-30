# Attributes

<!--
Maintainers: cmd/catalogen reads the tables on this page and builds the word
lists of the editors and the Pygments lexer from them. Run `make generate` after
a change. The headings Strings, Numbers, Booleans and Lists and the columns below
them are fixed; internal/vocabulary/attributes.go has the rules for a row.
-->

An attribute is a name you write after a value with a dot between them. It gives you a part of that value, or a new value worked out from it.

- [What the dot does](#what-the-dot-does): how attributes work, and how to keep the result.
- [Attributes that are not in the manual](#attributes-that-are-not-in-the-manual): change, cut, convert or check a value you have.
- [Attributes in the manual](#attributes-in-the-manual): read a value from a feature, a stylus or an alignment.

## What the dot does

`getActual("Foo").diameter` reads something the value already has: the diameter of the feature `Foo`. **Documented:** The manual gives `.diameter` for `getActual` (2021 manual, p. 1-88).

Other attributes work out a new value, such as `.asUppercase`, which gives a *String* in capital letters. Programmers call that kind a method. You write both kinds the same way.

### Chaining

You can put one attribute after another. Each one works on the result of the one before it, from left to right.

```pcm
foo = "  barBaz  "
display(foo.trimBlanks.piecesCutWhereCamelCase.last)  // Baz
```

1. `foo` holds `barBaz` with two spaces on each side.
2. `.trimBlanks` cuts off the spaces and gives `barBaz`.
3. `.piecesCutWhereCamelCase` cuts that before each capital letter and gives a *List* with `bar` and `Baz`.
4. `.last` takes the last item of the *List*, `Baz`.

An attribute can also follow a function call, as `.diameter` follows `getActual("Foo")`.

### Keep the result

CALYPSO does not keep what an attribute gives you. Assign it to a parameter, or use it right away as a value in a function call.

```pcm
foo = "bar"

// Wrong: the result goes nowhere
foo.asUppercase
display(foo)  // bar

// Right
foo = foo.asUppercase
display(foo)  // BAR
```

The wrong line works out `BAR`, but nothing keeps it, so `foo` still holds `bar`.

**Known from use:** Chaining and losing the result work as described here.

**Not verified:** `.sort`, `.shuffle` and `.removeFirst` may also change the parameter you use them on.

## Attributes that are not in the manual

The attributes in these tables are not in the manual. The one exception is `.asString`, which the manual gives only for `selectFileDialog`.

**Known from use:** They work as the tables say, except where a row says **Not tested** or **Not verified:**.

In each row, `foo` holds the value in the third column, and the last column is what the attribute gives for it.

### Strings

The last two columns show the characters in a *String*, so a `"` or `'` there is part of it.

| Attribute | What it gives | `foo` | Result |
| --- | --- | --- | --- |
| `.asEnglishPlural` | The English plural. In general it adds an `s`. For `child` it gives `children`. | `bar` | `bars` |
| `.asLowercase` | Every letter small. | `FooBar` | `foobar` |
| `.asString` | The *String* as it is. | `foo` | `foo` |
| `.asUppercase` | Every letter capital. | `Foo` | `FOO` |
| `.asWordArray` | A *List* of the character numbers. | `xe` | A *List* with 120 and 101 |
| `.doubleQuoted` | The *String* with `"` around it. It is shorter than joining [`qm()`](/docs/reference/functions/qm.md) on both sides. | `bar` | `"bar"` |
| `.hash` | A *Number* worked out from the *String*. | `bar` | A *Number* |
| `.killTrailingBlanks` | Cuts the spaces at the end. | two spaces, `bar`, two spaces | two spaces, `bar` |
| `.killWhiteSpaces` | Cuts the spaces at the start only. It leaves more alive than its name suggests. | two spaces, `bar`, two spaces | `bar`, two spaces |
| `.lastWord` | The last word. Digits don't count as a word. | `bar baz 7` | `baz` |
| `.piecesCutWhereCamelCase` | A *List* of the pieces, cut before each capital letter. | `fooBarBaz` | A *List* with `foo`, `Bar` and `Baz` |
| `.reverse` | The characters backward. | `baz` | `zab` |
| `.shuffle` | The characters in a random order. | `bar` | The letters of `bar`, mixed |
| `.size` | The number of characters. | `foo` | 3 |
| `.sort` | The characters in the order of their character numbers. | `cab` | `abc` |
| `.startingWithLowercaseLetter` | The first letter small. The others stay. | `FOO` | `fOO` |
| `.startingWithUppercaseLetter` | The first letter capital. The others stay. | `fooBar` | `FooBar` |
| `.trimBlanks` | Cuts the spaces from both ends. | two spaces, `bar`, two spaces | `bar` |
| `.trimExteriorBlanks` | Cuts the spaces from both ends. No difference from `.trimBlanks` is known. | two spaces, `bar`, two spaces | `bar` |
| `.trimExteriorDoubleQuotes` | Cuts `"` from either end. | `"bar` | `bar` |
| `.trimExteriorQuotes` | Cuts `'` from either end. | `'bar'` | `bar` |
| `.trimQuotes` | Cuts one `"` from each end, only when both ends have one. | `""bar""` | `"bar"` |
| `.trimSeparators` | Cuts the spaces from both ends. No difference from `.trimBlanks` is known. | two spaces, `bar`, two spaces | `bar` |

### Numbers

| Attribute | What it gives | `foo` | Result |
| --- | --- | --- | --- |
| `.asDEG` | Short for `.radiansToDegrees`. | `pi` | 180 |
| `.asInch` | Millimeters turned into inches: the number divided by 25.4. | 50.8 | 2 |
| `.asMm` | Inches turned into millimeters: the number multiplied by 25.4. | 2 | 50.8 |
| `.asNumeralString` | For a decimal, a *String* without `d` and without zeros at the end. **Not verified:** It may cut a real digit when there is no `d`. Use `.printStringWithoutExponentF` or `formatL` instead. | 0.0393701 | `0.0393701` |
| `.asRAD` | Short for `.degreesToRadians`. | 180 | The value of `pi` |
| `.asString` | A *String*. For a decimal it often has a `d` at the end. **Not verified:** When the `d` is there. | 2.5 | `2.5d`, when the `d` is there |
| `.ceiling` | The number rounded up. | 2.3 | 3 |
| `.decimalString` | A *String* without the `d` that keeps the zeros at the end. | 0.0393701 | `0.03937010000000` |
| `.degreesToRadians` | Degrees turned into radians. | 180 | The value of `pi` |
| `.even` | **Not tested** |  |  |
| `.exp` | **Not verified:** *e* raised to the number, or the number multiplied by *e*. Use the function `exp`. |  |  |
| `.floor` | The number rounded down. | 2.7 | 2 |
| `.half` | The number divided by 2. | 7 | 3.5 |
| `.isZero` | **Not tested** |  |  |
| `.negated` | The number with its sign changed. | 5 | -5 |
| `.negative` | **Not tested** |  |  |
| `.odd` | **Not tested** |  |  |
| `.positive` | **Not tested** |  |  |
| `.printStringWithoutExponent` | The same as `.decimalString`. | 0.0393701 | `0.03937010000000` |
| `.printStringWithoutExponentF` | A *String* without `d` and without zeros at the end. | 0.125 | `0.125` |
| `.radiansToDegrees` | Radians turned into degrees. | `pi` | 180 |
| `.squared` | The number times itself, the same as `squared()`. | 3 | 9 |
| `.withCmmPrecisionString` | **Not tested** |  |  |

### Booleans

These four give a *Boolean* that tells you what kind of value you have.

| Attribute | What it gives | `foo` | Result |
| --- | --- | --- | --- |
| `.isBoolean` | Whether the value is a *Boolean*. | `false` | `true` |
| `.isNumber` | Whether the value is a *Number*. | 25 | `true` |
| `.isPCS` | **Not verified:** Whether the value is a point coordinate system. |  |  |
| `.isString` | Whether the value is a *String*. | `bar` | `true` |

### Lists

| Attribute | What it gives | `foo` | Result |
| --- | --- | --- | --- |
| `.first` | The first item. | `list("bar","baz","foo")` | `bar` |
| `.last` | The last item. | `list("bar","baz","foo")` | `foo` |
| `.removeFirst` | Takes the first item off. | `list("bar","baz","foo")` | **Not verified:** The shorter *List*, or the item it took off |
| `.second` | The second item. | `list("bar","baz","foo")` | `baz` |
| `.size` | The number of items. | `list("bar","baz","foo")` | 3 |
| `.sort` | The items sorted. Capital and small letters are sorted together. | `list("foo","Baz","bar")` | A *List* with `bar`, `Baz` and `foo` |
| `.third` | The third item. | `list("bar","baz","foo")` | `foo` |

## Attributes in the manual

**Documented:** These are all the attribute names the manual gives. Write them exactly as shown, because PCM is case-sensitive (2021 manual, p. 1-60).

- **Functions** names the [functions](/docs/reference/functions/) whose result has the attribute. A name that means something else for another function has a row for each meaning.
- **Notes** says what the manual leaves unclear.
- A name the manual passes in quotes is not an attribute, such as `"Radius"` in `getActualCurvePointCoord` (p. 1-91) and `"inTolerance"` in `inspectionToleranceState` (p. 1-97).

### Features, alignments, and bore patterns

**Documented:** The manual prints this table for `getActual` and refers to it for `getNominal` and `measure` (2021 manual, pp. 1-87–1-90, 1-95 and 1-99). An attribute works only for a feature it fits, so `.diameter` needs a feature that has a diameter.

| Attribute | Functions | Description | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- | --- |
| `a1` | `getActual`, `getNominal`, `measure` | First angle. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-87) | Documented | — |
| `a2` | `getActual`, `getNominal`, `measure` | Second angle. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-87) | Documented | — |
| `angleForDisplay` | `getActual`, `getNominal`, `measure` | Angle. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-87) | Documented | — |
| `angleSegment` | `getActual`, `getNominal`, `measure` | Angle range. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-87) | Documented | — |
| `apexAngle` | `getActual`, `getNominal`, `measure` | Full angle of a cone. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-88) | Documented | — |
| `apexAngleHalf` | `getActual`, `getNominal`, `measure` | Half the angle of a cone. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-88) | Documented | — |
| `boreIsMissing` | `getActual`, `getNominal`, `measure` | `true` when the bore is missing, `false` when it exists. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-88) | Documented | — |
| `coordPolAngle` | `getActual`, `getNominal`, `measure` | Polar angle. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-88) | Documented | — |
| `coordPolHeight` | `getActual`, `getNominal`, `measure` | Height in polar coordinates. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-88) | Documented | — |
| `coordPolRadius` | `getActual`, `getNominal`, `measure` | Polar radius. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-88) | Documented | — |
| `Deviation` | `getActual`, `getNominal`, `measure` | Deviation, in the tolerance mode that is set. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-88) | Documented | Printed with a capital. See [the note on capitals](#capital-letters). |
| `diameter` | `getActual`, `getNominal`, `measure` | Diameter. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-88) | Documented | — |
| `diameter2` | `getActual`, `getNominal`, `measure` | Second diameter of an ellipse. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-88) | Documented | — |
| `Distance` | `getActual`, `getNominal`, `measure` | A symmetry point's distance. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-88) | Documented | Printed with a capital. See [the note on capitals](#capital-letters). |
| `elementIsMissing` | `getActual`, `getNominal`, `measure` | `true` when the feature could not be measured, `false` when it was measured. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-88) | Documented | — |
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
| `len` | `getActual`, `getNominal`, `measure` | Length. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-89) | Documented | The built-in function `len` is a different thing: it counts the characters of a *String*. |
| `length` | `getActual`, `getNominal`, `measure` | Curve length. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-89) | Documented | — |
| `lowTolAtMaxDev` | `getActual`, `getNominal`, `measure` | Lower tolerance at the curve point with the largest deviation. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-89) | Documented | — |
| `lowTolAtMinDev` | `getActual`, `getNominal`, `measure` | Lower tolerance at the curve point with the smallest deviation. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-89) | Documented | — |
| `materialDetected` | `getActual`, `getNominal`, `measure` | `true` when material is present, `false` when it is absent, `9999` after an error. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-89) | Documented | — |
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

#### Capital letters

**Documented:** The `getActual` table prints `Deviation` and `Distance` with a capital letter (2021 manual, p. 1-88). `.deviation` in small letters stands only at `getMaxActual` (p. 1-94), and the manual never writes `.distance`. Since PCM is case-sensitive, use the spelling given for your function.

**Not verified:** Whether CALYPSO also accepts the other spelling.

### Characteristics

| Attribute | Functions | Description | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- | --- |
| `actual` | `getActual` | Actual value of a characteristic; the example reads a roundness. | “Example for PCM: Rechecking characteristic in case of deviation from tolerance” (p. 1-47) | Documented | Only in an example. The table of `getActual` attributes does not list it. |

### Surface measurement with ROTOS

**Documented:** The manual gives this table and the next one for `getActual`, each for one ROTOS feature (2021 manual, pp. 1-90–1-91).

**Not verified:** Whether they also work with `getNominal` and `measure`. The manual sends you to “the table above” for those two and does not say if these are included.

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

### Qualification with ROTOS

**Documented:** The manual gives the five measurements as one entry, `meas1 ... meas5` (2021 manual, p. 1-91). It stands for five names, which have a row each here. Write one of them, not the range.

| Attribute | Functions | Description | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- | --- |
| `average` | `getActual` | Average deviation from the calibrated value, in percent. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-91) | Documented | — |
| `meas1` | `getActual` | Deviation of the first measurement from the calibrated value, in percent. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-91) | Documented | — |
| `meas2` | `getActual` | Deviation of the second measurement from the calibrated value, in percent. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-91) | Documented | Printed only as part of the range `meas1 ... meas5`. |
| `meas3` | `getActual` | Deviation of the third measurement from the calibrated value, in percent. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-91) | Documented | Printed only as part of the range `meas1 ... meas5`. |
| `meas4` | `getActual` | Deviation of the fourth measurement from the calibrated value, in percent. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-91) | Documented | Printed only as part of the range `meas1 ... meas5`. |
| `meas5` | `getActual` | Deviation of the fifth measurement from the calibrated value, in percent. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-91) | Documented | — |

### Largest and smallest values

| Attribute | Functions | Description | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- | --- |
| `actual` | `getMaxActual` | Largest 2-point diameter or 2-point width. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-94) | Documented | — |
| `actual` | `getMinActual` | Smallest 2-point diameter or 2-point width. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-94) | Documented | — |
| `angleOfRadiusPoint` | `getMaxActual` | Angle at which the 2-point diameter is largest. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-94) | Documented | — |
| `angleOfRadiusPoint` | `getMinActual` | Angle at which the 2-point diameter is smallest. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-94) | Documented | — |
| `deviation` | `getMaxActual` | Largest deviation among all position evaluations of a bore pattern best fit. | “PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-94) | Documented | Lower case here. See [the note on capitals](#capital-letters). |

### Base alignment and iterative alignment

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

### Styli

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

### Temperature correction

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

### Points and vectors

**Documented:** A parameter that holds a point or a vector has these attributes (2021 manual, p. 1-12). Here **Functions** names the function that makes such a value.

| Attribute | Functions | Description | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- | --- |
| `x` | `point`, `vector` | X value. | “Return values” (p. 1-12) | Documented | — |
| `y` | `point`, `vector` | Y value. | “Return values” (p. 1-12) | Documented | — |
| `z` | `point`, `vector` | Z value. | “Return values” (p. 1-12) | Documented | — |
| `nx` | `point` | X value of the point's normal vector. | “Return values” (p. 1-12) | Documented | — |
| `ny` | `point` | Y value of the point's normal vector. | “Return values” (p. 1-12) | Documented | — |
| `nz` | `point` | Z value of the point's normal vector. | “Return values” (p. 1-12) | Documented | — |

### Selected file

**Documented:** `selectFileDialog` gives a value with these attributes when its return mode is 3 (2021 manual, p. 1-77).

| Attribute | Functions | Description | Manual citation | Evidence status | Notes |
| --- | --- | --- | --- | --- | --- |
| `head` | `selectFileDialog` | One of the three queries on the returned file object. | “PCM functions: File commands” (p. 1-77) | Documented | The manual names the query and does not explain it. |
| `tail` | `selectFileDialog` | One of the three queries on the returned file object. | “PCM functions: File commands” (p. 1-77) | Documented | The manual names the query and does not explain it. |
| `asString` | `selectFileDialog` | One of the three queries on the returned file object. | “PCM functions: File commands” (p. 1-77) | Documented | The manual names the query and does not explain it. |
