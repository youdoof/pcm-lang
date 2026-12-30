// The menu and the contents list of every page.
import * as assert from "node:assert/strict";
import { test } from "node:test";
import { liveGuides } from "./support/guides.js";
import { pageAddresses, readPage, textOf } from "./support/site.js";

const linksIn = (page, part) =>
  [...page.querySelectorAll(`${part} a`)].map((link) => [textOf(link), link.getAttribute("href")]);

test("the menu has the entries of the site plan, in its order", () => {
  const entries = [...readPage("reference/control-flow/").querySelectorAll("nav.menu > ul > li")].map((entry) =>
    linksIn(entry, ":scope"),
  );
  assert.deepEqual(entries, [
    [["Home", "/pcm-lang/"]],
    [["Getting started", "/pcm-lang/getting-started/"]],
    [
      ["How-to guides", "/pcm-lang/guides/"],
      // guides.test.js knows which guides there are.
      ...liveGuides.map((guide) => [guide.title, guide.address]),
    ],
    [
      ["PCM language", "/pcm-lang/reference/"],
      ["Core syntax", "/pcm-lang/reference/core-syntax/"],
      ["Where code goes and when it runs", "/pcm-lang/reference/where-code-goes/"],
      ["Parameters", "/pcm-lang/reference/parameters/"],
      ["Control flow", "/pcm-lang/reference/control-flow/"],
      ["Attributes", "/pcm-lang/reference/attributes/"],
    ],
    [["Functions", "/pcm-lang/reference/functions/"]],
    [
      ["Tools", "/pcm-lang/tools/"],
      ["Install", "/pcm-lang/tools/install/"],
      ["pcm-lint", "/pcm-lang/tools/pcm-lint/"],
      ["pcm-fmt", "/pcm-lang/tools/pcm-fmt/"],
      ["VS Code", "/pcm-lang/tools/vscode/"],
      ["Notepad++", "/pcm-lang/tools/notepadpp/"],
      ["Pygments", "/pcm-lang/tools/pygments/"],
    ],
    [["About", "/pcm-lang/about/"]],
  ]);
});

test("every page has the whole menu, and marks itself in it", () => {
  const menu = linksIn(readPage(""), "nav.menu");
  for (const address of pageAddresses()) {
    const page = readPage(address);
    assert.deepEqual(linksIn(page, "nav.menu"), menu, address);
    const listed = menu.some(([, href]) => href === `/pcm-lang/${address}`);
    const marked = [...page.querySelectorAll('nav.menu [aria-current="page"]')].map((link) =>
      link.getAttribute("href"),
    );
    assert.deepEqual(marked, listed ? [`/pcm-lang/${address}`] : [], address);
  }
});

// The pages of the site plan, but those of single functions, which
// function-page.test.js knows, and those of single guides: a mark in a guide's
// own file takes it off the site, and guides.test.js reads the mark.
const plan = [
  "",
  "about/",
  "getting-started/",
  "guides/",
  "reference/",
  "reference/attributes/",
  "reference/control-flow/",
  "reference/core-syntax/",
  "reference/functions/",
  "reference/parameters/",
  "reference/where-code-goes/",
  "tools/",
  "tools/install/",
  "tools/notepadpp/",
  "tools/pcm-fmt/",
  "tools/pcm-lint/",
  "tools/pygments/",
  "tools/vscode/",
  "why/",
];

// The pages that stand in no menu, and the page whose text lists them.
/** @type {[RegExp, string][]} */
const lists = [
  [/^reference\/functions\/[^/]+\/$/, "reference/functions/"],
  [/^why\/$/, ""],
];

test("the site has every page of the site plan, and no other", () => {
  const pages = pageAddresses().filter((address) => !/^(reference\/functions|guides)\/[^/]+\/$/.test(address));
  assert.deepEqual(pages, plan);
});

test("every page stands in the menu, or in the list on another page", () => {
  const menu = new Set(linksIn(readPage(""), "nav.menu").map(([, href]) => href));
  const lost = pageAddresses().filter((address) => {
    const href = `/pcm-lang/${address}`;
    const list = lists.find(([pages]) => pages.test(address))?.[1];
    return (
      !menu.has(href) && !(list !== undefined && linksIn(readPage(list), "main").some(([, link]) => link === href))
    );
  });
  assert.deepEqual(lost, []);
});

test("every page has a contents list of its headings", () => {
  const headings = (address) =>
    [...readPage(address).querySelectorAll("main :is(h2, h3)")].map((heading) => [textOf(heading), `#${heading.id}`]);
  assert.equal(headings("reference/control-flow/").length, 7);
  for (const address of pageAddresses().filter((page) => page !== "")) {
    assert.deepEqual(linksIn(readPage(address), "nav.contents"), headings(address), address);
  }
});
