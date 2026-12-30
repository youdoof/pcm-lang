---
name: executeWS
group: Undocumented functions
task: Run other code
description: Runs a file as code that can change anything in CALYPSO, the machine included.
calls:
  - executeWS(file)
arguments:
  - name: file
    type: unknown
    text: The file to run. Its code is not PCM.
labels: [Known from use]
warning: This code can change anything in CALYPSO, including your measurement plan, your stylus data and the machine. A mistake might also cost you your software warranty. Do not use it unless you know exactly what the code does.
---

## Notes

- `executeWS` runs the contents of a file as code in the language CALYPSO itself is written in. That is not PCM.
- **Not verified:** How to name the file, for example as a *String* with its full path.
