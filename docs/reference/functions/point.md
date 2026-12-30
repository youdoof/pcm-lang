---
name: point
group: Mathematical Functions
task: Points and vectors
description: Gives you a point from its coordinates, with a normal vector if you add one.
calls:
  - point(x, y, z)
  - point(x, y, z, normalX, normalY, normalZ)
arguments:
  - name: x
    type: Number
    text: The x coordinate.
  - name: y
    type: Number
    text: The y coordinate.
  - name: z
    type: Number
    text: The z coordinate.
  - name: normalX
    type: Number
    text: The x part of the normal vector. Give all three parts or none.
  - name: normalY
    type: Number
    text: The y part of the normal vector.
  - name: normalZ
    type: Number
    text: The z part of the normal vector.
returns:
  type: Point
  text: The point.
labels: [Documented]
manual: p. 1-65
---

## Example

```pcm
foo = point(10, 20, 5, 0, 0, 1)
display(foo.x)   // 10
display(foo.nz)  // 1
```

## Notes

- **Documented:** The normal vector must have the length 1 (p. 1-11). `0, 0, 1` has it, `0, 0, 5` does not.
- **Documented:** Read the coordinates with `.x`, `.y` and `.z`, and the normal vector with `.nx`, `.ny` and `.nz` (p. 1-12).
- **Not verified:** What the normal vector of a point is if you leave it out.
- **Not verified:** What you get from five numbers. A table in the manual has two such calls (p. 1-5), and both may be misprints.
