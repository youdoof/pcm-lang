// The evidence badges, and their full explanation on /about/.
import * as assert from "node:assert/strict";
import { test } from "node:test";
import { pageAddresses, readPage, textOf } from "./support/site.js";
import { buildVariant } from "./support/variant.js";
import { hasOwnPage, vocabularyRows } from "./support/vocabulary.js";

// The wording the badges show, next to the label.
const explanations = {
  Documented: "The CALYPSO 2021 manual says this, on the page given.",
  "Observed in CALYPSO": "Someone ran this in CALYPSO 2021 and saw this result.",
  "Known from use":
    "The maintainer has used this in CALYPSO 2021 and it worked as described. There is no record of a run.",
  "Not tested": "CALYPSO 2021 has a function with this name. We don't know how to call it or what it does.",
  "Linter-only": "This describes pcm-lint, not CALYPSO.",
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
  const paragraph = [...readPage("reference/core-syntax/").querySelectorAll("p")].find((p) =>
    textOf(p).includes("Everything from // to the end"),
  );
  assert.equal(textOf(paragraph.querySelector(".badge")), "Documented");
  assert.match(textOf(paragraph), /^Documented \(2021 manual, p\. 1-60\) Everything from \/\/ /);
});

test("each badge can take the focus, and holds its explanation and a link to About", () => {
  for (const address of ["reference/core-syntax/", "reference/functions/instr/"]) {
    const boxes = [...readPage(address).querySelectorAll(".badge-box")];
    assert.ok(boxes.length > 0);
    for (const box of boxes) {
      const badge = box.querySelector("button.badge");
      const label = textOf(badge);
      const note = box.querySelector(".badge-note");
      assert.equal(badge.nextElementSibling, note);
      assert.ok(textOf(note).startsWith(explanations[label]), label);
      assert.equal(badge.getAttribute("aria-description"), explanations[label]);
      const [, anchor] = note
        .querySelector("a")
        .getAttribute("href")
        .match(/^\/pcm-lang\/about\/#(.+)$/);
      assert.equal(textOf(about.getElementById(anchor)), label);
    }
  }
});

test("Not tested says something else of an attribute than of a function", () => {
  const page = readPage("reference/attributes/");
  const badges = [...page.querySelectorAll(".badge-box")].filter((box) => textOf(box) === "Not tested");
  assert.ok(badges.length > 5);
  const known = "Only the name of this attribute is known, not what it gives.";
  for (const box of badges) {
    assert.equal(box.querySelector(".badge").getAttribute("aria-description"), known);
    assert.ok(textOf(box.querySelector(".badge-note")).startsWith(known));
  }
});

test("the card of every function has the badges of its labels, which cover all of the card", () => {
  for (const row of vocabularyRows().filter(hasOwnPage)) {
    const boxes = [...readPage(`reference/functions/${row.Name.toLowerCase()}/`).querySelectorAll(".card .badge-box")];
    assert.ok(boxes.length > 0, row.Name);
    assert.deepEqual(
      boxes.map((box) => [
        textOf(box.querySelector(".badge")),
        box.querySelector(".badge").getAttribute("aria-description"),
      ]),
      row.labels.map((label) => [label, explanations[label]]),
      row.Name,
    );
  }
});

test("a claim that is not verified stays plain words", () => {
  const claims = [...readPage("reference/core-syntax/").querySelectorAll("p, li")].filter((claim) =>
    textOf(claim).startsWith("Not verified: "),
  );
  assert.ok(claims.length > 0);
  for (const element of claims.flatMap((claim) => [...claim.querySelectorAll("button, a")])) {
    assert.doesNotMatch(textOf(element), /not verified/i);
  }
});

test("About explains every label, and no other", () => {
  const headings = [...about.querySelectorAll("h3")].map(textOf);
  // "Not verified" marks a statement that has no label, so it has no badge.
  assert.deepEqual(
    headings.filter((heading) => heading !== "Not verified"),
    Object.keys(explanations),
  );
  assert.ok(headings.includes("Not verified"));
});

// No page has a claim with each of these.
test("every label is a badge on a claim, and Not verified is none", (t) => {
  const claims = [
    "**Known from use:** It worked.",
    "**Not tested:** Nobody ran it.",
    "**Linter-only:** It warns.",
    "**Not verified:** It may work.",
  ];
  const { read } = buildVariant(t, {
    "docs/reference/core-syntax.md": (text) => `${text}\n## More labels\n\n${claims.join("\n\n")}\n`,
  });
  const paragraphs = [...read("reference/core-syntax/").querySelectorAll("#more-labels ~ p")];
  assert.deepEqual(
    paragraphs.map((p) => [textOf(p), p.querySelector(".badge")?.textContent]),
    [
      ["Known from use It worked.", "Known from use"],
      ["Not tested Nobody ran it.", "Not tested"],
      ["Linter-only It warns.", "Linter-only"],
      ["Not verified: It may work.", undefined],
    ],
  );
});
