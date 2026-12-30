---
name: saveViewToFile
group: File Handling
task: Export results and points
description: Saves a stored CAD view as a JPEG file.
calls:
  - saveViewToFile(viewName, fileName)
arguments:
  - name: viewName
    type: unknown
    text: The name of the CAD view.
  - name: fileName
    type: String
    text: The file to write.
labels: [Documented]
manual: p. 1-76
---

## Notes

- **Documented:** Store the view first, with **CAD** > **View** > **Save View**.
- **Not verified:** How you write the view name, for example in quotes. The manual shows only a placeholder.
- **Not verified:** Which name the file gets. The manual's text says it takes the view's name, but its syntax line has a separate file name.
- **Not verified:** Which folder a bare file name goes to, and what happens if a file with that name already exists.
