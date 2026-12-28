// The search box: a list of links below the input, as the reader types.
import { ranking, shown } from "./settings.js";

/** Loads Pagefind from the built site, whose address is "site". */
export async function loadPagefind(site) {
  const pagefind = await import(`${site}pagefind/pagefind.js`);
  await pagefind.options({ baseUrl: site, ranking });
  return pagefind;
}

/**
 * Makes the form of layouts/_partials/search.html work. "load" returns
 * Pagefind, and "go" opens an address. Returns a function "settled" that waits
 * for the list to follow the input.
 */
export function searchBox(form, { load, go }) {
  const document = form.ownerDocument;
  const input = form.querySelector("input");
  const panel = form.querySelector(".search-panel");
  const list = panel.querySelector("ol");
  // The same words twice: a screen reader needs an element that was there before.
  const messages = [form.querySelector("[role=status]"), panel.querySelector(".search-message")];
  let loading;
  let latest = 0; // the number of the last search: an earlier one that ends later is dropped
  let current = Promise.resolve();

  /** Searches for what stands in the input, and lists it. Returns the first address. */
  async function update(delay) {
    const search = ++latest;
    const text = input.value.trim();
    if (!text) {
      list.replaceChildren();
      say("");
      panel.hidden = true;
      return undefined;
    }
    await new Promise((resolve) => setTimeout(resolve, delay));
    if (search !== latest) {
      return undefined;
    }
    let count;
    let pages;
    try {
      loading ??= load();
      const { results } = await (await loading).search(text);
      count = results.length;
      pages = await Promise.all(results.slice(0, shown.pages).map((result) => result.data()));
    } catch {
      loading = undefined;
    }
    if (search !== latest) {
      return undefined;
    }
    list.replaceChildren(...(pages ?? []).map(entry));
    say(pages ? countOf(count) : "The search did not load. Check your connection and try again.");
    panel.hidden = false;
    panel.scrollTop = 0;
    return pages?.[0]?.url;
  }

  function say(message) {
    messages.forEach((element) => (element.textContent = message));
  }

  function entry(page) {
    const item = document.createElement("li");
    const excerpt = document.createElement("p");
    excerpt.innerHTML = page.excerpt; // Pagefind escapes it and marks the words found
    item.append(link(page.meta.title, page.url), excerpt);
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
      const next = stops[stops.indexOf(event.target) + (event.key === "ArrowDown" ? 1 : -1)];
      if (next) {
        event.preventDefault();
        next.focus();
      }
    }
  });

  // The list goes when the reader does, by keyboard or by mouse.
  form.addEventListener("focusout", (event) => {
    if (event.relatedTarget && !form.contains(event.relatedTarget)) {
      close();
    }
  });
  document.addEventListener("pointerdown", (event) => {
    if (!form.contains(event.target)) {
      close();
    }
  });

  return { settled: () => current };
}

function countOf(count) {
  if (count === 0) {
    return "No page found";
  }
  if (count > shown.pages) {
    return `The first ${shown.pages} of ${count} pages`;
  }
  return count === 1 ? "1 page found" : `${count} pages found`;
}

/** Returns the sections of a page with the most matches. The page of a function is short: it needs none. */
function sectionsOf(page) {
  if (/\/reference\/functions\/./.test(page.url)) {
    return [];
  }
  return page.sub_results
    .filter((section) => section.anchor && section.anchor.element !== "h1")
    .sort((a, b) => b.locations.length - a.locations.length)
    .slice(0, shown.sections);
}
