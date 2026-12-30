---
name: systemCallIcon
group: System Access
task: Start other programs
description: Runs a program or a batch file, minimized to an icon, and waits until it has finished.
calls:
  - systemCallIcon(fileName)
arguments:
  - name: fileName
    type: String
    text: The executable file to run, such as `"C:\foo\bar.bat"`. It can be a batch file or a program.
labels: [Documented]
manual: p. 1-122
---

## Notes

- The program cannot read the measured data of the current measurement plan. If it has to, use [`systemCallForResultAccess`](/docs/reference/functions/systemCallForResultAccess.md).
