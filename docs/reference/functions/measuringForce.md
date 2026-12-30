---
name: measuringForce
group: Measurement Functions
task: Change how a feature is measured or evaluated
description: Sets or reads the measuring force of a feature or of the measurement plan, in millinewtons.
calls:
  - measuringForce([featureName])
  - measuringForce(force, [featureName])
arguments:
  - name: featureName
    type: String
    text: The name of a feature. Leave it out to mean the current feature or the measurement plan.
  - name: force
    type: Number
    text: The measuring force to set, in mN. Without it, you read the force.
returns:
  type: Number
  text: The measuring force in mN, when you call it without `force`.
labels: [Documented]
manual: pp. 1-99–1-100
---

## Notes

- **Documented:** `measuringForce("foo")` reads the force of the feature `foo`, and `measuringForce(100, "foo")` sets it to 100 mN (p. 1-100).
- Without `featureName`, a call in the [pre settings or post settings](/docs/reference/where-code-goes.md#pre-settings-and-post-settings) of a feature means that feature.
- With no arguments, a call anywhere else reads the force of the measurement plan.
- To set the force for the whole plan, call `measuringForce(force)` in the pre settings or post settings of the measurement plan.
- With both `force` and `featureName`, you set the force of that feature directly.
- **Not verified:** What `measuringForce(force)` sets if you call it outside the pre settings and post settings of a feature or of the plan.
