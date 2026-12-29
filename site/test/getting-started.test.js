// The page /getting-started/. make check-docs runs its scripts through both
// tools and compares the output it shows.
import * as assert from "node:assert/strict";
import { test } from "node:test";
import { newWords, usedTooEarly } from "./support/new-words.js";
import { readPage, textOf } from "./support/site.js";

const page = readPage("getting-started/");
const main = page.querySelector("main");
const text = textOf(main);
const links = [...main.querySelectorAll("a")].map((link) => link.getAttribute("href"));

test("the page shows a script without its endif, the finding, and the script with it", () => {
  const [broken, fixed, ...more] = [...main.querySelectorAll("pre.shiki")].map((code) => code.textContent.trimEnd());
  assert.deepEqual(more, []);
  assert.match(broken, /^if .* then$/m);
  assert.doesNotMatch(broken, /endif/);
  assert.equal(fixed, `${broken}\nendif`);
  const [finding] = text.match(/\S+:\d+: error: .*? \[unclosed-block\]/) ?? [];
  assert.ok(finding);
  assert.ok(text.indexOf(finding) < text.lastIndexOf("measured = 27"), "the finding comes before the repair");
});

test("a word in italics is a new word, explained where it first stands", () => {
  const words = newWords(main);
  for (const word of [
    "script",
    "statement",
    "parameter",
    "text",
    "function",
    "condition",
    "block",
    "terminal",
    "expression",
    "formula",
  ]) {
    assert.ok(words.includes(word), `${word} is not explained`);
  }
  assert.deepEqual(usedTooEarly(main), []);
});

test("the page says what pcm-lint cannot know, and that nobody ran the steps", () => {
  assert.match(text, /getActual\("Bore"\)\.diameter/);
  assert.match(text, /does not know whether your measurement plan has a feature named "Bore"/);
  assert.match(text, /not verified on an installed 2021 build/);
});

test("what only we say about the traffic light is marked as not verified", () => {
  assert.match(text, /traffic light [^.]*\(not verified on an installed 2021 build\)/);
});

test("the page leads to the install page, the language pages and the guides", () => {
  for (const address of [
    "tools/install/",
    "reference/",
    "reference/control-flow/#branch-with-if",
    "reference/where-code-goes/#scripts-formulas-and-compute",
    "guides/",
  ]) {
    assert.ok(
      links.some((link) => link.startsWith(`/pcm-lang/${address}`)),
      address,
    );
  }
});
