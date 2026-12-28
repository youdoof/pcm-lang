// What a page loads: Hugo joins it with the files it imports.
import { loadPagefind, searchBox } from "./box.js";

for (const form of document.querySelectorAll("form.site-search")) {
  searchBox(form, {
    load: () => loadPagefind(form.dataset.site),
    go: (address) => location.assign(address),
  });
}
