---
name: getMinActual
group: Measurement Functions
task: Read results and nominal values
description: Gives the minimum of a 2-point diameter or width, or the angle of the minimum diameter.
calls:
  - getMinActual(characteristicName, [loopIndex]).actual
  - getMinActual(characteristicName, [loopIndex]).angleOfRadiusPoint
arguments:
  - name: characteristicName
    type: String
    text: The name of the 2-point diameter or width, without the `^Min` suffix.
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

- `.actual` gives the calculated minimum of a 2-point diameter or width.
- `.angleOfRadiusPoint` gives the angle that goes with the minimum of a 2-point diameter.
- For the maximum, use [`getMaxActual`](/docs/reference/functions/getMaxActual.md).
- **Not verified:** The unit of the angle.
- **Not verified:** The manual prints one pair of quotation marks around the name and the loop index together. This page reads them as two arguments, as in [`getActual`](/docs/reference/functions/getActual.md).
