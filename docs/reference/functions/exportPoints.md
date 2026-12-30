---
name: exportPoints
group: File Handling
task: Export results and points
description: Saves the points of a feature to a file.
calls:
  - exportPoints(feature, fileName)
arguments:
  - name: feature
    type: String
    text: The name of the feature.
  - name: fileName
    type: String
    text: The file to write, with a full path or a path that starts at the measurement plan's folder.
labels: [Documented]
manual: pp. 1-72–1-73
---

## Notes

- **Documented:** The file holds actual values and, if necessary, nominal values and deviations. The **Export Points** dialog of each feature sets the format and what the file holds.
- **Documented:** With the default settings you get a text file with actual values and normal vectors, in the base alignment, with contact points.
- **Not verified:** What happens if a file with that name already exists.
