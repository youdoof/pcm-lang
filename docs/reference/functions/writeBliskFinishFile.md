---
name: writeBliskFinishFile
group: File Handling
task: CT and blade data
description: "Writes the finish file for BLADE PRO."
calls:
  - writeBliskFinishFile(bliskName)
arguments:
  - name: bliskName
labels: [Documented]
manual: p. 1-80
old_notes: "The file is `bliskfinish.xml`. Use the same `bliskName` as in `writeBliskStartFile`. For a Turbine Blade element in a loop, call it in the postsettings."
old_citation: "“PCM functions: File commands” (p. 1-80)"
---
