// A button on each code block that copies its text.
const status = document.createElement("p");
status.className = "unseen";
status.setAttribute("role", "status"); // read aloud when its text changes
document.body.append(status);

for (const block of document.querySelectorAll("main pre")) {
  const button = document.createElement("button");
  button.type = "button";
  button.className = "copy";
  button.textContent = "Copy";

  const box = document.createElement("div");
  box.className = "code-box";
  block.replaceWith(box);
  box.append(block, button);

  /** @type {ReturnType<typeof setTimeout> | undefined} */
  let timer;
  button.addEventListener("click", async () => {
    let result = "Copied";
    try {
      await navigator.clipboard.writeText(block.textContent);
    } catch {
      // The browser refused: the reader can copy the selection.
      getSelection()?.selectAllChildren(block.querySelector("code") ?? block);
      result = "Selected";
    }
    button.textContent = result;
    status.textContent = result;
    clearTimeout(timer);
    timer = setTimeout(() => {
      button.textContent = "Copy";
      status.textContent = "";
    }, 2000);
  });
}
