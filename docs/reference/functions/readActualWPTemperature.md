---
name: readActualWPTemperature
group: CMM Access
task: Temperature
description: Reads the workpiece temperature sensors and gives you the average in degrees Celsius.
calls:
  - readActualWPTemperature([sensors])
arguments:
  - name: sensors
    type: String
    text: Sensor numbers joined with `+`, `-` or a comma, such as `"1+2"` or `"1,3-5"`. If you leave it out, the sensors selected in the dialog are read.
returns:
  type: Number
  text: The average temperature in degrees Celsius.
labels: [Documented]
manual: p. 1-116
---

## Notes

- The call reads the current temperature during the CNC run.
- **Documented:** You can print the value, or compare it with the starting value, `getTemperatureCorrection().tempWp` (p. 1-116). See [`getTemperatureCorrection`](/docs/reference/functions/getTemperatureCorrection.md).
