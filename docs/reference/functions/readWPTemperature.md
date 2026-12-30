---
name: readWPTemperature
group: CMM Access
task: Temperature
description: Reads and applies the workpiece temperature now, instead of just before the first feature is probed.
calls:
  - readWPTemperature()
labels: [Documented]
manual: p. 1-117
---

## Notes

- Temperature compensation must be active first.
- Use it only once in a measurement plan.
- Put it in the pre settings of the plan to bring the temperature reading forward. See [Pre settings and post settings](/docs/reference/where-code-goes.md#pre-settings-and-post-settings).
