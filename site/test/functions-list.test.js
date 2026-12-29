// The functions the site holds: a page for each one with a file, and all
// names in the list /reference/functions/.
import * as assert from "node:assert/strict";
import { test } from "node:test";
import { pageAddresses, readPage, textOf } from "./support/site.js";
import {
  groupsIntro,
  groupTexts,
  hasOwnPage,
  isStatementWord,
  plainText,
  vocabularyRows,
} from "./support/vocabulary.js";

const rows = vocabularyRows();
const list = readPage("reference/functions/").querySelector("main");

/** The rows of the list as a reader sees them, each with the heading above it. */
const listed = [];
let heading;
for (const element of list.querySelectorAll("h2, h3, table.functions tbody tr")) {
  if (element.localName === "tr") {
    const [name, description, evidence] = element.children;
    listed.push({
      group: textOf(heading),
      name: textOf(name),
      link: name.querySelector("a")?.getAttribute("href"),
      description,
      evidence,
    });
  } else {
    heading = element;
  }
}
const rowOf = (name) => listed.find((row) => row.name === name);

test("exactly the functions with a file have a page", () => {
  const files = rows.filter(hasOwnPage).map((row) => row.Name);
  const documented = rows.filter((row) => row.labels.includes("Documented") && !isStatementWord(row));
  assert.equal(documented.length, 208); // the functions in the manual, which does not change
  assert.deepEqual(
    files,
    documented.map((row) => row.Name),
  );
  const expected = files.map((name) => `reference/functions/${name.toLowerCase()}/`);
  const pages = pageAddresses().filter((address) => /^reference\/functions\/./.test(address));
  assert.deepEqual(pages, expected.sort());
});

test("the list holds all names, in the groups and the order of the files", () => {
  assert.deepEqual(
    listed.map(({ group, name }) => `${group}: ${name}`),
    rows.map((row) => `${row.group}: ${row.Name}`),
  );
  const groups = [...new Set(listed.map((row) => row.group))];
  assert.deepEqual(groups.slice(0, 4), ["Operators", "Mathematical Functions", "String Handling", "Input / Output"]);
  assert.deepEqual(groups.slice(-4), ["DMIS", "DMIS Preprocessor", "Private", "Internal"]);
});

test("the manual's section name stands in smaller text below the name of its group", () => {
  const below = [...list.querySelectorAll("h2")].find((h2) => textOf(h2) === "String Handling").nextElementSibling;
  assert.equal(textOf(below.querySelector("sub")), "In the manual: “Character string functions in PCM”");
});

test("each group has its text below its heading", () => {
  const expected = groupTexts();
  assert.equal(expected.length, 18);
  const headings = [...list.querySelectorAll("h2, h3")].filter((heading) =>
    expected.some(([group]) => group === textOf(heading)),
  );
  const texts = headings.map((heading) => {
    const text = [];
    for (let next = heading.nextElementSibling; next?.localName === "p"; next = next.nextElementSibling) {
      text.push(textOf(next));
    }
    return [textOf(heading), text.join(" ")];
  });
  assert.deepEqual(texts, expected);
});

test("the text about all groups stands above the first one", () => {
  const text = [];
  let next = [...list.querySelectorAll("h2")].find((h2) => textOf(h2) === "The groups").nextElementSibling;
  for (; next.localName !== "h2"; next = next.nextElementSibling) {
    text.push(...(next.localName === "ul" ? [...next.children] : [next]).map(textOf));
  }
  assert.equal(text.length, 5);
  assert.deepEqual(text, groupsIntro());
});

test("the page explains how to read the list, without the counts and what concerns the source tables alone", () => {
  const explanations = [...list.querySelectorAll("h2")].map(textOf).filter((h2) => !listed.some((r) => r.group === h2));
  assert.deepEqual(explanations, [
    "How to read Call, Description, and Notes",
    "The groups",
    "Not in the Editor’s List",
    "Provenance",
    "Evidence statuses",
  ]);
  assert.doesNotMatch(textOf(list), /cmd\/catalogen|make generate|rows are unprobed\./);
});

test("each name leads to its own page, or to the page that describes it", () => {
  for (const [i, row] of rows.entries()) {
    const link = hasOwnPage(row) ? `/pcm-lang/reference/functions/${row.Name.toLowerCase()}/` : undefined;
    if (!isStatementWord(row)) {
      assert.equal(listed[i].link, link, row.Name);
    }
  }
  for (const name of ["and", "or", "not"]) {
    assert.equal(rowOf(name).link, "/pcm-lang/reference/keywords/#operators");
  }
  for (const name of ["for_next", "if_endif", "if_else_endif", "repeat_until", "selectCase_endSelect"]) {
    assert.equal(rowOf(name).link, "/pcm-lang/reference/control-flow/");
  }
});

test("a name is one link, also when it links to the function's own file", () => {
  const name = [...list.querySelectorAll("table.functions tr td:first-child")].find((cell) => textOf(cell) === "inStr");
  assert.equal(name.innerHTML, '<a href="/pcm-lang/reference/functions/instr/"><code>inStr</code></a>');
});

test("each row has the badge of its evidence, with the explanation", () => {
  const undocumented = listed.filter((row) => textOf(row.evidence) === "Not tested");
  assert.deepEqual(
    undocumented.map((row) => row.name),
    rows.filter((row) => ["Neither label", "Not tested"].includes(row["Evidence status"])).map((row) => row.Name),
  );
  assert.match(
    undocumented[0].evidence.querySelector(".badge-note").textContent,
    /We don't know how to call it or what it does\./,
  );
  assert.equal(textOf(rowOf("inStr").evidence), "Observed in CALYPSO");
  assert.equal(textOf(rowOf("arccos").evidence), "Documented");
});

test("a row describes its function, and a name without a page of its own keeps its notes", () => {
  assert.equal(listed.length, 342);
  for (const [i, row] of rows.entries()) {
    const text = hasOwnPage(row) ? row.Description : row.Notes;
    assert.equal(textOf(listed[i].description), text === "—" ? "" : plainText(text), row.Name);
  }
  assert.equal(textOf(rowOf("inStr").description), "Position of the first match of one text in another.");
  assert.match(textOf(rowOf("sqared").description), /^The build has it only in the DMIS preprocessor’s tables\./);
  assert.match(
    rowOf("and").description.innerHTML,
    /href="\/pcm-lang\/reference\/expressions\/#operator-precedence-and-parentheses"/,
  );
  assert.equal(textOf(rowOf("convert").description), "");
  assert.match(
    textOf(rowOf("getActualCurvePoint").description),
    /What the function returns for an existing feature is not/,
  );
});

test("a link to other-names.md, which is no page, leads to the list too", () => {
  const texts = { "reference/keywords/": "rows of their own", "tools/pcm-lint/": "other names" };
  for (const [address, text] of Object.entries(texts)) {
    const link = [...readPage(address).querySelectorAll("main a")].find((link) => textOf(link) === text);
    assert.equal(link.getAttribute("href"), "/pcm-lang/reference/functions/", address);
  }
  for (const address of pageAddresses()) {
    assert.ok(!readPage(address).querySelector('a[href*="other-names.md"]'), address);
  }
});

test("links from the other Reference pages to the folder of the function files lead to the list", () => {
  for (const address of ["reference/", "reference/keywords/", "reference/attributes/"]) {
    const links = [...readPage(address).querySelectorAll("main a")].map((link) => link.getAttribute("href"));
    assert.ok(links.includes("/pcm-lang/reference/functions/"), address);
  }
});
