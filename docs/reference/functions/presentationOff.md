---
name: presentationOff
group: Protocol Access
task: Report output
description: Turns the custom printout off.
calls:
  - presentationOff()
labels: [Documented]
manual: p. 1-124
---

## Notes

- **Documented:** To print a graphic only for some characteristics, the manual defines a custom printout with the graphic, switches it off by default in the start parameters of the measurement plan, and calls [`presentationOn`](/docs/reference/functions/presentationOn.md) in the input parameters of those characteristics.
