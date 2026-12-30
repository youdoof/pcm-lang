// The menu and the contents list of every page.
import * as assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import * as path from "node:path";
import { test } from "node:test";
import { liveGuides } from "./support/guides.js";
import { pageAddresses, publicDir, readPage, textOf } from "./support/site.js";
import { buildVariant } from "./support/variant.js";
import { groupAddress, groupTasks, hasOwnPage, vocabularyRows } from "./support/vocabulary.js";

const linksIn = (page, part) =>
  [...page.querySelectorAll(`${part} a`)].map((link) => [textOf(link), link.getAttribute("href")]);
const childrenOf = (element, name) => [...element.children].filter((child) => child.localName === name);
const functions = "/pcm-lang/reference/functions/";

/**
 * Returns the list items of a part of the menu as a reader sees them: the text
 * and address of a link, the name of what opens and closes, or a task, and what
 * stands below each.
 */
function entriesOf(list) {
  return childrenOf(list, "li").map((item) => {
    const box = childrenOf(item, "details")[0] ?? item;
    const [link] = childrenOf(box, "a");
    const [name] = [...childrenOf(box, "summary"), ...childrenOf(box, "span")];
    const [below] = childrenOf(box, "ul");
    return {
      name: textOf(link?.querySelector("code") ?? link ?? name), // without the "!" of a warning
      address: link?.getAttribute("href"),
      opens: box !== item,
      below: below ? entriesOf(below) : [],
    };
  });
}
const menuOf = (page) => entriesOf(page.querySelector("nav.menu .menu-list > ul"));
const pairs = (entries) => entries.map(({ name, address }) => [name, address]);

test("the list has the seven entries of the site plan, in its order", () => {
  const entries = menuOf(readPage("reference/control-flow/"));
  assert.deepEqual(pairs(entries), [
    ["Home", "/pcm-lang/"],
    ["Getting started", "/pcm-lang/getting-started/"],
    ["How-to guides", undefined],
    ["PCM language", undefined],
    ["Functions", functions],
    ["Tools", undefined],
    ["About", "/pcm-lang/about/"],
  ]);
  const below = (name) => pairs(entries.find((entry) => entry.name === name).below);
  assert.deepEqual(below("How-to guides"), [
    ["Overview of How-to guides", "/pcm-lang/guides/"],
    // guides.test.js knows which guides there are.
    ...liveGuides.map((guide) => [guide.title, guide.address]),
  ]);
  assert.deepEqual(below("PCM language"), [
    ["Overview of PCM language", "/pcm-lang/reference/"],
    ["Core syntax", "/pcm-lang/reference/core-syntax/"],
    ["Where code goes and when it runs", "/pcm-lang/reference/where-code-goes/"],
    ["Parameters", "/pcm-lang/reference/parameters/"],
    ["Control flow", "/pcm-lang/reference/control-flow/"],
    ["Attributes", "/pcm-lang/reference/attributes/"],
  ]);
  assert.deepEqual(below("Tools"), [
    ["Overview of Tools", "/pcm-lang/tools/"],
    ["Install", "/pcm-lang/tools/install/"],
    ["pcm-lint", "/pcm-lang/tools/pcm-lint/"],
    ["pcm-fmt", "/pcm-lang/tools/pcm-fmt/"],
    ["VS Code", "/pcm-lang/tools/vscode/"],
    ["Notepad++", "/pcm-lang/tools/notepadpp/"],
    ["Pygments", "/pcm-lang/tools/pygments/"],
  ]);
  for (const entry of entries) {
    assert.equal(entry.opens, entry.address === undefined, `${entry.name}: a link does not open and close too`);
  }
});

test("below Functions stand the groups, and in each its functions under their tasks", () => {
  const groups = menuOf(readPage("about/")).find((entry) => entry.name === "Functions").below;
  assert.equal(groups.length, 10);
  assert.deepEqual(
    groups.map(({ name, opens, below: [, ...tasks] }) => ({
      group: name,
      opens,
      tasks: tasks.map((task) => ({ task: task.name, functions: pairs(task.below) })),
    })),
    groupTasks().map(({ group, tasks }) => ({
      group,
      opens: true,
      tasks: tasks.map(({ task, functions: names }) => ({
        task,
        functions: names.map((name) => [name, `${functions}${name.toLowerCase()}/`]),
      })),
    })),
  );
  const cmm = groups.find((group) => group.name === "CMM Access");
  assert.deepEqual(pairs(cmm.below)[0], ["Overview of CMM Access", groupAddress("CMM Access")]);
});

