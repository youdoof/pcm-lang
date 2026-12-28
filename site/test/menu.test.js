// The menu and the contents list of every page.
import * as assert from "node:assert/strict";
import { test } from "node:test";
import { pageAddresses, readPage, textOf } from "./support/site.js";

const linksIn = (page, part) => [...page.querySelectorAll(`${part} a`)].map((link) => [textOf(link), link.getAttribute("href")]);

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
    const marked = [...page.querySelectorAll('nav.menu [aria-current="page"]')].map((link) => link.getAttribute("href"));
    assert.deepEqual(marked, listed ? [`/pcm-lang/${address}`] : [], address);
  }
});

test("the menu holds every page but those that a list on another page leads to", () => {
  const listedElsewhere = /^(reference\/functions|examples)\/[^/]+\/$|^why\/$/;
  const menu = new Set(linksIn(readPage(""), "nav.menu").map(([, href]) => href));
  const missing = pageAddresses().filter((address) => !listedElsewhere.test(address) && !menu.has(`/pcm-lang/${address}`));
  assert.deepEqual(missing, []);
});

test("every page has a contents list of its headings", () => {
  const headings = (address) => [...readPage(address).querySelectorAll("main :is(h2, h3)")].map((heading) => [textOf(heading), `#${heading.id}`]);
  assert.equal(headings("reference/pcm-files/").length, 7);
  for (const address of pageAddresses().filter((page) => page !== "")) {
    assert.deepEqual(linksIn(readPage(address), "nav.contents"), headings(address), address);
  }
});
