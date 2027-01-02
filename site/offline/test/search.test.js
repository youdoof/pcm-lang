// The search of the offline copy, in a real browser over file://, against that of
// the live build.
import * as assert from "node:assert/strict";
import { test } from "node:test";
import { searchBox } from "../../assets/search/box.js";
import { openIndex } from "../../test/support/search.js";
import { givenWords, searches } from "../../test/support/searches.js";
import { readPage } from "../../test/support/site.js";
import { hasOwnPage, vocabularyRows } from "../../test/support/vocabulary.js";
import { inParts, openBrowser, openCopy } from "./support/browser.js";

const browser = await openBrowser();

/**
 * Returns what the live search box lists for each text. One search at a time:
 * two at once in one Pagefind mix up their excerpts.
 */
async function liveResults(texts) {
  const pagefind = await openIndex();
  const form = /** @type {HTMLFormElement} */ (readPage("about/").querySelector("form.site-search"));
  const box = searchBox(form, { load: async () => pagefind, go() {} });
  const input = form.querySelector("input");
  const found = [];
  for (const text of texts) {
    input.value = text;
    input.dispatchEvent(new form.ownerDocument.defaultView.Event("submit", { bubbles: true })); // no wait, as "input" has
    await box.settled();
    found.push({
      message: form.querySelector("[role=status]").textContent,
      links: [...form.querySelectorAll("ol a")].map((link) => [
        link.textContent,
        link.getAttribute("href").replace(/^\/pcm-lang\/([^#]*)/, "$1index.html"),
      ]),
      excerpts: [...form.querySelectorAll("ol p")].map((excerpt) => excerpt.textContent),
    });
  }
  return found;
}

/** Returns what the box of the copy lists for each text, in the browser. */
async function offlineResults(tab, texts) {
  await tab.visit("about/index.html");
  return tab.page.evaluate(
    async (all, root) => {
      const form = document.querySelector("nav.menu form.site-search");
      const input = form.querySelector("input");
      const status = form.querySelector("[role=status]");
      const type = (text) => {
        input.value = text;
        input.dispatchEvent(new Event("input"));
      };
      const found = [];
      for (const text of all) {
        type(""); // empties the status at once
        type(text);
        for (const end = Date.now() + 10_000; !status.textContent && Date.now() < end; ) {
          await new Promise((resolve) => setTimeout(resolve, 5));
        }
        found.push({
          message: status.textContent,
          links: [...form.querySelectorAll("ol a")].map((/** @type {HTMLAnchorElement} */ link) => [
            link.textContent,
            link.href.replace(root, ""),
          ]),
          excerpts: [...form.querySelectorAll("ol p")].map((excerpt) => excerpt.textContent),
        });
      }
      return found;
    },
    texts,
    tab.url(""),
  );
}

test("every search of the live site's tests lists the same results in the same order", async (t) => {
  const names = vocabularyRows()
    .filter(hasOwnPage)
    .map((row) => row.Name);
  const texts = [
    ...names,
    ...["inStr(", 'MID("abc", 2)'],
    ...[...searches, ...givenWords].map(([text]) => text),
    ...["§§§", "the", "function"], // no page, and a great many
  ];
  const offlineParts = inParts(texts, 6).map(async (part) => offlineResults(await openCopy(t, browser), part));
  const [live, ...offline] = await Promise.all([liveResults(texts), ...offlineParts]);
  assert.equal(live.filter(({ links }) => links.length).length, texts.length - 1);
  offline.flat().forEach((found, i) => assert.deepEqual(found, live[i], texts[i]));
  assert.equal(offline.flat().length, texts.length);
});
