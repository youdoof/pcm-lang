// Searches of the built site, with the index and the settings that a reader's
// browser uses.
import * as assert from "node:assert/strict";
import { test } from "node:test";
import { openIndex } from "./support/search.js";
import { givenWords, searches } from "./support/searches.js";
import { search } from "../assets/search/box.js";
import { pageAddresses, readPage, textOf } from "./support/site.js";
import { hasOwnPage, vocabularyRows } from "./support/vocabulary.js";

const pagefind = await openIndex();

/** Returns the addresses below /pcm-lang/ that a search finds, the best first. */
async function find(text, count = 1) {
  const results = await search(pagefind, text);
  const pages = await Promise.all(results.slice(0, count).map((result) => result.data()));
  return pages.map((page) => page.url.replace("/pcm-lang/", ""));
}

test("the exact name of each function finds its page first", async () => {
  const names = vocabularyRows()
    .filter(hasOwnPage)
    .map((row) => row.Name);
  assert.ok(names.length >= 208, `${names.length} names`);
  const wrong = [];
  for (const name of names) {
    const [first] = await find(name);
    if (first !== `reference/functions/${name.toLowerCase()}/`) {
      wrong.push(`${name}: ${first}`);
    }
  }
  assert.deepEqual(wrong, []);
});

test("a call copied from a script finds the page of its function first", async () => {
  assert.deepEqual(await find("inStr("), ["reference/functions/instr/"]);
  assert.deepEqual(await find('MID("abc", 2)'), ["reference/functions/mid/"]);
});

test("the page of the exact name stands in the results once", async () => {
  const results = await search(pagefind, "inStr");
  assert.equal(new Set(results.map(({ id }) => id)).size, results.length);
  assert.equal(results.length, (await pagefind.search("inStr")).results.length);
});

test("each search that once disappointed finds its page first", async () => {
  /** @type {string[]} */
  const wrong = [];
  for (const [text, address] of searches) {
    const [first] = await find(text);
    if (first !== address) {
      wrong.push(`${text}: ${first}`);
    }
  }
  assert.deepEqual(wrong, []);
});

test("each word of data/search.toml finds its page first", async () => {
  assert.ok(givenWords.length > 0);
  for (const [word, address] of givenWords) {
    assert.deepEqual(await find(word), [address], word);
  }
});

test("the text of every page is searched, but not what frames it or stands on many pages", async () => {
  const { results } = await pagefind.search(null); // all pages
  const pages = await Promise.all(results.map((result) => result.data()));
  assert.deepEqual(
    pages.map((page) => page.url.replace("/pcm-lang/", "")).sort(),
    pageAddresses().filter((address) => address !== ""), // the front page only leads to others
  );
  const fixed = [
    ...["nav.menu", ".describes", ".notation"].map((part) =>
      textOf(readPage("reference/functions/instr/").querySelector(part)),
    ),
    textOf(readPage("tools/pcm-fmt/").querySelector(".development-version")),
    textOf(readPage("about/").querySelector("nav.contents")),
    "About this label",
    textOf(readPage("reference/functions/val/").querySelector("#read-more ~ ul")),
    "Report a mistake View on GitHub",
    "Skip to the text",
  ];
  for (const page of pages) {
    const text = page.content.replace(/\s+/g, " ");
    assert.ok(text.startsWith(page.meta.title), `${page.url} starts with: ${text.slice(0, 60)}`);
    for (const line of fixed) {
      assert.ok(line.length > 10 && !text.includes(line.slice(0, 40)), `${page.url}: ${line}`);
    }
  }
});
