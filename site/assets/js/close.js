// Closes what covers the text. The browser itself closes the menu and the
// contents list with Esc or a click beside them.
/** @type {HTMLElement | null} */
const contents = document.querySelector("nav.contents");
contents?.addEventListener("click", (event) => {
  if (/** @type {Element} */ (event.target).closest("a")) {
    contents.hidePopover?.();
  }
});

// Esc closes the note of a badge, until the mouse or the focus comes back.
const boxes = document.querySelectorAll(".badge-box");
document.addEventListener("keydown", (event) => {
  if (event.key === "Escape") {
    boxes.forEach((box) => box.classList.add("closed"));
  }
});
for (const box of boxes) {
  for (const leaving of ["mouseenter", "mouseleave", "focusin", "focusout"]) {
    box.addEventListener(leaving, () => box.classList.remove("closed"));
  }
}
