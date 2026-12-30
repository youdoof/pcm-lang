---
name: inquireParameterList
group: Input / Output
task: Ask the operator
description: "Lets the user enter several parameters in one list."
calls:
  - inquireParameterList(parameterName, comment, ...)
arguments:
  - name: parameterName
  - name: comment
repeats: 2
labels: [Documented]
manual: p. 1-69
old_notes: "Repeat the two together: a parameter name, then its comment, both as text. The dialog opens when the user selects the line in the settings and chooses **Calculate**."
old_citation: "“PCM functions: Input and output” (p. 1-69)"
---
