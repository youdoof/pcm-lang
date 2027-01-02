// The search of the offline copy: the live search box and Pagefind, with the
// index from memory. build.js joins it with the files it imports into one
// ordinary script, which takes the place of assets/search/main.js.
import * as pagefind from "built-pagefind";
import { searchBox } from "../assets/search/box.js";
import { ranking } from "../assets/search/settings.js";
import { fileOf } from "./address.js";
import { loadFiles } from "./files.js";

/**
 * Returns Pagefind, with addresses that lead to the files of the copy.
 * @param {string} root
 * @returns {Promise<import("../assets/search/box.js").Pagefind>}
 */
async function load(root) {
  await loadFiles(root);
  // file:// has no workers. With the base "/", an address is "/reference/functions/abs/#section".
  await pagefind.options({ noWorker: true, basePath: "/pagefind/", baseUrl: "/", ranking });
  /** @template {{ url: string }} T @param {T} found @returns {T} */
  const inCopy = (found) => ({ ...found, url: root + fileOf(found.url.slice(1)) });
  return {
    async search(text, options) {
      const { results } = await pagefind.search(text, options);
      return {
        results: results.map((result) => ({
          id: result.id,
          async data() {
            const page = await result.data();
            return { ...inCopy(page), sub_results: page.sub_results.map(inCopy) };
          },
        })),
      };
    },
  };
}

/** The front page has two boxes and one Pagefind. @type {ReturnType<typeof load> | undefined} */
let loaded;
/** @type {NodeListOf<HTMLFormElement>} */
const forms = document.querySelectorAll("form.site-search");
for (const form of forms) {
  searchBox(form, {
    async load() {
      loaded ??= load(/** @type {string} */ (form.dataset.site));
      try {
        return await loaded;
      } catch (error) {
        loaded = undefined; // the box tries again at the next key
        throw error;
      }
    },
    go: (address) => location.assign(address),
  });
}
