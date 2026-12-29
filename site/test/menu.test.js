// The menu and the contents list of every page.
import * as assert from "node:assert/strict";
import { test } from "node:test";
import { pageAddresses, readPage, textOf } from "./support/site.js";

const linksIn = (page, part) =>
  [...page.querySelectorAll(`${part} a`)].map((link) => [textOf(link), link.getAttribute("href")]);

test("the menu leads through the Reference, in the order of the site plan", () => {
  const links = linksIn(readPage("reference/control-flow/"), "nav.menu");
  const from = links.findIndex(([name]) => name === "PCM Reference");
  assert.deepEqual(links.slice(from, from + 10), [
    ["PCM Reference", "/pcm-lang/reference/"],
    ["Core syntax", "/pcm-lang/reference/core-syntax/"],
    ["Parameters", "/pcm-lang/reference/parameters/"],
    ["Expressions", "/pcm-lang/reference/expressions/"],
    ["Control flow", "/pcm-lang/reference/control-flow/"],
    ["Keywords", "/pcm-lang/reference/keywords/"],
    ["Functions", "/pcm-lang/reference/functions/"],
    ["Attributes", "/pcm-lang/reference/attributes/"],
    ["Scripts and measurement plans", "/pcm-lang/reference/measurement-plan-context/"],
    ["PCM files", "/pcm-lang/reference/pcm-files/"],
  ]);
  assert.deepEqual(links[0], ["Home", "/pcm-lang/"]);
  assert.deepEqual(links.at(-1), ["About", "/pcm-lang/about/"]);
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

// The pages of the site plan, but those of single functions and examples:
// function-page.test.js and example-page.test.js know which there are.
const plan = [
  "",
  "about/",
  "examples/",
  "getting-started/",
  "reference/",
  "reference/attributes/",
  "reference/control-flow/",
  "reference/core-syntax/",
  "reference/expressions/",
  "reference/functions/",
  "reference/keywords/",
  "reference/measurement-plan-context/",
  "reference/parameters/",
  "reference/pcm-files/",
  "tools/notepadpp/",
  "tools/pcm-fmt/",
  "tools/pcm-lint/",
  "tools/pcm-lint/grammar/",
  "tools/pcm-lint/install/",
  "tools/pygments/",
  "tools/vscode/",
  "why/",
];

// The pages that stand in no menu, and the page whose text lists them.
/** @type {[RegExp, string][]} */
const lists = [
  [/^reference\/functions\/[^/]+\/$/, "reference/functions/"],
  [/^examples\/[^/]+\/$/, "examples/"],
  [/^why\/$/, ""],
];

test("the site has every page of the site plan", () => {
  const pages = pageAddresses();
  assert.deepEqual(
    plan.filter((address) => !pages.includes(address)),
    [],
  );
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
  assert.equal(headings("reference/pcm-files/").length, 7);
  for (const address of pageAddresses().filter((page) => page !== "")) {
    assert.deepEqual(linksIn(readPage(address), "nav.contents"), headings(address), address);
  }
});
