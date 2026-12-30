---
name: getMaxActual
group: Measurement Functions
task: Read results and nominal values
description: "Largest deviation in a bore pattern best fit, or the maximum of a two-point measurement or its angle."
calls:
  - getMaxActual(bestFitName).deviation
  - getMaxActual(characteristicName, [loopIndex]).actual
  - getMaxActual(characteristicName, [loopIndex]).angleOfRadiusPoint
arguments:
  - name: bestFitName
  - name: characteristicName
  - name: loopIndex
labels: [Documented]
manual: p. 1-94
old_notes: "`.actual` reads a two-point diameter or width; `.angleOfRadiusPoint` reads the angle of a two-point diameter. The manual prints one pair of quotation marks around the name and the loop index together, `\"element_name[,loop_index]\"`. This page reads them as two parameters, as in `getActual`. Give the characteristic’s name without its `^Max` suffix."
old_citation: "“PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-94)"
---
