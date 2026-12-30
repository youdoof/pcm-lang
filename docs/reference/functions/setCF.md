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
    text: The name of a characteristic or of a group of characteristics. Add as many as you need, with commas between them.
  - name: list
    type: List
    text: A List of those names.
labels: [Documented]
manual: p. 1-101
---

## Notes

- Your characteristics replace all that were selected before. To keep those and add more, use [`addCF`](/docs/reference/functions/addCF.md).
- **Not verified:** Where the call has to stand to take effect. The manual does not say.
