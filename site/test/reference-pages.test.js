// The pages about the language: the start page, and those of docs/reference/, read in place.
import * as assert from "node:assert/strict";
import { readdirSync, readFileSync } from "node:fs";
import * as path from "node:path";
import { test } from "node:test";
import { pageAddresses, readPage, repoDir, textOf } from "./support/site.js";

// The addresses are fixed: people keep links to them.
const headings = {
  "reference/": "PCM language",
  "reference/core-syntax/": "Core syntax",
  "reference/where-code-goes/": "Where code goes and when it runs",
  "reference/parameters/": "Parameters",
  "reference/control-flow/": "Control flow",
  "reference/functions/": "Functions",
  "reference/attributes/": "Attributes",
};

test("each Reference page has its address, and its first heading as the title", () => {
  for (const [address, heading] of Object.entries(headings)) {
    const page = readPage(address);
    assert.deepEqual([...page.querySelectorAll("h1")].map(textOf), [heading], address);
    assert.equal(page.title, `${heading} - PCM Language Reference`, address);
  }
});

test("the start page has one line for each page about the language, without the evidence rules", () => {
  const main = readPage("reference/").querySelector("main");
  const lines = [...main.querySelectorAll("li")].map((line) => line.querySelector("a").getAttribute("href"));
  assert.deepEqual(
    lines,
    ["core-syntax", "where-code-goes", "parameters", "control-flow", "attributes"].map(
      (name) => `/pcm-lang/reference/${name}/`,
    ),
  );
  assert.equal(main.querySelector(".badge"), null);
  assert.match(textOf(main), /CALYPSO 2021/);
});

// These stay on GitHub. The overviews of the groups show what the last two hold.
const notPages = ["README.md", "keywords.md", "function-groups.md", "other-names.md"];

test("every other file in docs/reference/ is a page, and all stay plain GitHub Markdown", () => {
  const folder = path.join(repoDir, "docs/reference");
  const files = readdirSync(folder).filter((file) => file.endsWith(".md"));
  const ownPages = ["reference/", "reference/functions/"]; // from site/content/
  assert.deepEqual(
    files.filter((file) => !notPages.includes(file)).map((file) => `reference/${path.basename(file, ".md")}/`),
    Object.keys(headings)
      .filter((address) => !ownPages.includes(address))
      .sort(),
  );
  const own = pageAddresses().filter((address) => /^reference\/([^/]+\/)?$/.test(address));
  assert.deepEqual(own, Object.keys(headings).sort());
  for (const file of files) {
    assert.match(
      readFileSync(path.join(folder, file), "utf8"),
      /^# /,
      `${file} starts with its title, not with front matter`,
    );
  }
});

test("addresses are lower case and name no CALYPSO version", () => {
  for (const address of pageAddresses()) {
    assert.match(address, /^([a-z][a-z0-9-]*\/)*$/);
    assert.doesNotMatch(address, /20\d\d/);
  }
});

test("every page about the language says near its title, or on the function's card, that it describes CALYPSO 2021", () => {
  const pages = pageAddresses().filter((address) => address.startsWith("reference/"));
  assert.ok(pages.includes("reference/functions/instr/"));
  for (const address of pages) {
    const page = readPage(address);
    const place = page.querySelector(".card") ?? page.querySelector("h1").nextElementSibling;
    assert.equal(textOf(place.querySelector(".describes")), "Describes CALYPSO 2021", address);
  }
  assert.ok(!textOf(readPage("about/").querySelector("main")).includes("Describes CALYPSO 2021"));
});

test("no page shows a comment that is meant for maintainers", () => {
  for (const address of pageAddresses()) {
    assert.doesNotMatch(readPage(address).toString(), /<!--/, address);
  }
});

test("the manual's attributes name the page alone, which leaves room for the description", () => {
  const page = readPage("reference/attributes/");
  const heads = [...page.querySelectorAll("th")].filter((head) => textOf(head) === "Manual page");
  assert.ok(heads.length > 1);
  assert.equal([...page.querySelectorAll("th")].filter((head) => textOf(head) === "Manual citation").length, 0);
  for (const head of heads) {
    const column = [...(head.parentElement?.children ?? [])].indexOf(head);
    for (const row of head.closest("table")?.querySelectorAll("tbody tr") ?? []) {
      assert.match(textOf(row.children[column]), /^pp?\. 1-\d+(–1-\d+)?$/);
    }
  }
});
