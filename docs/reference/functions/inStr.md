# inStr

## Example

```pcm
// Search the whole text
first = inStr("abcdef", "cd")

// Start at the fourth character
later = inStr(4, "abcabc", "bc")
```

**Observed in CALYPSO:** the first call returns `3` and the second returns `5` (checked on CALYPSO 2021 with **Compute** on an idle scratch plan, 2026-12-08). Both results count from the first character of the text.
