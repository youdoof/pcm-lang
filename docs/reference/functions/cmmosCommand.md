---
name: cmmosCommand
group: Undocumented functions
task: Run other code
description: Sends a command to the machine, where a wrong one can move it or change its settings.
calls:
  - cmmosCommand(command)
arguments:
  - name: command
    type: String
    text: A command of two letters.
labels: [Known from use]
warning: This sends commands straight to the machine's control software. A wrong one can move the machine or change its settings. Do not experiment with it.
---

## Notes

- `cmmosCommand` sends two-letter commands to the machine's control software. This site does not list them.
