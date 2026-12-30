---
name: angle
group: Mathematical Functions
task: Angles in degrees
description: Turns an angle in degrees, minutes and seconds into decimal degrees.
calls:
  - angle(degrees, minutes, seconds)
arguments:
  - name: degrees
    type: Number
    text: The degrees of the angle.
  - name: minutes
    type: Number
    text: The minutes of the angle.
  - name: seconds
    type: Number
    text: The seconds of the angle.
returns:
  type: Number
  text: The angle in decimal degrees.
labels: [Documented, Observed in CALYPSO]
manual: p. 1-62
---

## Example

```pcm
// 1 degree, 30 minutes, 0 seconds
foo = angle(1, 30, 0)  // foo is now 1.5
display(foo)
```

## Notes

- **Observed in CALYPSO:** The call `text(angle(1, 30, 0))` gave `(3 / 2)`. If people will read the result, use [`formatL`](/docs/reference/functions/formatL.md).
- **Not verified:** Whether you can leave out `minutes` or `seconds`. The manual's syntax line shows one value, and the text below that table names all three.
- **Not verified:** How to write a negative angle.
