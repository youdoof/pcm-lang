---
name: cncBreak
group: CMM Access
task: Run state
description: Breaks off the CNC run. You get no printouts.
calls:
  - cncBreak()
labels: [Documented, Known from use]
manual: p. 1-109
---

## Example

```pcm
foo = inquireList("Go on?", "yes", "no")
if foo <> "yes" then
    cncBreak()  // breaks off the CNC run
endif
```

## Notes

- **Documented:** The CNC run is broken off and the stop light turns red (p. 1-109).
- **Documented:** While `cncBreak` is processed, the CMM stops, and no printouts are generated (p. 1-25).
- **Documented:** If you want the reports, use [`endInspection`](/docs/reference/functions/endInspection.md). It finishes the current feature or characteristic first (p. 1-86).
- **Known from use:** The CMM stops at once and does not drive to the clearance cube.
