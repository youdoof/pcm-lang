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

- It is used together with [`systemCallForResultAccess`](/docs/reference/functions/systemCallForResultAccess.md), after [`openSocket`](/docs/reference/functions/openSocket.md) has opened the channel.
- **Documented:** The manual calls the channel the “CalypsoInterface”. For how to write the application that reads the data, it points to “Programmed access to measuring results” in the manual for the base module.
