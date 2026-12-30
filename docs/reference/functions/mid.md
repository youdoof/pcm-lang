---
name: mid
group: String Handling
task: Search and cut Strings
description: Cuts a number of characters out of a String, from a start position.
calls:
  - mid(string, startIndex, [length])
arguments:
  - name: string
    type: String
    text: The String to cut from.
  - name: startIndex
    type: Number
    text: The position of the first character you want. The first character of `string` is number 1.
  - name: length
    type: Number
    text: How many characters you want. If you leave it out, you get everything up to the end.
returns:
  type: String
  text: The piece of `string`.
labels: [Documented, Observed in CALYPSO]
manual: pp. 1-65–1-66
---

## Example

```pcm
foo = "abcdef"
display(mid(foo, 2, 3))  // bcd
display(mid(foo, 4))     // def
```

## Common mistake

```pcm
// Wrong, if you want characters 2 to 4
foo = mid("abcdef", 2, 4)  // bcde

// Right
foo = subStr("abcdef", 2, 4)  // bcd
```

The third value of `mid` is a length, not an end position. If you know the end position, use [`subStr`](/docs/reference/functions/subStr.md).

## Notes

- **Observed in CALYPSO:** If `length` goes past the end, you get what is there: `mid("abc",2,10)` gave `bc`.
