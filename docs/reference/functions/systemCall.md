---
name: systemCall
group: System Access
task: Start other programs
description: Starts a program or a batch file, and CALYPSO carries on without waiting for it.
calls:
  - systemCall(fileName)
arguments:
  - name: fileName
    type: String
    text: The executable file to run, such as a batch file or a program.
labels: [Documented]
manual: p. 1-121
---

## Notes

- A CNC run continues while the file runs.
- If a later line needs what the program does, use [`systemCallWithWait`](/docs/reference/functions/systemCallWithWait.md), which waits for it.
