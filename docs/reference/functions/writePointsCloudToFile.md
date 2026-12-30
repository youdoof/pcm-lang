---
name: writePointsCloudToFile
group: File Handling
task: Export results and points
description: "Saves a point cloud to a session file."
calls:
  - writePointsCloudToFile([pointCloud], fileName)
arguments:
  - name: pointCloud
  - name: fileName
labels: [Documented]
manual: p. 1-82
old_notes: "Without `pointCloud`, the current feature is used, which only makes sense in the postsettings of a point cloud."
old_citation: "“PCM functions: File commands” (p. 1-82)"
---
