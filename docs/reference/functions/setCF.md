---
name: setCF
group: Measurement Functions
task: Choose what runs, or stop
description: Replaces the scope of measurement with the characteristics you give.
calls:
  - setCF(characteristicName, ...)
  - setCF(list)
arguments:
  - name: characteristicName
    type: String
    text: A characteristic or a group of characteristics. Add as many as you need, with commas between them.
  - name: list
    type: List
    text: A List of those names.
labels: [Documented]
manual: p. 1-101
---

## Notes

- Everything that was selected before is replaced. To keep it and add more, use [`addCF`](/docs/reference/functions/addCF.md).
- **Not verified:** Where in a measurement plan the call has to stand to take effect.
