---
name: setElementStrategy
group: Measurement Functions
task: Change how a feature is measured or evaluated
description: Selects the strategy for a feature.
calls:
  - setElementStrategy([featureName], strategyName)
arguments:
  - name: featureName
    type: String
    text: The name of the feature. You can leave it out in the pre settings of the feature itself.
  - name: strategyName
    type: String
    text: The name of the strategy.
labels: [Documented]
manual: p. 1-101
---

## Notes

- In the [pre settings](/docs/reference/where-code-goes.md#pre-settings-and-post-settings) of a feature, the call acts on that feature.
- In the pre settings of the measurement plan, the call acts on the feature that you name.
- To select the strategy for the whole plan, use [`setInspectionStrategy`](/docs/reference/functions/setInspectionStrategy.md).
- **Not verified:** Whether the comma stays when you leave out `featureName`. The manual prints it outside the brackets.
