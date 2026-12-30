---
name: writePointsCloudToFile
group: File Handling
task: Export results and points
description: Saves the points of a point cloud to a session file.
calls:
  - writePointsCloudToFile([pointCloud], fileName)
arguments:
  - name: pointCloud
    type: unknown
    text: The name of a point set or a graphic point set. If you leave it out, the current feature is used.
  - name: fileName
    type: String
    text: The file to write.
labels: [Documented]
manual: p. 1-82
---

## Notes

- Leave out `pointCloud` only in the [post settings](/docs/reference/where-code-goes.md#pre-settings-and-post-settings) of a point cloud or a graphic point cloud. The manual says it is practical nowhere else.
- **Not verified:** How you write the name of the point set, for example in quotes. The manual shows only a placeholder.
- **Not verified:** Which folder a bare file name goes to, and what happens if a file with that name already exists.
