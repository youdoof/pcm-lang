---
name: setInspectionStrategy
group: Measurement Functions
task: Change how a feature is measured or evaluated
description: Selects the strategy for the whole measurement plan.
calls:
  - setInspectionStrategy(strategyName)
arguments:
  - name: strategyName
    type: String
    text: The name of the strategy. A blank name selects the evasion strategy.
labels: [Documented]
manual: p. 1-104
---

## Notes

- Put the call in the [pre settings](/docs/reference/where-code-goes.md#pre-settings-and-post-settings) of the measurement plan. It works only there.
- To select the strategy for one feature, use [`setElementStrategy`](/docs/reference/functions/setElementStrategy.md).
