---
name: getMaxActual
group: Measurement Functions
task: Read results and nominal values
description: Gives the largest deviation of a bore pattern best fit, the maximum of a 2-point diameter or width, or the angle of the maximum diameter.
calls:
  - getMaxActual(bestFitName).deviation
  - getMaxActual(characteristicName, [loopIndex]).actual
  - getMaxActual(characteristicName, [loopIndex]).angleOfRadiusPoint
arguments:
  - name: bestFitName
    type: String
    text: The name of the best fit of a bore pattern.
  - name: characteristicName
    type: String
    text: The name of the 2-point diameter or width, without the `^Max` suffix.
  - name: loopIndex
    type: Number
    text: The loop index of the characteristic. You can leave it out.
returns:
  type: Number
  text: The value that the attribute after the call names.
labels: [Documented]
manual: p. 1-94
---

## Notes

- `.deviation` gives the highest deviation of all position evaluations of the best fit.
- `.actual` gives the calculated maximum of a 2-point diameter or width.
- `.angleOfRadiusPoint` gives the angle that goes with the maximum of a 2-point diameter.
- For the minimum, use [`getMinActual`](/docs/reference/functions/getMinActual.md).
- **Documented:** The manual writes `.deviation` here with a small `d`, and `Deviation` in the table of [`getActual`](/docs/reference/functions/getActual.md) (pp. 1-88, 1-94). PCM is case-sensitive, so [type it as shown for this function](/docs/reference/attributes.md#capital-letters).
- **Not verified:** The unit of the angle.
- **Not verified:** Whether the name and the loop index go in as two arguments, as in [`getActual`](/docs/reference/functions/getActual.md). This page shows them that way, but the manual prints one pair of quotation marks around both.
