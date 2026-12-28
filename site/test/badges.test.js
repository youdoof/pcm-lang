// The evidence badges, and their full explanation on /about/.
import * as assert from "node:assert/strict";
import { test } from "node:test";
import { pageAddresses, readPage, textOf } from "./support/site.js";

// The wording the badges show, next to the label.
const explanations = {
  Documented: "The CALYPSO 2021 manual says this, on the page given.",
  "Observed in CALYPSO": "We ran this in CALYPSO 2021 and saw this result.",
  "Linter-only": "This describes pcm-lint, not CALYPSO.",
  "Undocumented, not tested": "CALYPSO 2021 has a function with this name. The manual doesn't mention it and we haven't run it.",
};

const about = readPage("about/");

test("every bold evidence label of a page is a badge", () => {
  let badges = 0;
  for (const address of pageAddresses()) {
    const page = readPage(address);
    for (const bold of page.querySelectorAll("strong")) {
      assert.ok(!(textOf(bold).replace(/[:.]$/, "") in explanations), `${address}: ${textOf(bold)}`);
    }
    badges += page.querySelectorAll(".badge").length;
  }
  assert.ok(badges > 100);
});

test("a label at the start of a paragraph loses its colon, and its claim keeps its text", () => {
  const paragraph = [...readPage("reference/core-syntax/").querySelectorAll("p")].find((p) => textOf(p).includes("Start a comment with"));
  assert.equal(textOf(paragraph.querySelector(".badge")), "Documented");
  assert.match(textOf(paragraph), /^Documented Start a comment with \/\/\./);
});

test("each badge can take the focus, and holds its explanation and a link to About", () => {
  for (const address of ["reference/", "reference/expressions/", "reference/functions/instr/"]) {
    const boxes = [...readPage(address).querySelectorAll(".badge-box")];
    assert.ok(boxes.length > 0);
    for (const box of boxes) {
      const badge = box.querySelector("button.badge");
      const label = textOf(badge);
      const note = box.querySelector(".badge-note");
      assert.equal(badge.nextElementSibling, note);
      assert.ok(textOf(note).startsWith(explanations[label]), label);
      assert.equal(badge.getAttribute("aria-description"), explanations[label]);
      const [, anchor] = note.querySelector("a").getAttribute("href").match(/^\/pcm-lang\/about\/#(.+)$/);
      assert.equal(textOf(about.getElementById(anchor)), label);
    }
  }
});

test("a claim that is not verified stays plain words", () => {
  const claims = [...readPage("reference/expressions/").querySelectorAll("p")].filter((p) => textOf(p).includes("(not verified on an installed 2021 build)"));
  assert.ok(claims.length > 0);
  for (const element of claims.flatMap((claim) => [...claim.querySelectorAll("strong, button, a")])) {
    assert.doesNotMatch(textOf(element), /not verified/i);
  }
});

test("About explains every label, and no other", () => {
  const labels = [...about.querySelectorAll("h3")].map(textOf);
  assert.deepEqual(labels.slice(0, 4), Object.keys(explanations));
});
