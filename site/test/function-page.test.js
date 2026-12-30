// The page of one function, /reference/functions/<name>/.
import * as assert from "node:assert/strict";
import { test } from "node:test";
import { readPage, textOf } from "./support/site.js";

const page = readPage("reference/functions/instr/");
const article = page.querySelector("main");

test("the tab and the only main heading name the function", () => {
  assert.equal(page.title, "inStr - PCM Language Reference");
  assert.deepEqual([...page.querySelectorAll("h1")].map(textOf), ["inStr"]);
});

test("the evidence badge and the description follow the name", () => {
  assert.equal(textOf(article.querySelector(".badge")), "Observed in CALYPSO");
  assert.equal(textOf(article.querySelector(".description")), "Position of the first match of one text in another.");
});

test("the call form is the function file's, coloured", () => {
  const call = article.querySelector(".calls pre.shiki");
  assert.equal(call.textContent, "inStr([startIndex], text, search)");
  assert.ok(call.querySelector("span[style*='--shiki-light']"));
});

test("the group and the manual page are given, and no notes that the function's own file repeats", () => {
  const facts = Object.fromEntries(
    [...article.querySelectorAll(".facts dt")].map((term) => [textOf(term), textOf(term.nextElementSibling)]),
  );
  assert.equal(facts.Group, "String Handling");
  assert.equal(facts.Manual, "“Character string functions in PCM” (p. 1-65)");
  assert.equal(facts.Notes, undefined, "its own file says it all");
});

test("the example comes from the function's own file, coloured", () => {
  const heading = [...article.querySelectorAll("h2")].find((h2) => textOf(h2) === "Example");
  const script = heading.nextElementSibling;
  assert.ok(script.matches("pre.shiki"));
  assert.match(script.textContent, /inStr\(4, "abcabc", "bc"\)/);
  assert.ok(script.querySelector("span[style*='--shiki-dark']"));
});

test("the parts stand in the fixed order, and empty ones are left out", () => {
  const all = [...article.querySelectorAll("*")];
  const places = [".badge", ".description", ".calls", ".facts", "h2"].map((part) =>
    all.indexOf(article.querySelector(part)),
  );
  assert.deepEqual(
    places,
    places.toSorted((a, b) => a - b),
  );
  assert.deepEqual([...article.querySelectorAll("h2")].map(textOf), ["Example", "Behavior"]);
});

const mainOf = (name) => readPage(`reference/functions/${name}/`).querySelector("main");

test("each call form stands in a block of its own", () => {
  const calls = [...mainOf("getmaxactual").querySelectorAll(".calls pre.shiki")].map((call) => call.textContent);
  assert.ok(calls.length > 1);
  assert.ok(
    calls.every((call) => /^getMaxActual\([^)]*\)[.\w]*$/.test(call)),
    calls.join("\n"),
  );
});

test("a line below the call form explains the signs it uses, and only those", () => {
  const hint = (name) => mainOf(name).querySelector(".notation");
  assert.equal(textOf(hint("instr")), "[ ] marks an optional parameter. How to read a call");
  assert.equal(
    hint("instr").querySelector("a").getAttribute("href"),
    "/pcm-lang/reference/functions/#how-to-read-call-description-and-notes",
  );
  assert.equal(textOf(hint("max")), "... repeats the parameter before it. How to read a call");
  assert.equal(textOf(hint("basesystem")), ".attribute stands for the attribute to read. How to read a call");
  assert.equal(
    textOf(hint("getactual")),
    "[ ] marks an optional parameter. .attribute stands for the attribute to read. How to read a call",
  );
  assert.equal(hint("abs"), null);
});

test("the group leads to its place in the list", () => {
  const group = (name) => mainOf(name).querySelector(".facts dd a").getAttribute("href");
  assert.equal(group("instr"), "/pcm-lang/reference/functions/#string-handling");
  assert.equal(group("inquire"), "/pcm-lang/reference/functions/#input--output");
});

test("the page of an undocumented function says that it is not tested, and shows no empty part", () => {
  const main = mainOf("zipdir");
  assert.equal(textOf(main.querySelector("h1")), "zipDir");
  assert.equal(textOf(main.querySelector(".evidence .badge")), "Not tested");
  assert.deepEqual([...main.querySelectorAll(".facts dt, .facts dd")].map(textOf), ["Group", "Undocumented functions"]);
  assert.equal(main.querySelector(".description, .calls, h2"), null);
});

test("in long notes, each evidence label starts a paragraph", () => {
  const notes = [...mainOf("setfilter").querySelectorAll(".facts dd:last-child p")].map(textOf);
  assert.equal(notes.length, 3);
  assert.match(notes[0], /^Exercised by coupon bundle 1 /);
  assert.match(notes[1], /^Documented without subelement, /);
  assert.match(notes[2], /^Observed in CALYPSO the run’s call /);
});

test("a link inside the notes leads to the page of the site", () => {
  const links = [...mainOf("angle").querySelectorAll(".facts dd:last-child p a")].map((link) =>
    link.getAttribute("href"),
  );
  assert.ok(
    links.some((link) => link.startsWith("/pcm-lang/reference/core-syntax/#")),
    links.join(" "),
  );
});

test("behavior that only this function has comes from its own file, with badges", () => {
  const heading = mainOf("round").querySelector("#behavior");
  assert.match(textOf(heading.nextElementSibling), /^Documented round\(value\[,figures\]\) returns the value rounded /);
  assert.equal(textOf(heading.nextElementSibling.querySelector(".badge")), "Documented");
});

const readMore = (name) => {
  const heading = mainOf(name).querySelector("#read-more");
  return (
    heading &&
    [...heading.nextElementSibling.querySelectorAll("a")].map((link) => [textOf(link), link.getAttribute("href")])
  );
};

test("Read more comes last, and leads to the sections of the Reference that use the function", () => {
  assert.deepEqual([...mainOf("round").querySelectorAll("h2")].map(textOf), ["Behavior", "Read more"]);
  assert.deepEqual(readMore("round"), [
    ["Core syntax: How computed values display", "/pcm-lang/reference/core-syntax/#how-computed-values-display"],
  ]);
  assert.deepEqual(readMore("message"), [
    ["Control flow: Jump with goto", "/pcm-lang/reference/control-flow/#jump-with-goto"],
  ]);
  assert.deepEqual(readMore("readpcmfile")[1], [
    "Where code goes and when it runs: A file name without a path",
    "/pcm-lang/reference/where-code-goes/#a-file-name-without-a-path",
  ]);
});

test("a function that no other section uses has no Read more", () => {
  assert.equal(readMore("instr"), null);
  assert.equal(readMore("arccos"), null);
});

test("a function without a file of its own has the generated parts alone", () => {
  assert.equal(mainOf("arccos").querySelectorAll("h2").length, 0);
  assert.deepEqual([...mainOf("arccos").querySelectorAll(".facts dt")].map(textOf), ["Group", "Manual"]);
});
