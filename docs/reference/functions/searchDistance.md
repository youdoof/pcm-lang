---
name: searchDistance
group: CMM Access
task: Position and movement
description: "Sets how far before the nominal point the probe starts to search."
calls:
  - searchDistance(distance)
arguments:
  - name: distance
labels: [Documented]
manual: p. 1-117
old_notes: "`distance` is in units of 0.1 mm: `searchDistance(10.000)` sets 1 mm. The setting lasts until another call replaces it or a reset cancels it."
old_citation: "“PCM functions: CMM-specific functions and travel commands” (p. 1-117)"
---
