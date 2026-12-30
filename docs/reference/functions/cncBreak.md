---
name: cncBreak
group: CMM Access
task: Run state
description: Stops the CNC run without creating printouts.
calls:
  - cncBreak()
labels: [Documented, Known from use]
manual: p. 1-109
---

## Example

```pcm
foo = inquireList("Go on?", "yes", "no")
if foo <> "yes" then
    // also stops the run if the operator clicks Cancel
    cncBreak()
endif
```

## Notes

- The stop light turns red.
- **Documented:** The CMM stops and no printouts are created (p. 1-25).
- **Documented:** If you want the reports, use [`endInspection`](/docs/reference/functions/endInspection.md). It finishes the current feature or characteristic first (p. 1-86).
- **Known from use:** The CMM stops at once and does not drive to the clearance cube.
