// The search box: a list of links below the input, as the reader types.
import { ranking, shown } from "./settings.js";

/**
 * What the box uses of Pagefind, which comes from the built site and so brings
 * no types.
 * @typedef {{ title: string, url: string, anchor?: { element: string }, locations: number[] }} Section
 * @typedef {{ url: string, excerpt: string, meta: { title: string, undocumented?: string }, sub_results: Section[] }} Page
 * @typedef {{ id: string, data(): Promise<Page> }} Result
 * @typedef {{ search(text: string | null, options?: { filters: { first: string } }): Promise<{ results: Result[] }> }} Pagefind
 */

/**
 * Loads Pagefind from the built site, whose address is "site".
 * @param {string} site
 * @returns {Promise<Pagefind>}
 */
export async function loadPagefind(site) {
  const pagefind = await import(`${site}pagefind/pagefind.js`);
  await pagefind.options({ baseUrl: site, ranking });
  return pagefind;
}

/**
 * Returns what Pagefind finds, the best first. When the text is the name of a
 * function, a call copied from a script, or words of data/search.toml, their page
 * comes first whatever the pages say: layouts/baseof.html gives them to the index.
 * @param {Pagefind} pagefind
 * @param {string} text
 */
export async function search(pagefind, text) {
  const name = text.replace(/\(.*/s, "").trim().toLowerCase();
  const { results } = await pagefind.search(text);
  const filters = { first: name };
  let { results: named } = await pagefind.search(name, { filters });
  if (!named.length) {
    ({ results: named } = await pagefind.search(null, { filters })); // a page without these words
  }
  return [...named, ...results.filter(({ id }) => named.every((own) => own.id !== id))];
}

/**
 * Makes the form of layouts/_partials/search.html work. "load" returns
 * Pagefind, and "go" opens an address. Returns a function "settled" that waits
 * for the list to follow the input.
 * @param {HTMLFormElement} form
 * @param {{ load: () => Promise<Pagefind>, go: (address: string) => void }} actions
 */
export function searchBox(form, { load, go }) {
  const document = form.ownerDocument;
  const input = /** @type {HTMLInputElement} */ (form.querySelector("input"));
  const panel = /** @type {HTMLElement} */ (form.querySelector(".search-panel"));
  const list = /** @type {HTMLOListElement} */ (panel.querySelector("ol"));
  // The same words twice: a screen reader needs an element that was there before.
  const messages = /** @type {Element[]} */ ([
    form.querySelector("[role=status]"),
    panel.querySelector(".search-message"),
  ]);
  /** @type {Promise<Pagefind> | undefined} */
  let loading;
  let latest = 0; // the number of the last search: an earlier one that ends later is dropped
  /** @type {Promise<unknown>} */
  let current = Promise.resolve();

  /** Searches for what stands in the input, and lists it. Returns the first address. @param {number} delay */
  async function update(delay) {
    const number = ++latest;
    const text = input.value.trim();
    if (!text) {
      list.replaceChildren();
      say("");
      panel.hidden = true;
      return undefined;
    }
    await new Promise((resolve) => setTimeout(resolve, delay));
    if (number !== latest) {
      return undefined;
    }
    let count = 0;
    let pages;
    try {
      loading ??= load();
      const results = await search(await loading, text);
      count = results.length;
      pages = await Promise.all(results.slice(0, shown.pages).map((result) => result.data()));
    } catch {
      loading = undefined;
    }
    if (number !== latest) {
      return undefined;
    }
    list.replaceChildren(...(pages ?? []).map(entry));
    say(pages ? countOf(count) : "The search did not load. Check your connection and try again.");
    panel.hidden = false;
    panel.scrollTop = 0;
    return pages?.[0]?.url;
  }

  /** @param {string} message */
  function say(message) {
    messages.forEach((element) => (element.textContent = message));
  }

  /** @param {Page} page */
  function entry(page) {
    const item = document.createElement("li");
    const excerpt = document.createElement("p");
    excerpt.innerHTML = page.excerpt; // Pagefind escapes it and marks the words found
    item.append(link(titleOf(page), page.url), excerpt);
    const sections = sectionsOf(page);
    if (sections.length) {
      const links = document.createElement("ul");
      for (const section of sections) {
        const part = document.createElement("li");
        part.append(link(section.title, section.url));
        links.append(part);
      }
      item.append(links);
    }
    return item;
  }

  /** @param {string} title @param {string} url */
  function link(title, url) {
    const element = document.createElement("a");
    element.href = url;
    element.textContent = title;
    return element;
  }

  function close() {
    latest++; // a search on its way must not open it again
    panel.hidden = true;
  }

  input.addEventListener("input", () => (current = update(shown.delay)));
  input.addEventListener("focus", () => {
    if (input.value.trim() && list.children.length) {
      panel.hidden = false;
    }
  });

  form.addEventListener("submit", (event) => {
    event.preventDefault();
    current = update(0).then((address) => address && go(address));
  });

  form.addEventListener("keydown", (event) => {
    if (event.key === "Escape" && !panel.hidden) {
      event.preventDefault(); // some browsers empty the input
      input.focus();
      close();
    } else if ((event.key === "ArrowDown" || event.key === "ArrowUp") && !panel.hidden) {
      const stops = [input, ...panel.querySelectorAll("a")];
      const next =
        stops[stops.indexOf(/** @type {HTMLInputElement} */ (event.target)) + (event.key === "ArrowDown" ? 1 : -1)];
      if (next) {
        event.preventDefault();
        next.focus();
      }
    }
  });

  // The list goes when the reader does, by keyboard or by mouse.
  form.addEventListener("focusout", (event) => {
    if (event.relatedTarget && !form.contains(/** @type {Node} */ (event.relatedTarget))) {
      close();
    }
  });
  document.addEventListener("pointerdown", (event) => {
    if (!form.contains(/** @type {Node} */ (event.target))) {
      close();
    }
  });

  return { settled: () => current };
}

/** Returns the title of a page as the results show it. layouts/baseof.html marks the undocumented functions. @param {Page} page */
export function titleOf(page) {
  return page.meta.title + (page.meta.undocumented ? " (undocumented)" : "");
}

/** @param {number} count */
function countOf(count) {
  if (count === 0) {
    return "No page found";
  }
  if (count > shown.pages) {
    return `The first ${shown.pages} of ${count} pages`;
  }
  return count === 1 ? "1 page found" : `${count} pages found`;
}

/**
 * Returns the sections of a page with the most matches. The page of a function is
 * short: it needs none. In the offline copy each address ends in index.html, that
 * of the Functions page too.
 * @param {Page} page
 */
function sectionsOf(page) {
  if (/\/reference\/functions\/(?!index\.html)./.test(page.url)) {
    return [];
  }
  return page.sub_results
    .filter((section) => section.anchor && section.anchor.element !== "h1")
    .sort((a, b) => b.locations.length - a.locations.length)
    .slice(0, shown.sections);
}
