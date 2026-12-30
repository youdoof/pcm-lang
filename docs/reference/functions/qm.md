---
name: qm
group: String Handling
task: Join and build Strings
description: Gives you a double quotation mark as a String.
calls:
  - qm()
returns:
  type: String
  text: One double quotation mark.
labels: [Documented, Observed in CALYPSO]
manual: p. 1-66
---

## Example

```pcm
foo = qm() + "bar" + qm()
display(foo)  // "bar"
```

## Notes

- **Observed in CALYPSO:** `qm()` is the same as `chr(34)`: `qm() == chr(34)` gave `true`.
- **Observed in CALYPSO:** Inside a *String* you can also write the quotation mark twice. `"say ""hi"""` gave `say "hi"`.
