---
name: getActual
group: Measurement Functions
task: Read results and nominal values
description: "Actual value of the current characteristic, or of a feature, alignment, or bore pattern."
calls:
  - getActual()
  - getActual(featureName, [loopIndex], [stepNumber]).attribute
arguments:
  - name: featureName
  - name: loopIndex
  - name: stepNumber
labels: [Documented, Observed in CALYPSO]
manual: p. 1-87
old_notes: "Exercised by coupon bundle 1 (build 7.2.20, 2026-12-17). **Documented:** to pass `stepNumber` without `loopIndex`, keep the empty place between the commas: `getActual(\"StepCylinder1\",,4).diameter` (p. 1-87). `stepNumber` applies only to stepped and parallel cylinders."
old_citation: "“PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-87)"
---

## Behavior

This paragraph applies to ordinary plan-level PCM outside a nominal-only evaluation. The expression is one such as `getActual("CheckBore").diameter`, where `CheckBore` is a circle feature. Reading an actual value early can change when the feature runs. During CNC execution, if no result is available for the named feature, `getActual` can cause CALYPSO to measure it on demand. If that lookup still finds no actual result and falls back to the feature geometry, the call discards the fallback during CNC execution. In an idle plan-level **Compute** expression, the same fallback can return the defined diameter. A displayed diameter alone does not establish that the feature has been measured (not verified on an installed 2021 build).

**Observed in CALYPSO:** in an idle scratch plan, `getActual("no_such_feature")`, with no attribute, returned `9999` without a dialog (checked on CALYPSO 2021, build 7.2.20, with **Compute** on an idle scratch plan, 2026-12-17). The attribute forms were not part of that run.
