---
name: getMinActual
group: Measurement Functions
task: Read results and nominal values
description: "Minimum of a two-point diameter or width, or the angle of the minimum diameter."
calls:
  - getMinActual(characteristicName, [loopIndex]).actual
  - getMinActual(characteristicName, [loopIndex]).angleOfRadiusPoint
arguments:
  - name: characteristicName
  - name: loopIndex
labels: [Documented]
manual: p. 1-94
old_notes: "The manual prints one pair of quotation marks around the name and the loop index together, `\"element_name[,loop_index]\"`. This page reads them as two parameters, as in `getActual`. Give the characteristic’s name without its `^Min` suffix."
old_citation: "“PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-94)"
---
