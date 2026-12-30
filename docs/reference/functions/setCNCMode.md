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
    text: "`\"manual\"` for manual travel, or `\"cnc\"` for CNC travel."
labels: [Documented]
manual: p. 1-117
---
