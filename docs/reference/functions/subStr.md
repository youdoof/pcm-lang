---
name: subStr
group: String Handling
task: Search and cut Strings
description: Cuts a piece out of a String, from one position to another.
calls:
  - subStr(string, startIndex, endIndex)
arguments:
  - name: string
    type: String
    text: The String to cut from.
  - name: startIndex
    type: Number
    text: The position of the first character you want. The first character of `string` is number 1.
  - name: endIndex
    type: Number
    text: The position of the last character you want. That character is included.
returns:
  type: String
  text: The piece of `string`, with both end characters.
labels: [Documented, Observed in CALYPSO]
manual: p. 1-66
---

## Example

```pcm
foo = "abcdef"
display(subStr(foo, 2, 4))  // bcd
```

## Notes

- The third value is a position, not a length. With the same values, [`mid`](/docs/reference/functions/mid.md) can give a different piece: `mid("abcdef",2,4)` gave `bcde`.
- **Not verified:** What you get if `endIndex` is past the end of `string`.
