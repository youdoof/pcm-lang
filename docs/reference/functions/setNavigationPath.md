---
name: setNavigationPath
group: CMM Access
task: Styli and probes
description: Sets the travel path to or from the transfer point of the stylus system changer.
calls:
  - setNavigationPath(direction, path)
arguments:
  - name: direction
    type: String
    text: "`\"fromProbeChange\"` for the way from the transfer point, or `\"toProbeChange\"` for the way to it."
  - name: path
    type: String
    text: The name of a path that is already defined.
labels: [Documented]
manual: p. 1-118
---

## Notes

- If no path has the name you give, CALYPSO works out the path itself. Check the spelling, or the machine may take a different path from yours.
