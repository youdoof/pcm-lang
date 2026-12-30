---
name: positionRS
group: CMM Access
task: Position and movement
description: Moves the machine to a position in an alignment, which is the base alignment if you name none.
calls:
  - positionRS(x, y, z)
  - positionRS(x, y, z, alignment, stylus)
arguments:
  - name: x
    type: Number
    text: The X position in the alignment.
  - name: y
    type: Number
    text: The Y position in the alignment.
  - name: z
    type: Number
    text: The Z position in the alignment.
  - name: alignment
    type: unknown
    text: The alignment that `x`, `y` and `z` belong to. If you leave it out, it is the base alignment.
  - name: stylus
    type: unknown
    text: The stylus that goes to the position.
labels: [Documented]
manual: p. 1-116
warning: This moves the machine. Check that the path is clear. Run at a low speed, and keep a hand on the speed knob.
---

## Example

```pcm
// The next line moves the machine to X 10, Y 10 and Z 50
// in the base alignment.
// Uncomment the line below only if you know what you are doing.
// positionRS(10, 10, 50)
```

## Notes

- To move by a distance from where the probe is now, use [`stepRS`](/docs/reference/functions/stepRS.md). To give machine coordinates, use [`positionCMM`](/docs/reference/functions/positionCMM.md).
- **Not verified:** How to write the alignment and the stylus, such as a name in quotes. The manual shows no example of either.
