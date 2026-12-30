// Scrolls the side list to the entry of the page.
const menu = /** @type {HTMLElement} */ (document.querySelector("nav.menu"));
const list = /** @type {HTMLElement} */ (menu.querySelector(".menu-list"));
const own = list.querySelector('[aria-current="page"]');

/** Puts the page's own entry in the middle of the list. The page itself stays where it is, which scrollIntoView does not promise. */
function showOwn() {
  const shown = list.getBoundingClientRect();
  const place = own?.getBoundingClientRect();
  if (place && shown.height > 0) {
    list.scrollTop += place.top + place.height / 2 - (shown.top + shown.height / 2);
  }
}

showOwn();
// On a narrow window the list has no size until it opens.
menu.addEventListener("toggle", (event) => {
  if (/** @type {ToggleEvent} */ (event).newState === "open") {
    showOwn();
  }
});
