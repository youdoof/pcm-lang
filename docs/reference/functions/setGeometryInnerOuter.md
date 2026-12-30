---
name: setGeometryInnerOuter
group: Measurement Functions
task: Change how a feature is measured or evaluated
description: Makes the current feature an inner or an outer element.
calls:
  - setGeometryInnerOuter(innerOrOuter)
arguments:
  - name: innerOrOuter
    type: String
    text: "`\"INNER\"` for an inner element or `\"OUTER\"` for an outer one. The manual calls this value the feature ID, but it is not the name of a feature."
labels: [Documented]
manual: p. 1-104
---

## Notes

- The call acts only on the feature whose [pre settings](/docs/reference/where-code-goes.md#pre-settings-and-post-settings) contain it.
- To choose at run time, pass a parameter that holds `"INNER"` or `"OUTER"`.
