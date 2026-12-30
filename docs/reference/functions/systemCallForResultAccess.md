---
name: systemCallForResultAccess
group: System Access
task: Start other programs
description: Starts an application that can read CALYPSO data, and waits until it has finished.
calls:
  - systemCallForResultAccess(command)
arguments:
  - name: command
    type: String
    text: An executable command that starts an `.exe` file.
labels: [Documented]
manual: pp. 1-121–1-122
---

## Notes

- Call [`openSocket`](/docs/reference/functions/openSocket.md) before it and [`closeSocket`](/docs/reference/functions/closeSocket.md) after it.
- While the application runs, CALYPSO does not go on with the measurement plan.
- **Documented:** The manual’s example (pp. 1-121–1-122) passes the command `WScript c:\temp\SimpleBasicTest.vbs`.
- **Documented:** [`systemCall`](/docs/reference/functions/systemCall.md) does not stop the CNC run, and [`systemCallWithWait`](/docs/reference/functions/systemCallWithWait.md) gives the program no access to CALYPSO data.
