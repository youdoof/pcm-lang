---
name: setRunID
group: Measurement Functions
task: Choose what runs, or stop
description: Selects the mini-plans for the CNC start and replaces the saved selection.
calls:
  - setRunID(groupName, ...)
arguments:
  - name: groupName
    type: String
    text: The name of a characteristic group. Add as many as you need.
labels: [Documented]
manual: pp. 1-108–1-109
---

## Example

```pcm
// Selects the mini-plans Foo and Bar
setRunID("Foo", "Bar")
```

## Notes

- All the mini-plans in one call run together.
- The guide [Let the operator choose what to run](/site/content/guides/choose-what-to-run.md) uses `setRunID` with a menu.
- **Not verified:** Whether the new selection counts for a run that has already started.
- **Not verified:** Whether `setRunID` wants the name of the mini-plan or of a characteristic group. The manual uses both words (p. 1-108).
