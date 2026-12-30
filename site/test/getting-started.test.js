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
    "String",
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

test("the page says what pcm-lint cannot know", () => {
  assert.match(text, /getActual\("Bore"\)\.diameter/);
  assert.match(text, /does not know whether your measurement plan has a feature named "Bore"/);
});

test("the page says near the top that nobody ran these steps", () => {
  const line =
    "Not verified: Nobody has run these exact steps in CALYPSO yet. Try it in a measurement plan made for testing.";
  const paragraphs = [...main.querySelectorAll("p")].map(textOf);
  assert.ok(paragraphs.slice(0, 2).includes(line), paragraphs.slice(0, 2).join(" | "));
});

test("what only we say about the traffic light is marked as not verified", () => {
  assert.match(text, /Not verified: [^.]*traffic light/);
});

test("the scripts show their value with display, and the page ends by leading on", () => {
  const scripts = [...main.querySelectorAll("pre.shiki")].map((code) => code.textContent);
  for (const script of scripts) {
    assert.match(script, /display\(/);
    assert.doesNotMatch(script, /message\(/);
  }
  const last = [...main.querySelectorAll("ul")].at(-1);
  const ends = [...last.querySelectorAll("a")].map((link) => link.getAttribute("href")).slice(-2);
  assert.deepEqual(ends, ["/pcm-lang/reference/where-code-goes/", "/pcm-lang/guides/"]);
});

test("the page leads to the install page, the language pages and the guides", () => {
  for (const address of [
    "tools/install/",
    "reference/",
    "reference/control-flow/#a-block-with-no-last-line",
    "reference/where-code-goes/#try-code-with-compute",
    "guides/",
  ]) {
    assert.ok(
      links.some((link) => link.startsWith(`/pcm-lang/${address}`)),
      address,
    );
  }
});
