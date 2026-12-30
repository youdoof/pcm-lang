// The front page.
import * as assert from "node:assert/strict";
import { test } from "node:test";
import { liveGuides } from "./support/guides.js";
import { newWords, usedTooEarly } from "./support/new-words.js";
import { readPage, textOf } from "./support/site.js";
import { buildVariant } from "./support/variant.js";
import { groupAddress, groupTasks } from "./support/vocabulary.js";

const page = readPage("");
const main = page.querySelector("main");
const links = [...main.querySelectorAll("a")].map((link) => link.getAttribute("href"));

test("the search comes first, then the tasks, then the pages for beginners", () => {
  assert.equal(textOf(main.querySelector("h1")), "What do you want to do?");
  const parts = [
    "form.site-search[role=search]",
    ".tasks a",
    'a[href="/pcm-lang/getting-started/"]',
    'a[href="/pcm-lang/why/"]',
    'a[href="/pcm-lang/reference/core-syntax/"]',
    'a[href="/pcm-lang/guides/"]',
    'a[href="/pcm-lang/tools/pcm-lint/"]',
  ];
  const all = [...main.querySelectorAll("*")];
  const places = parts.map((part) => all.indexOf(main.querySelector(part)));
  assert.ok(!places.includes(-1), `${places}`);
  assert.deepEqual(
    places,
    places.toSorted((a, b) => a - b),
  );
  assert.ok([...main.querySelectorAll("h2")].some((heading) => textOf(heading) === "New to PCM?"));
});

test("the tab and link previews show the name of the site, not the question", () => {
  assert.equal(textOf(page.querySelector("title")), "PCM Language Reference");
});

test("the page says which CALYPSO it was checked against", () => {
  assert.ok(textOf(main).includes("Checked against CALYPSO 2021. Other versions may differ."));
});

/** Returns the groups of a front page as a reader sees them, each with its tasks: [name, address]. */
const tasksOn = (document) =>
  [...document.querySelectorAll("main .tasks section")].map((section) => {
    const [group, ...tasks] = [...section.querySelectorAll("h2 a, li a")].map((link) => [
      textOf(link),
      link.getAttribute("href"),
    ]);
    return { group, tasks };
  });

test("every group stands there with all its tasks, and each leads to the group's overview", () => {
  const groups = tasksOn(page);
  assert.equal(groups.length, 10);
  assert.deepEqual(
    groups.map(({ group: [group], tasks }) => ({ group, tasks: tasks.map(([task]) => task) })),
    groupTasks().map(({ group, tasks }) => ({ group, tasks: tasks.map(({ task }) => task) })),
  );
  for (const { group, tasks } of groups) {
    const address = groupAddress(group[0]);
    assert.equal(group[1], address);
    for (const [task, link] of tasks) {
      assert.ok(link === address || link.startsWith(`${address}#`), `${task}: ${link}`);
    }
  }
});

test("a task leads to its own heading on the overview, and comes from the data", (t) => {
  const { read } = buildVariant(t, {
    "site/content/reference/functions/string-handling.md": () => "# String Handling\n\nText.\n",
    "site/data/functions.json": (text) => text.replaceAll("Character codes", "Codes, and what they mean"),
  });
  const { group, tasks } = tasksOn(read("")).find((one) => one.group[0] === "String Handling");
  const address = "/pcm-lang/reference/functions/string-handling/";
  assert.deepEqual(group, ["String Handling", address]);
  assert.deepEqual(tasks, [
    ["Join and build Strings", `${address}#join-and-build-strings`],
    ["Turn Numbers into Strings, and back", `${address}#turn-numbers-into-strings-and-back`],
    ["Search and cut Strings", `${address}#search-and-cut-strings`],
    ["Codes, and what they mean", `${address}#codes-and-what-they-mean`],
  ]);
});

test("the page leads to every guide, language page and tool of the menu", () => {
  const menu = [...page.querySelectorAll("nav.menu a")].map((link) => link.getAttribute("href"));
  const wanted = menu.filter((link) => /^\/pcm-lang\/(guides|reference|tools)\/(?!functions\/.)/.test(link));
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
