---
name: setInspectionDrivingSpeed
group: CMM Access
task: Position and movement
description: Sets the speed for travel between features.
calls:
  - setInspectionDrivingSpeed(speed)
arguments:
  - name: speed
    type: Number
    text: The speed in mm/s.
labels: [Documented]
manual: p. 1-118
---

## Notes

- You can't go faster than the speed set at CNC start. A higher number doesn't change that.
- It doesn't change the speed settings of the individual features.
