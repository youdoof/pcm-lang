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
