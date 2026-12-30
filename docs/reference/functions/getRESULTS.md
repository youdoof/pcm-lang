---
name: getRESULTS
group: File Handling
task: Find folders and files
description: "Directory that holds the results of the measurement plan."
calls:
  - getRESULTS()
labels: [Documented, Observed in CALYPSO]
manual: p. 1-96
old_citation: "“PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-96)"
---

## Behavior

**Documented:** `getRESULTS()` returns the directory in which the results of the measurement plan are stored. See the CALYPSO 2021 PCM manual, “PCM functions: Measurement-specific and measurement plan-specific functions” (`getRESULTS`, p. 1-96).

**Observed in CALYPSO:** the expression `getRESULTS()+"\coupon-out.txt"` supplied a path that `addToFile` used to create an output file (checked on CALYPSO 2021 with **Compute** on an idle scratch plan, 2026-12-08).
