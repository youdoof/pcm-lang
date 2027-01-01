---
name: positionCMM
group: CMM Access
task: Position and movement
description: Moves the machine to a position in machine coordinates, ignoring the clearance planes.
calls:
  - positionCMM(machineX, machineY, machineZ)
  - positionCMM(machineX, machineY, machineZ, axis1, axis2, axis3)
arguments:
  - name: machineX
    type: Number
    text: The X position in machine coordinates, in millimeters.
  - name: machineY
    type: Number
    text: The Y position in machine coordinates, in millimeters.
  - name: machineZ
    type: Number
    text: The Z position in machine coordinates, in millimeters.
  - name: axis1
    type: String
    text: "The axis that moves first: `\"X\"`, `\"Y\"` or `\"Z\"`. If you name no axes, the machine moves in Z first, then in Y, then in X."
  - name: axis2
    type: String
    text: The axis that moves second.
  - name: axis3
    type: String
    text: The axis that moves last.
labels: [Documented]
manual: pp. 1-115–1-116
warning: This moves the machine. It ignores clearance planes, and it does not know your base alignment or your clearance cube. Run at a low speed, and keep a hand on the speed knob.
---

## Example

```pcm
display(getPositionCMM())  // where the probe is now

// The next line moves the machine to X 400, Y -150, Z -250
// (in mm), in Z first, then in Y, then in X.
// Uncomment the line below only if you know what you are doing.
// positionCMM(400, -150, -250)

// The next line moves the machine there, in Y first, then in Z,
// then in X.
// Uncomment the line below only if you know what you are doing.
// positionCMM(450, -200, -300, "Y", "Z", "X")
```

## Notes

- Name all three axes or none.
- **Known from use:** The position is where the tip of the active stylus goes. The manual says only "the probe".
- **Known from use:** The numbers are millimeters, even if the measurement plan uses inches.
- **Not verified:** Whether the machine finishes one axis before it starts the next. The manual gives the order of the axes, but it also says that the probe moves directly to the position.
- **Not verified:** Whether the numbers from [`getPositionCMM`](/docs/reference/functions/getPositionCMM.md) can go back into `positionCMM` as they are. In a plan that uses inches they may be inches, and they may belong to a point other than the stylus tip.
- **Not verified:** What the machine does if you name only one or two axes.
