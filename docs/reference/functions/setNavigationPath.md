---
name: setNavigationPath
group: CMM Access
task: Styli and probes
description: "Chooses the travel path to or from the stylus system changer."
calls:
  - setNavigationPath(direction, path)
arguments:
  - name: direction
  - name: path
labels: [Documented]
manual: p. 1-118
old_notes: "`direction` is `\"fromProbeChange\"` or `\"toProbeChange\"`; `path` is the name of a defined path. If no path has that name, CALYPSO determines the path itself."
old_citation: "“PCM functions: CMM-specific functions and travel commands” (p. 1-118)"
---
