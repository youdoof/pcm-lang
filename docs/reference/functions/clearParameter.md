---
name: clearParameter
group: Measurement Functions
task: Work with parameters
description: "Deletes the named variables, or all variables that were not entered directly."
calls:
  - clearParameter([parameterName], ...)
arguments:
  - name: parameterName
labels: [Documented]
manual: p. 1-84
old_citation: "“PCM functions: Measurement-specific and measurement plan-specific functions” (p. 1-84)"
---

## Behavior

`clearParameter()` clears temporary values and normally keeps stored plan definitions. A plan configured to use older behavior can lose its stored plan definitions as well; that compatibility case is unverified (not verified on an installed 2021 build). The CALYPSO 2021 PCM manual says the no-argument call keeps parameters entered directly in the plan; see “PCM functions: Measurement-specific and measurement plan-specific functions” (`clearParameter`, p. 1-84).
