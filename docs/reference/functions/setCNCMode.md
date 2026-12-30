---
name: setCNCMode
group: CMM Access
task: Run state
description: Switches the CMM between manual travel and CNC travel.
calls:
  - setCNCMode(mode)
arguments:
  - name: mode
    type: String
    text: "`\"manual\"` or `\"cnc\"`."
labels: [Documented]
manual: p. 1-117
---
