---
name: presentationOn
group: Protocol Access
task: Report output
description: Turns the custom printout on.
calls:
  - presentationOn()
labels: [Documented]
manual: p. 1-124
---

## Notes

- **Documented:** The manual switches the custom printout off by default with [`presentationOff`](/docs/reference/functions/presentationOff.md), in the start parameters of the measurement plan. It then calls `presentationOn()` in the input parameters of the characteristics that should get it.
