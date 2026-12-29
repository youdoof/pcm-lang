// The pages of docs/reference/, read in place.
import * as assert from "node:assert/strict";
import { readdirSync, readFileSync } from "node:fs";
import * as path from "node:path";
import { test } from "node:test";
import { pageAddresses, readPage, repoDir, textOf } from "./support/site.js";

// The addresses are fixed: people keep links to them.
const headings = {
  "reference/": "PCM Language Reference",
  "reference/core-syntax/": "Core syntax",
  "reference/parameters/": "Parameters and indexed access",
  "reference/expressions/": "Expressions and function calls",
  "reference/control-flow/": "Control flow",
  "reference/keywords/": "Statement words, operators, and built-in values",
  "reference/functions/": "Built-in functions",
  "reference/attributes/": "Attributes",
  "reference/measurement-plan-context/": "Scripts, formulas, and measurement-plan context",
  "reference/pcm-files/": "PCM files in a measurement plan",
};

test("each Reference page has its address, and its first heading as the title", () => {
  for (const [address, heading] of Object.entries(headings)) {
    const page = readPage(address);
    assert.deepEqual([...page.querySelectorAll("h1")].map(textOf), [heading], address);
    const tab = address === "reference/" ? "PCM Language Reference" : `${heading} - PCM Language Reference`;
    assert.equal(page.title, tab, address);
  }
});

// The site shows what these hold in the list of all functions.
const inTheList = ["function-groups.md", "other-names.md"];

test("every other file in docs/reference/ is a page, and all stay plain GitHub Markdown", () => {
  const folder = path.join(repoDir, "docs/reference");
  const files = readdirSync(folder).filter((file) => file.endsWith(".md"));
  const list = "reference/functions/"; // made from the function files
  const pages = Object.keys(headings).filter((address) => address !== list);
  assert.equal(files.filter((file) => !inTheList.includes(file)).length, pages.length);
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

test("every page about the language says near its title that it describes CALYPSO 2021", () => {
  const pages = pageAddresses().filter((address) => address.startsWith("reference/"));
  assert.ok(pages.includes("reference/functions/instr/"));
  for (const address of pages) {
    const belowTitle = readPage(address).querySelector("h1").nextElementSibling;
    assert.equal(textOf(belowTitle.querySelector(".describes")), "Describes CALYPSO 2021", address);
  }
  assert.ok(!textOf(readPage("about/").querySelector("main")).includes("Describes CALYPSO 2021"));
});

test("no page shows a comment that is meant for maintainers", () => {
  for (const address of pageAddresses()) {
    assert.doesNotMatch(readPage(address).toString(), /<!--/, address);
  }
});
