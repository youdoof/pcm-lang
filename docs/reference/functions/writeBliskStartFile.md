---
name: writeBliskStartFile
group: File Handling
task: CT and blade data
description: "Writes the start file for BLADE PRO."
calls:
  - writeBliskStartFile(bliskName)
arguments:
  - name: bliskName
labels: [Documented]
manual: p. 1-80
old_notes: "The file is `bliskstartup.xml`. Use the same `bliskName` as in `writeBliskFinishFile`. For a Turbine Blade element in a loop, call it in the presettings."
old_citation: "“PCM functions: File commands” (p. 1-80)"
---
