---
name: writeActualsToFile
group: File Handling
task: Export results and points
description: Saves the filtered actual values of a characteristic to a file and tells you whether that worked.
calls:
  - writeActualsToFile([characteristic], surfacePoints, [alignment], fileName)
  - writeActualsToFile([characteristic], fileName)
arguments:
  - name: characteristic
    type: String
    text: The name of the characteristic. If you leave it out, the current characteristic is used.
  - name: surfacePoints
    type: Boolean
    text: "`true` writes surface points, `false` writes stylus center points. If you leave it out, you get stylus center points."
  - name: alignment
    type: unknown
    text: The alignment to use. You can give it only after `surfacePoints`. If you leave it out, the base alignment is used.
  - name: fileName
    type: String
    text: The file to write.
returns:
  type: Boolean
  text: "`true` as soon as the file is saved, `false` otherwise."
labels: [Documented]
manual: pp. 1-78–1-79
---

## Notes

- **Documented:** Each line of the file holds the coordinates and the nominal vector of a point, the stylus radius and a status. A status that is not `0` marks an outlier.
- **Documented:** For a Curve Form characteristic, give only its name and the file name. You get surface points, in the coordinate system of the curve.
- **Not verified:** How you write `alignment`, for example as a name in quotes. No example in the manual uses it.
- **Not verified:** Which folder a bare file name goes to. The manual's examples give a full path.
- **Not verified:** What happens if a file with that name already exists.
