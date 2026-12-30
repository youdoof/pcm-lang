---
name: asc
group: String Handling
task: Character codes
description: Gives you the code of a character, as a Number.
calls:
  - asc(character)
arguments:
  - name: character
    type: String
    text: The character you want the code of.
returns:
  type: Number
  text: The code of the character.
labels: [Documented, Observed in CALYPSO]
manual: pp. 1-65–1-66
---

## Example

```pcm
display(asc("A"))  // 65
```

## Common mistake

```pcm
// Wrong, if you want the Number 8
foo = asc("8")  // 56

// Right
foo = val("8")  // 8
```

`asc` gives the code of the character `8`. To turn a *String* of digits into a *Number*, use [`val`](/docs/reference/functions/val.md).

## Notes

- **Known from use:** `asc("±")` gives `177`.
- **Known from use:** [`chr`](/docs/reference/functions/chr.md) goes the other way: it turns the code back into the character.
- **Not verified:** What you get if the *String* holds more than one character, or none.
