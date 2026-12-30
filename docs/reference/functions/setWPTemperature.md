---
name: setWPTemperature
group: CMM Access
task: Temperature
description: Replaces the workpiece temperature in use with a value that you give.
calls:
  - setWPTemperature(temperature)
arguments:
  - name: temperature
    type: Number
    text: The temperature in degrees Celsius.
labels: [Documented]
manual: p. 1-118
---

## Notes

- The value replaces the one from the sensors, or the one entered after CNC start.
- The call is evaluated only in the measurement plan defaults. It takes effect only if temperature compensation is enabled there.
- **Not verified:** Whether the manual means the pre settings of the plan by "measurement plan defaults".
