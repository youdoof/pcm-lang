---
name: ord
group: Mathematical Functions
task: Round and convert numbers
description: "Turns a Boolean into a Number: 1 for true, 0 for false."
calls:
  - ord(boolean)
arguments:
  - name: boolean
    type: Boolean
    text: A true or false value, such as a comparison.
returns:
  type: Number
  text: "`1` for true, `0` for false."
labels: [Documented, Observed in CALYPSO]
manual: p. 1-64
---

## Example

```pcm
foo = 3
bar = 8
// only bar is larger than 5, so baz is now 1
baz = ord(foo > 5) + ord(bar > 5)
display(baz)
```

## Notes

- Add up several `ord` calls, as above, to count how many conditions are true.
