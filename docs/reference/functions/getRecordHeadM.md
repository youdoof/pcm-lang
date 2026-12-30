---
name: getRecordHeadM
group: Protocol Access
task: Report header
description: Gives you the value of a printout header variable of the corresponding measurement.
calls:
  - getRecordHeadM(variable)
arguments:
  - name: variable
    type: String
    text: The name of the printout header variable.
returns:
  type: unknown
  text: The current value of the variable.
labels: [Documented]
manual: p. 1-124
---

## Notes

- **Not verified:** Which measurement is the corresponding one, and which type the value has. The manual does not say.
