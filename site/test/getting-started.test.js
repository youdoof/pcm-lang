// The page /getting-started/. make check-docs runs its scripts through both
// tools and compares the output it shows.
import * as assert from "node:assert/strict";
import { test } from "node:test";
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
  const words = [...main.querySelectorAll("em")].map((word) => word.textContent);
  for (const word of ["script", "statement", "parameter", "text", "function", "condition", "block", "terminal", "expression", "formula"]) {
    assert.ok(words.includes(word), `${word} is not explained`);
  }
  let before = "";
  const walk = (node) => {
    if (["PRE", "BLOCKQUOTE"].includes(node.nodeName)) {
      return; // a script, output or message, which the text around it explains
    }
    if (node.nodeName === "EM") {
      assert.doesNotMatch(before, new RegExp(`\\b${node.textContent}s?\\b`, "i"), `${node.textContent} stands above its explanation`);
    }
    if (node.nodeType === 3) {
      before += node.textContent;
    } else {
      node.childNodes.forEach(walk);
    }
  };
  walk(main);
});

test("the page says what pcm-lint cannot know, and that nobody ran the steps", () => {
  assert.match(text, /getActual\("Bore"\)\.diameter/);
  assert.match(text, /does not know whether your measurement plan has a feature named "Bore"/);
  assert.match(text, /not verified on an installed 2021 build/);
});

test("the page leads to the install page and the Reference", () => {
  for (const address of ["tools/pcm-lint/install/", "reference/", "reference/control-flow/#branch-with-if", "reference/measurement-plan-context/#scripts-formulas-and-compute"]) {
    assert.ok(links.some((link) => link.startsWith(`/pcm-lang/${address}`)), address);
  }
});
