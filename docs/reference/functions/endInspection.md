---
name: endInspection
group: Measurement Functions
task: Choose what runs, or stop
description: Ends the run after the current feature or characteristic, and creates the reports.
calls:
  - endInspection()
labels: [Documented, Known from use]
manual: p. 1-86
---

## Example

```pcm
if getActual("Foo").diameter > 10 then
    // finish this one, make the reports and stop
    endInspection()
endif
```

## Notes

- **Documented:** To stop at once, without reports, use [`cncBreak`](/docs/reference/functions/cncBreak.md) (2021 manual, p. 1-25).
- **Known from use:** At the end of the run, the machine drives to the clearance cube.
- **Observed in CALYPSO:** `endInspection("BOGUS")`, with something in the brackets, gave `9999`, and the script continued. Keep the brackets empty.
- **Not verified:** What `endInspection()` does when you try it with **Compute**.
