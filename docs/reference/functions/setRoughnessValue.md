---
name: setRoughnessValue
group: Measurement Functions
task: Change how a feature is measured or evaluated
description: "Sets the nominal value and the upper and lower values of one roughness parameter."
calls:
  - setRoughnessValue(characteristicName, roughnessParameter, nominal, upperValue, [lowerValue])
arguments:
  - name: characteristicName
  - name: roughnessParameter
  - name: nominal
  - name: upperValue
  - name: lowerValue
labels: [Documented]
manual: p. 1-108
old_notes: "`upperValue` and `lowerValue` are tolerances or limits, depending on the **Max/Min dimension** column of the feature window. Returns 0, or a negative number for an error."
old_citation: "“PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-108)"
---
