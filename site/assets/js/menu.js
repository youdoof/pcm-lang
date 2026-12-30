// The side list: scrolls it to the entry of the page, and narrows it to the
// names that hold what stands in the search box. The key / leads to that box.
const menu = /** @type {HTMLElement} */ (document.querySelector("nav.menu"));
const list = /** @type {HTMLElement} */ (menu.querySelector(".menu-list"));
const input = /** @type {HTMLInputElement} */ (menu.querySelector("input[type=search]"));
const noMatch = /** @type {HTMLElement} */ (list.querySelector(".no-match"));
const own = list.querySelector('[aria-current="page"]');

/** Puts the page's own entry in the middle of the list. The page itself stays where it is, which scrollIntoView does not promise. */
function showOwn() {
  const shown = list.getBoundingClientRect();
  const place = own?.getBoundingClientRect();
  if (place && place.height > 0 && shown.height > 0) {
    list.scrollTop += place.top + place.height / 2 - (shown.top + shown.height / 2);
  }
}

/**
 * An entry of the list: its name in small letters, the box that opens and closes
 * what stands below it, and that.
 * @typedef {{ item: HTMLElement, name: string, box: Element | null, below: Entry[] }} Entry
 */

/** @param {Element} parent @returns {Entry[]} */
function entriesIn(parent) {
  const items = /** @type {HTMLElement[]} */ ([...parent.querySelectorAll(":scope > ul > li")]);
  return items.map((item) => {
    const box = item.querySelector(":scope > details");
    const label = /** @type {Element} */ ((box ?? item).querySelector(":scope > :is(a, summary, span)"));
    // "Overview" is found by the name of its group. A function's name is in <code>, without its mark.
    const name = label.matches(".overview") ? "" : (label.querySelector("code") ?? label).textContent;
    return { item, name: name.toLowerCase(), box, below: entriesIn(box ?? item) };
  });
}

const entries = entriesIn(list);
/** What was open before the list was narrowed. @type {Map<Element, boolean> | undefined} */
let before;

/**
 * Shows the entries whose name holds all the words, with what they stand in, and
 * opens that. What stands below such a name stays too. Returns whether there is one.
 * @param {Entry[]} some
 * @param {string[]} words
 * @param {boolean} keep
 * @returns {boolean}
 */
function show(some, words, keep) {
  let found = false;
  for (const { item, name, box, below } of some) {
    const matches = words.every((word) => name.includes(word));
    const holds = show(below, words, keep || matches);
    item.hidden = !(keep || matches || holds);
    box?.toggleAttribute("open", holds);
    found ||= matches || holds;
  }
  return found;
}

/** Makes the list follow the search box. */
function narrow() {
  // A call can be pasted from a script: its brackets are no part of a name.
  const words = input.value.toLowerCase().match(/[^\s()]+/g);
  if (words) {
    before ??= new Map([...list.querySelectorAll("details")].map((box) => [box, box.hasAttribute("open")]));
    noMatch.hidden = show(entries, words, false);
    list.scrollTop = 0;
  } else if (before) {
    show(entries, [], true);
    before.forEach((open, box) => box.toggleAttribute("open", open));
    before = undefined;
    noMatch.hidden = true;
    showOwn();
  }
}

showOwn();
narrow(); // the reader can type before this script runs
input.addEventListener("input", narrow);
// On a narrow window the list has no size until it opens.
menu.addEventListener("toggle", (event) => {
  if (/** @type {ToggleEvent} */ (event).newState === "open") {
    showOwn();
  }
});

document.addEventListener("keydown", (event) => {
  if (event.key !== "/" || event.ctrlKey || event.altKey || event.metaKey) {
    return;
  }
  if (/** @type {Element} */ (event.target).closest("input, textarea, select")) {
    return;
  }
  event.preventDefault(); // else the box gets the /, or Firefox opens its own search
  if (!menu.checkVisibility()) {
    menu.showPopover();
  }
  input.focus();
  input.select();
});
