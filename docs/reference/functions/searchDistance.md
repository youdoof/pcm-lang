---
name: searchDistance
group: CMM Access
task: Position and movement
description: Sets how far the probe searches before it reaches the nominal point.
calls:
  - searchDistance(distance)
arguments:
  - name: distance
    type: Number
    text: The search distance in units of 0.1 mm, so `10` means 1 mm.
labels: [Documented]
manual: p. 1-117
---

## Notes

- The number is in tenths of a millimeter, not in millimeters: `searchDistance(60)` sets 6 mm.
- The setting stays until another call replaces it, or a reset cancels it. A reset is when the stop light goes from green to red and back to green.
