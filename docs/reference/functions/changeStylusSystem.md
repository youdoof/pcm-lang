---
name: changeStylusSystem
group: Undocumented functions
task: Styli
description: Changes the stylus system, which can move the machine.
calls:
  - changeStylusSystem(name)
arguments:
  - name: name
    type: String
    text: The name of the stylus system you want.
returns:
  type: Number
  text: "`0` if the change works, `9999` if it does not."
labels: [Known from use]
warning: This moves the machine if the stylus system is in the rack. Check that the path is clear. Run at a low speed, and keep a hand on the speed knob.
---

## Example

```pcm
// The next line changes to the stylus system foo and can move the
// machine. It shows 0, or 9999 if the change does not work.
// Uncomment the line below only if you know what you are doing.
// display(changeStylusSystem("foo"))
```

## Notes

- If the stylus system is in the rack, the change is automatic. If it is not, you change it by hand.
- To see what is in the rack, use [`getRackPorts`](/docs/reference/functions/getRackPorts.md).
- **Not verified:** What you get back if that stylus system is already the active one.
