---
name: readActualWPTemperature
group: CMM Access
task: Temperature
description: Reads the workpiece temperature sensors during the CNC run and gives you the average in degrees Celsius.
calls:
  - readActualWPTemperature([sensors])
arguments:
  - name: sensors
    type: String
    text: The sensor numbers, such as `"1"`, `"1+2"` or `"1,3-5"`. If you leave it out, the sensors selected in the dialog are read.
returns:
  type: Number
  text: The average temperature in degrees Celsius.
labels: [Documented]
manual: p. 1-116
---

## Notes

- Join sensor numbers with `+` or a comma. A hyphen stands for a range: `"1+2,4-6"` reads the sensors 1, 2, 4, 5 and 6.
- The same rules hold for the input field in the Temperature Compensation window.
- You can print the value, or compare it with the starting value, `getTemperatureCorrection().tempWp`. See [`getTemperatureCorrection`](/docs/reference/functions/getTemperatureCorrection.md).
