---
name: getWD
group: File Handling
task: Find folders and files
description: Gives the current directory.
calls:
  - getWD()
returns:
  type: String
  text: The path of the current directory.
labels: [Documented, Observed in CALYPSO]
manual: p. 1-73
---

## Example

```pcm
foo = getWD()
display(foo)  // the current directory, as a full path
```

## Notes

- **Observed in CALYPSO:** In one run, `getWD()` gave a full path that started with `C:\ProgramData\Zeiss` and ended in `users\USER\`, with a `\` at the end. Your path will differ.
- **Documented:** File functions such as [`addToFile`](/docs/reference/functions/addToFile.md) use the current directory for a path that has no drive name (2021 manual, p. 1-71).
- **Documented:** A file name alone, such as `"foo.txt"`, means a file in the folder of the measurement plan, not in the current directory (p. 1-71).
- **Not verified:** Which folder the current directory is on your computer, and whether it can change. The manual gives only the name "current directory". Show the path with `display` before you use it.
