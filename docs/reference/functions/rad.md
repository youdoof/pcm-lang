---
name: rad
group: Mathematical Functions
task: Angles in radians
description: Turns an angle in degrees into radians.
calls:
  - rad(degrees)
arguments:
  - name: degrees
    type: Number
    text: The angle, in degrees.
returns:
  type: Number
  text: The same angle, in radians.
labels: [Documented, Observed in CALYPSO]
manual: p. 1-62
---

## Example

```pcm
foo = rad(180)
display(foo)  // about 3.14159
```

## Notes

- To go the other way, from radians to degrees, use [`deg`](/docs/reference/functions/deg.md).
- **Observed in CALYPSO:** `text(rad(180))` gave `3.1415926535898d`, with a `d` at the end. If people will read the number, use [`formatL`](/docs/reference/functions/formatL.md).
