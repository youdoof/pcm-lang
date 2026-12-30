---
name: getRecHdForFil
group: Protocol Access
task: Report header
description: Gives you the value of a printout header variable in a form you can use in a file name.
calls:
  - getRecHdForFil(variable)
arguments:
  - name: variable
    type: String
    text: The name of the printout header variable, such as `"dateshort"`.
returns:
  type: String
  text: The value of the variable. Characters that are forbidden or unwanted in a file name are replaced with permitted ones.
labels: [Documented]
manual: p. 1-123
---

## Notes

- **Documented:** In the manual’s example, `dateshort` has the English value `3/15/07`. In a file name, its slashes would create subfolders that you did not want. `getRecHdForFil` gives `3_15_07`.
- If the value does not go into a file name, use [`getRecordHead`](/docs/reference/functions/getRecordHead.md).
