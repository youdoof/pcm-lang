---
name: inquireList
group: Input / Output
task: Ask the operator
description: Shows a menu and gives you the item the operator chooses.
calls:
  - inquireList(title, item, ...)
arguments:
  - name: title
    type: String
    text: The title of the menu.
  - name: item
    type: String
    text: The items to choose from. Add as many as you need, with commas between them.
returns:
  type: String
  text: The text of the chosen item. You get `""` if the operator clicks Cancel, or clicks OK without choosing.
labels: [Documented, Known from use]
manual: pp. 1-67–1-68
---

## Example

```pcm
foo = inquireList("Pick one", "bar", "baz")
display(foo)  // the item you chose, such as baz
```

## Notes

- Check for `""` before you use the answer: the operator can leave the menu without choosing an item.
- **Documented:** The manual's example (p. 1-68) has a comma after the last item. Its syntax line has none.
- **Known from use:** An item can also be a *Number*, a *Boolean* or a *List*.
- **Not verified:** A *Number* item, such as `5`, may come back as a *Number* and not as a *String*.
