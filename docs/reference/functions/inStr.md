---
name: inStr
group: String Handling
task: Search and cut Strings
description: Finds one String inside another and gives you its position.
calls:
  - inStr([startIndex], string, search)
arguments:
  - name: startIndex
    type: Number
    text: The position after which the search starts. If you leave it out, the search starts at the first character.
  - name: string
    type: String
    text: The String to search in.
  - name: search
    type: String
    text: The String to look for.
returns:
  type: Number
  text: The position of the first match. It is always counted from the first character of `string`, also with `startIndex`.
labels: [Documented, Observed in CALYPSO]
manual: pp. 1-65–1-66
---

## Example

```pcm
foo = "abcabc"
display(inStr(foo, "bc"))     // 2
display(inStr(4, foo, "bc"))  // 5
```

## Common mistake

```pcm
// Wrong
display(inStr("abcabc", "bc", 4))  // 9999

// Right
display(inStr(4, "abcabc", "bc"))  // 5
```

`startIndex` comes first. In the last place, as in the wrong line, it gave `9999`. That looks like a position, but it is not one.

## Notes

- **Observed in CALYPSO:** If there is no match, you get `0`, not `9999`: `inStr("abc","z")` gave `0`. Check for `0` before you use the position.
- **Known from use:** CALYPSO's own help shows `string` and `search` the wrong way round. The order on this page is the manual's, and it is the right one.
- **Not verified:** Whether a match that begins exactly at `startIndex` is found. The manual says the search looks after that character.