test("every page has the whole list, and is marked in it when it stands there", () => {
  const menu = linksIn(readPage(""), "nav.menu");
  assert.ok(menu.length > 224 + 10 + 7, `${menu.length} links`);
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

test("without JavaScript the search box is hidden, and nothing is missing from the list", () => {
  const page = readPage("about/");
  assert.deepEqual(
    [...page.querySelectorAll("nav.menu .menu-list [hidden]")].map((element) => element.className),
    ["no-match"],
  );
  const css = readFileSync(
    path.join(publicDir, page.querySelector("link[rel=stylesheet]").getAttribute("href").slice("/pcm-lang/".length)),
    "utf8",
  );
  assert.match(css, /@media \(scripting: none\) \{\s*\.site-search \{\s*display: none;/);
});

test("only the section or the group of the page is open", () => {
  const open = (address) =>
    [...readPage(address).querySelectorAll("nav.menu details[open] > summary")].map((summary) => textOf(summary));
  assert.deepEqual(open("reference/functions/deletefile/"), ["File Handling"]);
  assert.deepEqual(open("reference/functions/instr/"), ["String Handling"]);
  assert.deepEqual(open("reference/functions/"), []);
  assert.deepEqual(open("reference/control-flow/"), ["PCM language"]);
  assert.deepEqual(open("reference/"), ["PCM language"]);
  assert.deepEqual(open("tools/pcm-lint/"), ["Tools"]);
  assert.deepEqual(open("guides/pattern-order/"), ["How-to guides"]);
  assert.deepEqual(open(""), []);
  assert.deepEqual(open("why/"), []);
  for (const address of pageAddresses()) {
    const current = readPage(address).querySelector('nav.menu [aria-current="page"]');
    assert.ok(!current?.closest("details:not([open])"), `${address} is marked where nobody sees it`);
  }
});

test("a function with a warning has a mark in the list, which is read aloud", (t) => {
  const { read } = buildVariant(t, {
    "site/data/functions.json": (text) => {
      const data = JSON.parse(text);
      for (const one of data.functions) {
        one.warning = ["deleteFile", "copyFile"].includes(one.name) ? "This can destroy a file." : "";
      }
      return JSON.stringify(data);
    },
  });
  for (const address of ["reference/functions/deletefile/", "about/"]) {
    const marks = [...read(address).querySelectorAll("nav.menu .risk")];
    assert.deepEqual(
      marks.map((mark) => textOf(mark.closest("a"))),
      ["copyFile ! has a warning", "deleteFile ! has a warning"],
    );
    for (const mark of marks) {
      assert.equal(textOf(mark.querySelector("[aria-hidden=true]")), "!");
      assert.equal(textOf(mark.querySelector(".unseen")), "has a warning");
    }
  }
  const warned = vocabularyRows().filter((row) => row.warns);
  assert.equal(readPage("about/").querySelectorAll("nav.menu .risk").length, warned.length);
});

// The pages of the site plan, but those of the groups and of single functions, which
// functions-page.test.js knows, and those of single guides: a mark in a guide's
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
const lists = [[/^why\/$/, ""]];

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

test("a long page has a contents list of its headings, and the page of a function has none", () => {
  const headings = (address) =>
    [...readPage(address).querySelectorAll("main :is(h2, h3)")].map((heading) => [textOf(heading), `#${heading.id}`]);
  assert.equal(headings("reference/control-flow/").length, 7);
  assert.equal(headings(groupAddress("File Handling").slice("/pcm-lang/".length)).length, 7);
  const functionPages = vocabularyRows()
    .filter(hasOwnPage)
    .map((row) => `reference/functions/${row.Name.toLowerCase()}/`);
  for (const address of pageAddresses()) {
    const none = address === "" || functionPages.includes(address) || headings(address).length < 2;
    assert.deepEqual(linksIn(readPage(address), "nav.contents"), none ? [] : headings(address), address);
  }
});
