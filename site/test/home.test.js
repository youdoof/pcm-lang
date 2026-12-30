// The front page.
import * as assert from "node:assert/strict";
import { test } from "node:test";
import { liveGuides } from "./support/guides.js";
import { newWords, usedTooEarly } from "./support/new-words.js";
import { readPage, textOf } from "./support/site.js";
import { groupTexts } from "./support/vocabulary.js";

const page = readPage("");
const main = page.querySelector("main");
const links = [...main.querySelectorAll("a")].map((link) => link.getAttribute("href"));

test("the search comes first, then functions, syntax pages, guides, tools, and the pages for beginners", () => {
  const parts = [
    "form.site-search",
    'a[href="/pcm-lang/reference/functions/"]',
    'a[href="/pcm-lang/reference/core-syntax/"]',
    'a[href="/pcm-lang/guides/"]',
    'a[href="/pcm-lang/tools/pcm-lint/"]',
    'a[href="/pcm-lang/getting-started/"]',
    'a[href="/pcm-lang/why/"]',
  ];
  const all = [...main.querySelectorAll("*")];
  const places = parts.map((part) => all.indexOf(main.querySelector(part)));
  assert.ok(!places.includes(-1), `${places}`);
  assert.deepEqual(
    places,
    places.toSorted((a, b) => a - b),
  );
  assert.ok(places[0] < all.indexOf(main.querySelector("a, h2")), "something to follow stands above the search");
});

test("the page says which CALYPSO it was checked against", () => {
  assert.ok(textOf(main).includes("Checked against CALYPSO 2021. Other versions may differ."));
});

test("the groups of functions are those of the list, in its order", () => {
  const headings = [...readPage("reference/functions/").querySelectorAll("main h2")];
  const groups = groupTexts().map(
    ([group]) => `/pcm-lang/reference/functions/#${headings.find((h2) => textOf(h2) === group).id}`,
  );
  assert.equal(groups.length, 10);
  assert.deepEqual(
    links.filter((link) => link.startsWith("/pcm-lang/reference/functions/#")),
    groups,
  );
});

test("the page leads to every guide, language page and tool of the menu", () => {
  const menu = [...page.querySelectorAll("nav.menu a")].map((link) => link.getAttribute("href"));
  const wanted = menu.filter((link) => /^\/pcm-lang\/(guides|reference|tools)\//.test(link));
  assert.ok(wanted.length > 14);
  // The front page leaves out the full examples, as site/README.md says.
  const examples = liveGuides.filter((guide) => guide.full).map((guide) => guide.address);
  assert.deepEqual(
    wanted.filter((link) => !links.includes(link)),
    examples,
  );
});

test("a programming word is explained where it first stands", () => {
  const words = newWords(main).map((word) => word.toLowerCase());
  for (const word of ["function", "script", "comments", "parameter", "expression", "condition", "loop", "attribute"]) {
    assert.ok(words.includes(word), `${word} is not explained`);
  }
  // A link or heading may name the word that the text beside it explains.
  assert.deepEqual(usedTooEarly(main, ["H1", "H2", "A"]), []);
});
