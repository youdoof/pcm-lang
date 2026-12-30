// The Functions page: the groups, then every function with a page, from A to Z.
import * as assert from "node:assert/strict";
import { test } from "node:test";
import { pageAddresses, readPage, textOf } from "./support/site.js";
import {
  groupAddress,
  groupsIntro,
  groupTasks,
  hasOwnPage,
  isStatementWord,
  vocabularyRows,
} from "./support/vocabulary.js";

const rows = vocabularyRows();
const address = "/pcm-lang/reference/functions/";
const main = readPage("reference/functions/").querySelector("main");
const linksIn = (element) =>
  [...element.querySelectorAll("a")].map((link) => [textOf(link), link.getAttribute("href")]);

test("exactly the groups and the functions with a file have a page", () => {
  const files = rows.filter(hasOwnPage).map((row) => row.Name);
  const documented = rows.filter((row) => row.labels.includes("Documented") && !isStatementWord(row));
  assert.equal(documented.length, 208); // the functions in the manual, which does not change
  const undocumented = rows.filter((row) => hasOwnPage(row) && !documented.includes(row));
  assert.deepEqual([...new Set(undocumented.map((row) => row.group))], ["Undocumented functions"]);
  assert.equal(undocumented.length, 16);
  assert.equal(files.length, 208 + 16);
  const expected = [
    ...files.map((name) => `${address}${name.toLowerCase()}/`),
    ...groupTasks().map(({ group }) => groupAddress(group)),
  ];
  const pages = pageAddresses().filter((page) => /^reference\/functions\/./.test(page));
  assert.deepEqual(
    pages.map((page) => `/pcm-lang/${page}`),
    expected.sort(),
  );
});

test("the groups come first, each with a link to its overview and its number of functions", () => {
  assert.equal(textOf(main.querySelector("h2")), "Groups");
  const groups = main.querySelector("h2 ~ ul");
  assert.deepEqual(
    [...groups.children].map((item) => [...linksIn(item)[0], textOf(item)]),
    groupTasks().map(({ group, tasks }) => {
      const count = tasks.flatMap((task) => task.functions).length;
      return [group, groupAddress(group), `${group} ${count} functions`];
    }),
  );
  const intro = [];
  for (let next = main.querySelector("h2").nextElementSibling; next.localName === "p"; ) {
    intro.push(textOf(next));
    next = next.nextElementSibling;
  }
  assert.deepEqual(intro, groupsIntro());
});

test("the editor's groups Operators and Conditions / Loops lead to the pages about the language", () => {
  const more = main.querySelectorAll("h2 ~ ul")[1];
  assert.deepEqual(linksIn(more), [
    ["Operators", "/pcm-lang/reference/core-syntax/#operators"],
    ["Conditions / Loops", "/pcm-lang/reference/control-flow/"],
  ]);
});

test("then every function with a page stands from A to Z, below its letter", () => {
  assert.deepEqual([...main.querySelectorAll("h2")].map(textOf), ["Groups", "A to Z"]);
  const listed = [...main.querySelectorAll("h3")].flatMap((heading) =>
    linksIn(heading.nextElementSibling).map((link) => [textOf(heading), ...link]),
  );
  const names = rows.filter(hasOwnPage).map((row) => row.Name);
  names.sort((a, b) => (a.toLowerCase() < b.toLowerCase() ? -1 : 1));
  assert.deepEqual(
    listed,
    names.map((name) => [name[0].toUpperCase(), name, `${address}${name.toLowerCase()}/`]),
  );
});

test("the table of all names is gone, with what explained it", () => {
  assert.equal(main.querySelector("table, .functions, .badge"), null);
  assert.doesNotMatch(textOf(main), /Provenance|function tables|for_next/);
});

test("links to the folder of the function files lead here, and those to the other names to GitHub", () => {
  for (const page of ["reference/", "reference/attributes/", "tools/pcm-lint/"]) {
    assert.ok(
      linksIn(readPage(page).querySelector("main")).some(([, href]) => href === address),
      page,
    );
  }
  const link = linksIn(readPage("tools/pcm-lint/").querySelector("main")).find(([text]) => text === "other names");
  assert.equal(link[1], "https://github.com/youdoof/pcm-lang/blob/master/docs/reference/other-names.md");
});
