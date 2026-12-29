// Every link of every page: to the site, and to this repository on GitHub.
import * as assert from "node:assert/strict";
import { test } from "node:test";
import GitHubSlugger from "github-slugger";
import { readLinks } from "./support/links.js";
import { pageAddresses, readPage } from "./support/site.js";

const pages = new Map(pageAddresses().map((address) => [address, readPage(address)]));
const { problem, broken, checked } = readLinks();

test("every link leads to a page, file or heading that exists", () => {
  assert.ok(checked > 100);
  assert.deepEqual(broken, []);
});

test("the check finds each kind of broken link", () => {
  const github = "https://github.com/youdoof/pcm-lang";
  const cases = [
    ["../parameters/", undefined],
    ["../core-syntax/#operator-precedence-and-parentheses", undefined],
    ["../none/", "the site has no such page"],
    ["../parameters.md", "the site has no such page"],
    ["#none", "the page has no such anchor"],
    ["/reference/", "it leaves /pcm-lang/"],
    [`${github}/blob/master/GLOSSARY.md`, undefined],
    [`${github}/blob/master/NONE.md`, "the repository has no such file"],
    [`${github}/blob/master/docs/lint.md#none`, "the file has no such heading"],
    [`${github}/tree/master/docs/adr`, undefined],
    [`${github}/tree/master/docs/none`, "the repository has no such folder"],
    [`${github}/blob/master/docs/adr`, "the repository has no such file"],
    [`${github}/blob/master/site/content/about.md`, undefined],
  ];
  for (const [link, wrong] of cases) {
    assert.equal(problem("reference/control-flow/", link), wrong, link);
  }
});

test("a link to a page of the site stays on it, and any other goes to GitHub", () => {
  const linksOf = (address) =>
    [...pages.get(address).querySelectorAll("main a")].map((link) => link.getAttribute("href"));
  assert.ok(linksOf("reference/control-flow/").includes("#branch-with-if"));
  assert.ok(linksOf("reference/core-syntax/").includes("/pcm-lang/reference/parameters/#looking-up-a-parameter"));
  assert.ok(linksOf("reference/functions/").includes("https://github.com/youdoof/pcm-lang/blob/master/GLOSSARY.md"));
});

test("a link to a page that is on GitHub alone goes there", () => {
  const blob = "https://github.com/youdoof/pcm-lang/blob/master/";
  const linksOf = (address) =>
    [...pages.get(address).querySelectorAll("main a")].map((link) => link.getAttribute("href"));
  assert.ok(linksOf("reference/functions/").includes(`${blob}docs/reference/keywords.md`));
  assert.ok(linksOf("").includes(`${blob}examples/README.md`));
  // The start page of the language stands for the Reference's README, but does not hold its headings.
  assert.ok(linksOf("reference/attributes/").includes(`${blob}docs/reference/README.md#evidence-labels`));
  assert.ok(linksOf("tools/vscode/").includes("/pcm-lang/reference/"));
});

test("the anchor of each heading is the one GitHub makes", () => {
  let checked = 0;
  for (const [address, page] of pages) {
    const slugger = new GitHubSlugger();
    for (const heading of page.querySelectorAll("main :is(h1, h2, h3, h4, h5, h6)[id]")) {
      assert.equal(heading.id, slugger.slug(heading.textContent), address);
      checked++;
    }
  }
  assert.ok(checked > 60);
});
