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
  text: The value, with characters that a file name should not have replaced.
labels: [Documented]
manual: p. 1-123
---

## Notes

- **Documented:** The manual’s example: `dateshort` has the value `3/15/07`, and the slashes would create folders by accident. `getRecHdForFil` gives `3_15_07`.
- For a value that does not go into a file name, the manual has [`getRecordHead`](/docs/reference/functions/getRecordHead.md).
