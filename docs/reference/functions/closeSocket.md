---
name: closeSocket
group: System Access
task: Share data with other programs
description: Closes the channel through which another application takes measurement data from CALYPSO.
calls:
  - closeSocket()
labels: [Documented]
manual: p. 1-119
---

## Notes

- Call it after [`systemCallForResultAccess`](/docs/reference/functions/systemCallForResultAccess.md), to close the channel that [`openSocket`](/docs/reference/functions/openSocket.md) opened.
- **Documented:** The manual calls the channel the “CalypsoInterface”. For how to write the application that reads the data, it sends you to “Programmed access to measuring results” in the operating instructions for the base module.
