// The page /why/. make check-docs runs its script through both tools and
// compares the output it shows.
import * as assert from "node:assert/strict";
import { test } from "node:test";
import { newWords, usedTooEarly } from "./support/new-words.js";
import { readPage, textOf } from "./support/site.js";

const page = readPage("why/");
const main = page.querySelector("main");
const links = [...main.querySelectorAll("a")].map((link) => link.getAttribute("href"));

test("the page has the title that the site plan gives it", () => {
  assert.equal(textOf(main.querySelector("h1")), "Why write PCM outside CALYPSO");
});

test("what the page says about CALYPSO leads to its evidence", () => {
  for (const address of [
    "reference/measurement-plan-context/#scripts-formulas-and-compute",
    "reference/core-syntax/#common-literal-mistakes",
    "reference/control-flow/#branch-with-if",
    "reference/functions/runpcmfile/",
    "reference/pcm-files/#let-calypso-pick-up-a-script-automatically",
    "tools/pcm-lint/#bare-line-feed-error",
  ]) {
    assert.ok(links.includes(`/pcm-lang/${address}`), address);
  }
});

test("the page says what stays the work of CALYPSO, and leads on", () => {
  assert.match(textOf(main), /does not see your measurement plan/);
  assert.ok(links.includes("/pcm-lang/getting-started/"));
});

test("a programming word is explained where it first stands", () => {
  const words = newWords(main);
  for (const word of ["script", "text editor", "functions", "parameter"]) {
    assert.ok(words.includes(word), `${word} is not explained`);
  }
  assert.deepEqual(usedTooEarly(main), []);
});
