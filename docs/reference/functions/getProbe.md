---
name: getProbe
group: CMM Access
task: Styli and probes
description: "One property of a stylus."
calls:
  - getProbe([stylus], [plate]).attribute
arguments:
  - name: stylus
  - name: plate
labels: [Documented]
manual: p. 1-110
old_notes: "The manual’s syntax line shows both names as required, but its text lets you omit the current stylus name, and its examples (p. 1-111) call `getProbe()` and `getProbe(\"probe_+Y\")`. No example gives a plate without a stylus."
old_citation: "“PCM functions: CMM-specific functions and travel commands” (p. 1-110)"
---
