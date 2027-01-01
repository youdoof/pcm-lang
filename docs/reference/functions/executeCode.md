---
name: executeCode
group: Undocumented functions
task: Run other code
description: Runs a String as code that can change anything in CALYPSO, the machine included.
calls:
  - executeCode(code)
arguments:
  - name: code
    type: String
    text: The code to run. It is not PCM.
labels: [Known from use]
warning: This code can change anything in CALYPSO, including your measurement plan, your stylus data and the machine. A mistake might also cost you your software warranty among other things. Do not use it unless you know exactly what the code does.
---

## Notes

- `executeCode` runs a *String* as code that is not PCM. Proceed with extreme caution.
