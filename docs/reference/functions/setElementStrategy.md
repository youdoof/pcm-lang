---
name: setElementStrategy
group: Measurement Functions
task: Change how a feature is measured or evaluated
description: "Selects the strategy for a feature."
calls:
  - setElementStrategy([featureName], strategyName)
arguments:
  - name: featureName
  - name: strategyName
labels: [Documented]
manual: p. 1-101
old_notes: "In a feature’s input parameters, the call acts on that feature; in those of the measurement plan, on the named feature. The manual prints the comma outside the brackets, `([feature_name],strategy_name)`, and does not say whether it stays when `featureName` is left out. The manual prints a stray degree sign before the name in its syntax line."
old_citation: "“PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-101)"
---
