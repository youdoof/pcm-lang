---
name: writeCurveDistanceAsPlaneToFile
group: File Handling
task: Export results and points
description: Writes the distances of a curve distance characteristic to a file, as the points of a virtual plane.
calls:
  - writeCurveDistanceAsPlaneToFile(characteristic, axis, fileName)
arguments:
  - name: characteristic
    type: String
    text: The name of the curve distance characteristic.
  - name: axis
    type: Number
    text: "The axis that gets the distances: `1` for X, `2` for Y, `3` for Z."
  - name: fileName
    type: String
    text: The file to write.
labels: [Documented]
manual: pp. 1-80–1-81
---

## Notes

- **Documented:** The distances belong to the nominal points of the inner curve. The calculation method is the one set in the characteristic.
- **Documented:** For each point, the chosen axis gets the curve distance. The other two coordinates are those of the nominal point on the inner curve.
- **Not verified:** Which folder a bare file name goes to. The manual's example gives a full path.
- **Not verified:** What happens if a file with that name already exists.
