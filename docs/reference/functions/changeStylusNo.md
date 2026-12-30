---
name: changeStylusNo
group: Undocumented functions
task: Styli
description: Makes another stylus tip the active one, chosen by its number.
calls:
  - changeStylusNo(number)
arguments:
  - name: number
    type: Number
    text: The number of the stylus to make active.
labels: [Known from use]
warning: This changes the active stylus tip. The next movement and measurement use the new one.
---

## Example

```pcm
// The next line changes the active stylus tip to number 2.
// Uncomment the line below only if you know what you are doing.
// changeStylusNo(2)
```

## Notes

- **Not verified:** Whether you can also give the name of a stylus in place of its number.
