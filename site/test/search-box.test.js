// The search box on every page, with the built index behind it. Links and
// focus on a real screen are the browser's own.
import * as assert from "node:assert/strict";
import { test } from "node:test";
import { openIndex } from "./support/search.js";
import { pageAddresses, readPage, textOf } from "./support/site.js";
import { vocabularyRows } from "./support/vocabulary.js";
import { searchBox, titleOf } from "../assets/search/box.js";
import { shown } from "../assets/search/settings.js";

const pagefind = await openIndex();

/** Opens a page with a working search box. "opened" lists the addresses it leads to, "focused" what got the focus. */
function open({ load = async () => pagefind } = {}) {
  const document = readPage("about/");
  /** @type {HTMLFormElement} */
  const form = document.querySelector("form.site-search");
  const opened = [];
  const box = searchBox(form, { load, go: (address) => opened.push(address) });
  const { Event, HTMLElement } = document.defaultView;
  const focused = [];
  HTMLElement.prototype.focus = function () {
    focused.push(this);
  };
  const input = form.querySelector("input");
  const send = (target, name, more = {}) =>
    target.dispatchEvent(Object.assign(new Event(name, { bubbles: true, cancelable: true }), more));
  return {
    form,
    input,
    opened,
    focused,
    panel: /** @type {HTMLElement} */ (form.querySelector(".search-panel")),
    status: form.querySelector("[role=status]"),
    links: () => /** @type {HTMLElement[]} */ ([...form.querySelectorAll(".search-panel a")]),
    press: (key, /** @type {HTMLElement} */ target = input) => send(target, "keydown", { key }),
    async type(text) {
      input.value = text;
      send(input, "input");
      await box.settled();
    },
    async enter() {
      send(form, "submit");
      await box.settled();
    },
    send,
  };
}

/** Returns what the box must say for a text, from the number of pages that Pagefind finds, however many that is. */
async function statusFor(text) {
  const { results } = await pagefind.search(text);
  return results.length > shown.pages
    ? `The first ${shown.pages} of ${results.length} pages`
    : `${results.length} pages found`;
}

/** Returns a Pagefind that finds these pages for every text. */
function finding(results) {
  return { load: async () => ({ search: async (_, options) => ({ results: options ? [] : results }) }) };
}

/** Returns what Pagefind finds on one page, so that no other page can push it off the list. */
async function onPage(address, text) {
  const { results } = await pagefind.search(text);
  const pages = await Promise.all(results.map((result) => result.data()));
  const own = results.filter((_, i) => pages[i].url === `/pcm-lang/${address}`);
  assert.equal(own.length, 1, `${address} for ${text}`);
  return own;
}

test("every page offers the search, with a script of its own site", () => {
  for (const address of pageAddresses()) {
    const page = readPage(address);
    const forms = [...page.querySelectorAll("form.site-search[role=search]")];
    // The front page has one in its text too, for a narrow window, where the list is closed.
    assert.deepEqual(
      forms.map((form) => form.closest("nav.menu, main").localName),
      address === "" ? ["nav", "main"] : ["nav"],
      address,
    );
    for (const form of forms) {
      assert.equal(form.querySelector("input[type=search]").getAttribute("aria-label"), "Search this site");
    }
    assert.equal(page.querySelectorAll('script[type=module][src^="/pcm-lang/search/"]').length, 1, address);
  }
});

test("typing a function's name lists its page first, and says how many there are", async () => {
  const box = open();
  assert.ok(box.panel.hidden);
  await box.type("inStr");
  assert.ok(!box.panel.hidden);
  const [first] = box.links();
  assert.equal(first.getAttribute("href"), "/pcm-lang/reference/functions/instr/");
  assert.equal(textOf(first), "inStr");
  assert.match(textOf(box.panel.querySelector("li p")), /\binStr\b/i);
  assert.equal(textOf(box.status), await statusFor("inStr"));
});

test("the title of an undocumented function says so, and no other title does", async () => {
  const box = open();
  await box.type("setFit");
  assert.equal(textOf(box.links()[0]), "setFit (undocumented)");
  assert.equal(box.links()[0].getAttribute("href"), "/pcm-lang/reference/functions/setfit/");
  const marked = new Set();
  const { results } = await pagefind.search(null); // all pages
  for (const result of results) {
    const page = await result.data();
    if (titleOf(page).endsWith(" (undocumented)")) {
      marked.add(page.meta.title);
    }
  }
  const undocumented = vocabularyRows().filter((row) => row.ownPage && row.group === "Undocumented functions");
  assert.ok(undocumented.length > 0);
  assert.deepEqual([...marked].sort(), undocumented.map((row) => row.Name).sort());
});

