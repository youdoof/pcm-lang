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

test("the call form is the vocabulary page's, coloured", () => {
  const call = article.querySelector(".calls pre.shiki");
  assert.equal(call.textContent, "inStr([startIndex], text, search)");
  assert.ok(call.querySelector("span[style*='--shiki-light']"));
});

test("the group, the manual page and the notes are given", () => {
  const facts = Object.fromEntries(
    [...article.querySelectorAll(".facts dt")].map((term) => [textOf(term), textOf(term.nextElementSibling)]),
  );
  assert.equal(facts.Group, "String Handling");
  assert.equal(facts.Manual, "“Character string functions in PCM” (p. 1-65)");
  assert.match(facts.Notes, /^The manual puts the optional start index first \(p\. 1-65\)\. Observed in CALYPSO the 2026-12-08 run /);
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
  const places = [".badge", ".description", ".calls", ".facts", "h2"].map((part) => all.indexOf(article.querySelector(part)));
  assert.deepEqual(places, places.toSorted((a, b) => a - b));
  assert.deepEqual([...article.querySelectorAll("h2")].map(textOf), ["Example"]);
});
