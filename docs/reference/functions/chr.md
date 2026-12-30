---
name: chr
group: String Handling
task: Character codes
description: Gives you the character that belongs to a code.
calls:
  - chr(code)
arguments:
  - name: code
    type: Number
    text: The code of the character you want.
returns:
  type: String
  text: The character.
labels: [Documented, Observed in CALYPSO]
manual: pp. 1-65–1-66
---

## Example

```pcm
display(chr(65))  // A
// Shows foo ± bar
display("foo " + chr(177) + " bar")
```

## Notes

**Observed in CALYPSO:** These codes gave characters that are hard to type in a *String*:

| Code | Character |
| --- | --- |
| 9 | tab |
| 34 | `"` |
| 176 | `°` |
| 177 | `±` |
| 181 | `µ` |
| 216 | `Ø` |

- **Observed in CALYPSO:** The manual calls the code an ASCII code, but `chr` goes further: the codes from 1 to 4096 gave the characters with those numbers in Unicode. For example, `chr(256)` gave `Ā`.
- **Observed in CALYPSO:** The codes from 128 to 159 gave control characters, not signs that you can print. So don't use `chr(128)` for `€`.
- **Observed in CALYPSO:** [`addToFile`](/docs/reference/functions/addToFile.md) wrote a `!` in place of each character from 128 to 159 and from 256 to 4096. [`addToFileUtf8`](/docs/reference/functions/addToFileUtf8.md) wrote the characters themselves.
- **Known from use:** [`asc`](/docs/reference/functions/asc.md) goes the other way: it gives you the code of a character.
- **Not verified:** What you get for `0`, or for a code above 4096.
