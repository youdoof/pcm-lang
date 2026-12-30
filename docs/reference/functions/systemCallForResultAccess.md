---
name: systemCallForResultAccess
group: System Access
task: Start other programs
description: "Runs a command and waits for it, while the started application can read CALYPSO data."
calls:
  - systemCallForResultAccess(command)
arguments:
  - name: command
labels: [Documented]
manual: p. 1-121
old_notes: "Use it between `openSocket` and `closeSocket`."
old_citation: "“PCM functions: System Commands” (p. 1-121)"
---
