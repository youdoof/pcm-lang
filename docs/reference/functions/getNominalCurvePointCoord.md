---
name: getNominalCurvePointCoord
group: Measurement Functions
task: Read curve points
description: "One nominal coordinate of a curve point, Cartesian or polar."
calls:
  - getNominalCurvePointCoord(curveName, coordinate, pointNumber)
arguments:
  - name: curveName
  - name: coordinate
  - name: pointNumber
labels: [Documented]
manual: p. 1-95
old_notes: "`coordinate` is `\"X\"`, `\"Y\"`, `\"Z\"`, `\"Angle\"`, `\"Radius\"`, or `\"Height\"`. Unlike `getActualCurvePointCoord`, the manual shows no loop index."
old_citation: "“PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-95)"
---