test("a long list is cut, and says so", async () => {
  const box = open();
  await box.type("file");
  assert.equal(box.panel.querySelectorAll("ol > li").length, shown.pages);
  assert.equal(textOf(box.status), await statusFor("file"));
});

test("the box says how many pages there are, up to its limit and above it", async () => {
  const { results } = await pagefind.search(null); // all pages
  for (const [count, status] of /** @type {[number, string][]} */ ([
    [1, "1 page found"],
    [2, "2 pages found"],
    [shown.pages, "10 pages found"],
    [shown.pages + 1, "The first 10 of 11 pages"],
  ])) {
    const box = open(finding(results.slice(0, count)));
    await box.type("any text");
    assert.equal(textOf(box.status), status);
    assert.equal(box.panel.querySelectorAll("ol > li").length, Math.min(count, shown.pages));
  }
});

test("a match in a long page leads to its section", async () => {
  let box = open(finding(await onPage("tools/pcm-lint/", "bare-line-feed")));
  await box.type("bare-line-feed");
  const links = box.links().map((link) => link.getAttribute("href"));
  assert.ok(links.includes("/pcm-lang/tools/pcm-lint/#bare-line-feed-error"), links.join(" "));
  box = open(finding(await onPage("reference/attributes/", "attributes")));
  await box.type("attributes"); // the title of a page is no section of it
  assert.deepEqual(
    box
      .links()
      .map(textOf)
      .filter((title) => title === "Attributes").length,
    1,
  );
});

test("the Functions page keeps its sections where addresses name the file, and a function's page has none", async () => {
  const section = { title: "Mathematical Functions", anchor: { element: "h2" }, locations: [1] };
  for (const [address, sections] of [
    ["../reference/functions/index.html", 1],
    ["../reference/functions/abs/index.html", 0],
    ["/pcm-lang/reference/functions/", 1],
    ["/pcm-lang/reference/functions/abs/", 0],
  ]) {
    const page = {
      ...{ url: address, excerpt: "", meta: { title: "A page" } },
      sub_results: [{ ...section, url: `${address}#mathematical-functions` }],
    };
    const box = open(finding([{ id: "1", data: async () => page }]));
    await box.type("mathematical");
    assert.equal(box.links().length, 1 + Number(sections), String(address));
  }
});

test("Enter opens the first page, also before the list is there", async () => {
  const box = open();
  box.input.value = " getActual ";
  await box.enter();
  assert.deepEqual(box.opened, ["/pcm-lang/reference/functions/getactual/"]);
});

test("Enter without a match or without text opens nothing", async () => {
  const box = open();
  box.input.value = "§§§"; // for letters, Pagefind falls back to a page that is close
  await box.enter();
  assert.equal(textOf(box.status), "No page found");
  assert.equal(box.links().length, 0);
  box.input.value = "";
  await box.enter();
  assert.deepEqual(box.opened, []);
  assert.ok(box.panel.hidden);
});

test("the arrow keys walk through the list, and Esc closes it", async () => {
  const box = open();
  await box.type("getActual");
  const links = box.links();
  box.press("ArrowDown");
  box.press("ArrowDown", links[0]);
  box.press("ArrowUp", links[1]);
  box.press("ArrowUp", links[0]);
  assert.deepEqual(box.focused, [links[0], links[1], links[0], box.input]);
  box.press("Escape", links[1]);
  assert.ok(box.panel.hidden);
  assert.equal(box.focused.at(-1), box.input);
});

test("an emptied box closes the list, whatever was still on its way", async () => {
  const box = open();
  box.input.value = "inStr";
  box.send(box.input, "input");
  await box.type("");
  assert.ok(box.panel.hidden);
  assert.equal(box.links().length, 0);
});

test("a search that cannot load says so, and tries again at the next key", async () => {
  let works = false;
  const box = open({
    load: async () => {
      if (!works) {
        throw new Error("offline");
      }
      return pagefind;
    },
  });
  await box.type("inStr");
  assert.equal(textOf(box.status), "The search did not load. Check your connection and try again.");
  works = true;
  await box.type("inStr(");
  assert.equal(textOf(box.links()[0]), "inStr");
});
