// Searches of the built site, with the index and the settings that a reader's
// browser uses.
import * as assert from "node:assert/strict";
import * as path from "node:path";
import { after, test } from "node:test";
import { serve } from "../serve.js";
import { pageAddresses, publicDir, readPage, textOf } from "./support/site.js";
import { hasOwnPage, vocabularyRows } from "./support/vocabulary.js";
import { ranking } from "../assets/search/settings.js";

/**
 * What a reader types, and the address of the page that must come first. When a
 * search disappoints, add it here as one line, then change
 * assets/search/settings.js until the test passes again.
 */
const searches = [];

const { url, close } = await serve(publicDir);
const pagefind = await import(path.join(publicDir, "pagefind/pagefind.js"));
await pagefind.options({ basePath: `${url}pagefind/`, baseUrl: "/pcm-lang/", ranking });
after(async () => {
  await pagefind.destroy();
  close();
});

/** Returns the addresses below /pcm-lang/ that a search finds, the best first. */
async function find(text, count = 1) {
  const { results } = await pagefind.search(text);
  const pages = await Promise.all(results.slice(0, count).map((result) => result.data()));
  return pages.map((page) => page.url.replace("/pcm-lang/", ""));
}

test("the exact name of each function finds its page first", async () => {
  const names = vocabularyRows().filter(hasOwnPage).map((row) => row.Name);
  assert.ok(names.length >= 209, `${names.length} names`);
  const wrong = [];
  for (const name of names) {
    const [first] = await find(name);
    if (first !== `reference/functions/${name.toLowerCase()}/`) {
      wrong.push(`${name}: ${first}`);
    }
  }
  assert.deepEqual(wrong, []);
});

test("each search that once disappointed finds its page first", async () => {
  for (const [text, address] of searches) {
    assert.deepEqual(await find(text), [address], text);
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
    ...["nav.menu", ".describes", ".notation"].map((part) => textOf(readPage("reference/functions/instr/").querySelector(part))),
    textOf(readPage("tools/pcm-fmt/").querySelector(".development-version")),
    textOf(readPage("examples/if-missing-endif/").querySelector(".download")),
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
