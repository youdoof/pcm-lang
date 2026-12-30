---
name: systemCallWithWait
group: System Access
task: Start other programs
description: Runs a program or a batch file in a program window and waits until it has finished.
calls:
  - systemCallWithWait(fileName)
arguments:
  - name: fileName
    type: String
    text: The executable file to run, such as `"C:\foo\bar.bat"`. It can be a batch file or a program.
labels: [Documented]
manual: p. 1-122
---

## Notes

- The program cannot read the measured data of the current measurement plan. If it has to, use [`systemCallForResultAccess`](/docs/reference/functions/systemCallForResultAccess.md).
