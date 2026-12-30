---
name: openSocket
group: System Access
task: Share data with other programs
description: Opens the channel through which another application takes measurement data from CALYPSO.
calls:
  - openSocket()
labels: [Documented]
manual: p. 1-121
---

## Notes

- It is used together with [`systemCallForResultAccess`](/docs/reference/functions/systemCallForResultAccess.md). Close the channel afterwards with [`closeSocket`](/docs/reference/functions/closeSocket.md).
- **Documented:** The manual calls the channel the “CalypsoInterface”. For how to write the application that reads the data, it points to “Programmed access to measuring results” in the manual for the base module.
