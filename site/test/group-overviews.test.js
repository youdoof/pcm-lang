// The overview of each group of functions: what it is for, and its functions by task.
import * as assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import * as path from "node:path";
import { test } from "node:test";
import { pageAddresses, readPage, repoDir, textOf } from "./support/site.js";
import { buildVariant } from "./support/variant.js";
import { groupAddress, groupTasks, groupTexts, hasOwnPage, plainText, vocabularyRows } from "./support/vocabulary.js";

const rows = vocabularyRows();
const functions = "/pcm-lang/reference/functions/";
const undocumented = "Undocumented functions";
const overview = (group) => readPage(groupAddress(group).slice("/pcm-lang/".length)).querySelector("main");

const textAbove = (group) => groupTexts().find(([name]) => name === group)[1];

/** Returns the headings of an overview with the functions below each: name, address, description. */
const tasksOn = (main) =>
  [...main.querySelectorAll("ul.functions")].map((list) => ({
    task: textOf(list.previousElementSibling),
    level: list.previousElementSibling.localName,
    functions: [...list.children].map((item) => ({
      name: textOf(item.querySelector("a > code")),
      address: item.querySelector("a").getAttribute("href"),
      description: textOf(item)
        .slice(textOf(item.querySelector("a")).length)
        .trim(),
    })),
  }));

test("each group has an overview: its text, then each task with its functions and their descriptions", () => {
  const groups = groupTasks();
  assert.equal(groups.length, 10);
  for (const { group, tasks } of groups) {
    const main = overview(group);
    assert.equal(textOf(main.querySelector("h1")), group);
    const above = [];
    for (let next = main.querySelector(".evidence").nextElementSibling; next.localName !== "h2"; ) {
      above.push(textOf(next));
      next = next.nextElementSibling;
    }
    assert.equal(above.join(" "), textAbove(group));
    assert.deepEqual(
      tasksOn(main),
      tasks.map(({ task, functions: names }) => ({
        task,
        level: "h2",
        functions: names.map((name) => {
          const { Description: description } = rows.find((row) => row.Name === name);
          return {
            name,
            address: `${functions}${name.toLowerCase()}/`,
            description: description === "—" ? "" : plainText(description),
          };
        }),
      })),
      group,
    );
  }
});

test("an overview shows no call form, no badge of a function and no page of the manual", () => {
  for (const { group } of groupTasks()) {
    const main = overview(group);
    assert.equal(main.querySelector("pre, .calls, .functions .badge"), null, group);
    assert.doesNotMatch(textOf(main), /\bpp?\. \d/, group);
  }
});

// The texts are those that were agreed, word for word.
test("the overview of the undocumented functions warns, and lists the names that have no page as not tested", () => {
  const main = overview(undocumented);
  assert.equal(
    textOf(main.querySelector("blockquote.warning")),
    "Warning: ZEISS does not document or support these functions. They can change or disappear in any version. Some move the machine or overwrite stylus data. Read a function's whole page before you use it.",
  );
  const list = main.querySelector("ul.names");
  const text = list.previousElementSibling;
  assert.equal(textOf(text.previousElementSibling), "Names we have not tested");
  assert.equal(
    textOf(text),
    "Not tested CALYPSO knows these names. We don't know what they do. If you find one in a plan, find out why it is there before you remove it.",
  );
  assert.equal(textOf(text.querySelector(".badge")), "Not tested");
  const names = [...list.children].map(textOf);
  assert.equal(names.length, 102);
  const withoutPage = rows.filter((row) => row.group === undocumented && !hasOwnPage(row)).map((row) => row.Name);
  assert.deepEqual(names, withoutPage.sort());
  assert.ok(names.includes("getActualCurvePoint")); // it ran once, with a feature that does not exist
  assert.equal(list.querySelector("a"), null);
  for (const { group } of groupTasks().slice(0, -1)) {
    assert.equal(overview(group).querySelector("blockquote, .names"), null, group);
  }
});

test("the names of DMIS are on no page but the linter guide, which has a message about them", () => {
  const dmis = rows.filter((row) => row.group === "DMIS names").map((row) => row.Name);
  assert.equal(dmis.length, 8);
  const data = JSON.parse(readFileSync(path.join(repoDir, "site/data/functions.json"), "utf8"));
  const all = [...data.functions.map(({ name }) => name), ...data.groups.flatMap((group) => group.names_without_page)];
  assert.deepEqual(
    all.filter((name) => dmis.includes(name)),
    [],
  );
  // "error" and "P1" are ordinary words too.
  const names = /\b(DMIS|dmisoutput|goHome|inquireTextDMIS|setProbe|sqared)\b/;
  assert.deepEqual(
    pageAddresses().filter((address) => names.test(readPage(address).querySelector("body").textContent)),
    ["tools/pcm-lint/"],
  );
});

test("a new function appears by itself, on the overview and on the Functions page", (t) => {
  const { read } = buildVariant(t, {
    "docs/reference/functions/foo.md": () => "---\nname: foo\n---\n",
    "site/data/functions.json": (text) => {
      const data = JSON.parse(text);
      const cad = data.groups.find((group) => group.name === "CAD");
      const card = {
        calls: ["foo()"],
        citation: "p. 1-1",
        status: "Documented",
        warning: "",
        notes: "",
        read_more: [],
      };
      data.functions.push({ name: "foo", description: "Makes *foo*.", group: cad.name, task: "Make foo", ...card });
      cad.tasks.push({ name: "Make foo", functions: ["foo"] });
      return JSON.stringify(data);
    },
  });
  assert.deepEqual(tasksOn(read("reference/functions/cad/").querySelector("main")).at(-1), {
    task: "Make foo",
    level: "h2",
    functions: [{ name: "foo", address: `${functions}foo/`, description: "Makes foo." }],
  });
  const main = read("reference/functions/").querySelector("main");
  assert.ok(main.querySelector(`.names a[href="${functions}foo/"]`));
  const cad = [...main.querySelectorAll(".groups li")].find((item) => /^CAD/.test(textOf(item)));
  assert.equal(textOf(cad), "CAD 5 functions");
});
