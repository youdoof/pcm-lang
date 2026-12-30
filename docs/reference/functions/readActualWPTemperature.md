---
name: readActualWPTemperature
group: CMM Access
task: Temperature
description: "Average current temperature of the chosen workpiece sensors, in degrees Celsius."
calls:
  - readActualWPTemperature([sensors])
arguments:
  - name: sensors
labels: [Documented]
manual: p. 1-116
old_notes: "`sensors` is a text of sensor numbers, such as `\"1+2\"` or `\"1,3-5\"`. Without it, the call uses the sensors chosen in the dialog."
old_citation: "“PCM functions: CMM-specific functions and travel commands” (p. 1-116)"
---
