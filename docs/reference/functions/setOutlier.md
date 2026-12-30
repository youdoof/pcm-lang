---
name: setOutlier
group: Measurement Functions
task: Change how a feature is measured or evaluated
description: "Sets the outlier elimination for a feature, characteristic, or alignment."
calls:
  - setOutlier(name, [subelement], innerFactor, [outerFactor], [dataReduction], [pointCount], [toFeature], [iterations], [criterion], [limit1], [limit2])
arguments:
  - name: name
  - name: subelement
  - name: innerFactor
  - name: outerFactor
  - name: dataReduction
  - name: pointCount
  - name: toFeature
  - name: iterations
  - name: criterion
  - name: limit1
  - name: limit2
labels: [Documented]
manual: p. 1-104
old_notes: "Without `subelement`, the call acts on the feature itself, or on Feature 1 when `name` is a characteristic or alignment; the manual says to name the subelement in that case. The manual’s syntax line (p. 1-105) marks no parameter as optional and does not show `pointCount`, `toFeature`, or the two numbers after `criterion`. This page takes the call from its text and examples (pp. 1-106–1-107). `pointCount` and `toFeature` are used only when `dataReduction` is `\"adjacentPoints\"`. In the examples, `\"off\"` and `\"fromFeature\"` (characteristics only) stand in place of `innerFactor` and end the call; the tables also list them for `outerFactor`, and `\"fromFeature\"` for `dataReduction`. The last example passes 2 iterations, but its explanation says 1. Returns 0, or a number from 1 to 5 for an error (p. 1-106)."
old_citation: "“PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-104)"
---
