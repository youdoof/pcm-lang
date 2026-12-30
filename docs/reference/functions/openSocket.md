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

- Call it before [`systemCallForResultAccess`](/docs/reference/functions/systemCallForResultAccess.md), and close the channel afterwards with [`closeSocket`](/docs/reference/functions/closeSocket.md).
- **Documented:** The manual calls the channel the “CalypsoInterface”. For how to write the application that reads the data, it sends you to “Programmed access to measuring results” in the operating instructions for the base module.
