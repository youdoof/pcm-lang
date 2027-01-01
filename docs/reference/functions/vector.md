---
name: vector
group: Mathematical Functions
task: Points and vectors
description: Gives you a vector with the x, y and z values that you give.
calls:
  - vector(x, y, z)
arguments:
  - name: x
    type: Number
    text: The x value of the vector.
  - name: y
    type: Number
    text: The y value of the vector.
  - name: z
    type: Number
    text: The z value of the vector.
returns:
  type: Vector
  text: A vector with these x, y and z values.
labels: [Documented]
manual: p. 1-65
---

## Example

```pcm
foo = vector(10, 12, 0)
display(foo.y)  // 12
```

## Notes

- **Documented:** Read the values with `.x`, `.y` and `.z` (p. 1-12).
- **Documented:** A vector and a point are two different kinds of value (p. 1-10). For a point, use [`point`](/docs/reference/functions/point.md).
