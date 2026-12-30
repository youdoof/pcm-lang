---
name: setWPTemperature
group: CMM Access
task: Temperature
description: "Replaces the workpiece temperature in use with a given value."
calls:
  - setWPTemperature(temperature)
arguments:
  - name: temperature
labels: [Documented]
manual: p. 1-118
old_notes: "`temperature` is in °C. The command works only in the measurement plan defaults, with temperature compensation enabled there."
old_citation: "“PCM functions: CMM-specific functions and travel commands” (p. 1-118)"
---
