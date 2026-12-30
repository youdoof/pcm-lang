---
name: setRecheckMode
group: Measurement Functions
task: Measure a part again
description: "Turns repeat measurements on or off for the measurement plan."
calls:
  - setRecheckMode(recheck, [reset], [maximum])
arguments:
  - name: recheck
  - name: reset
  - name: maximum
labels: [Documented]
manual: p. 1-107
old_notes: "`recheck` is 1 for on and 0 for off; `reset` is 1 to reset all part numbers; `maximum` is the largest number of repeats, 0 for no limit. The manual brackets `reset` and `maximum` separately, but does not say how to pass `maximum` without `reset`."
old_citation: "“PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-107)"
---
