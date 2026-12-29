// What a page loads: Hugo joins it with the files it imports.
import { loadPagefind, searchBox } from "./box.js";

/** @type {NodeListOf<HTMLFormElement>} */
const forms = document.querySelectorAll("form.site-search");
for (const form of forms) {
  searchBox(form, {
    load: () => loadPagefind(/** @type {string} */ (form.dataset.site)),
    go: (address) => location.assign(address),
  });
}
