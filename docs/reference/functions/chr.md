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

**Observed in CALYPSO:** Use `chr` for a character that you can't type on your keyboard. These are some codes that you may need:

| Code | Character |
| --- | --- |
| 9 | tab |
| 34 | `"` |
| 176 | `°` |
| 177 | `±` |
| 181 | `µ` |
| 216 | `Ø` |

- **Observed in CALYPSO:** The manual calls the code an ASCII code, but it goes further: from 1 to 4096, each code gave the character with that number in Unicode. For example, `chr(256)` gave `Ā`.
- **Observed in CALYPSO:** The codes from 128 to 159 give control characters, not signs. `chr(128)` is not `€`.
- **Known from use:** [`asc`](/docs/reference/functions/asc.md) goes the other way: it gives you the code of a character.
- **Not verified:** What you get for `0`, or for a code above 4096.
