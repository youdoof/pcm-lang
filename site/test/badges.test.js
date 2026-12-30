// The evidence badges, and their full explanation on /about/.
import * as assert from "node:assert/strict";
import { test } from "node:test";
import { pageAddresses, readPage, textOf } from "./support/site.js";
import { buildVariant } from "./support/variant.js";
import { hasOwnPage, isStatementWord, vocabularyRows } from "./support/vocabulary.js";

// The wording the badges show, next to the label.
const explanations = {
  Documented: "The CALYPSO 2021 manual says this, on the page given.",
  "Observed in CALYPSO": "Someone ran this in CALYPSO 2021 and saw this result.",
  "Known from use":
    "The maintainer has used this in CALYPSO 2021 and it worked as described. There is no record of a run.",
  "Not tested": "CALYPSO 2021 has a function with this name. We don't know how to call it or what it does.",
  "Linter-only": "This describes pcm-lint, not CALYPSO.",
};

// The status of a function describes its name, not the text beside it: "Evidence
// statuses" on the list of all functions.
const ranAndManual = "This function ran in CALYPSO 2021. The description comes from the manual.";
const ranAlone = "This function ran in CALYPSO 2021. The description comes from that run.";
const manualAlone = "The CALYPSO 2021 manual describes this function. We haven't run it.";
const ranElsewhere = "This ran in CALYPSO 2021. The linked page describes it.";
const usedAndManual = "The maintainer has used this function in CALYPSO 2021. The description comes from the manual.";
const usedAlone = "The maintainer has used this function in CALYPSO 2021. The description comes from that use.";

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
    const boxes = [...readPage(address).querySelectorAll(".badge-box")].filter((box) => !box.closest(".evidence"));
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

/** Checks the badge of a status: its explanation, and the link to the rules for a status. */
function checkStatus(box, means, name) {
  assert.equal(box.querySelector(".badge").getAttribute("aria-description"), means, name);
  assert.ok(textOf(box.querySelector(".badge-note")).startsWith(means), name);
  assert.equal(
    box.querySelector(".badge-note a").getAttribute("href"),
    "/pcm-lang/reference/functions/#evidence-statuses",
    name,
  );
}

test("the badge of a function says what its status covers, in the list and on a page that is not rewritten", () => {
  const list = readPage("reference/functions/");
  assert.ok(list.getElementById("evidence-statuses"));
  const listed = new Map(
    [...list.querySelectorAll("table.functions tbody tr")].map((row) => [textOf(row.querySelector("td")), row]),
  );
  const means = {
    Documented: manualAlone,
    "Observed in CALYPSO": ranAndManual,
    "Known from use": usedAndManual,
  };
  const status = (row) => means[row["Evidence status"]];
  const checkNotTested = (box, name) =>
    assert.equal(box.querySelector(".badge").getAttribute("aria-description"), explanations["Not tested"], name);
  for (const row of vocabularyRows()) {
    const inList = listed.get(row.Name).querySelector("td:last-child .badge-box");
    if (hasOwnPage(row)) {
      const onPage = [
        ...readPage(`reference/functions/${row.Name.toLowerCase()}/`).querySelectorAll(".evidence .badge-box"),
      ];
      if (row.coversCard) {
        assert.deepEqual(
          onPage.map((box) => box.querySelector(".badge").getAttribute("aria-description")),
          row.labels.map((label) => explanations[label]),
          row.Name,
        );
      } else {
        assert.equal(onPage.length, 1, row.Name);
      }
      for (const box of row.coversCard ? [inList] : [inList, ...onPage]) {
        if (status(row)) {
          checkStatus(box, status(row), row.Name);
        } else {
          assert.equal(row.group, "Undocumented functions", row.Name);
          checkNotTested(box, row.Name);
        }
      }
    } else if (isStatementWord(row)) {
      checkStatus(inList, ranElsewhere, row.Name);
    } else if (row.Name === "getActualCurvePoint") {
      checkStatus(inList, ranAlone, row.Name); // it has no page, but it ran
    } else {
      checkNotTested(inList, row.Name);
    }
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

// No page uses all of the new labels yet, so this builds pages that do.
test("the new labels are badges, on a claim and as a status", (t) => {
  const claims = [
    "**Known from use:** It worked.",
    "**Not tested:** Nobody ran it.",
    "**Not verified:** It may work.",
    "It may work (not verified on an installed 2021 build).",
  ];
  const { read } = buildVariant(t, {
    "docs/reference/core-syntax.md": (text) => `${text}\n## New labels\n\n${claims.join("\n\n")}\n`,
    "site/data/functions.json": (text) => {
      const data = JSON.parse(text);
      const set = (name, fields) =>
        Object.assign(
          data.functions.find((one) => one.name === name),
          fields,
        );
      set("abs", { status: "Known from use" });
      set("sin", { status: "Known from use", citation: "" });
      const names = data.groups.flatMap((group) => group.names);
      Object.assign(
        names.find((one) => one.name === "convert"),
        { status: "Not tested" },
      );
      Object.assign(
        names.find((one) => one.name === "getActualCurvePoint"),
        { status: "Known from use", description_from: "use" },
      );
      return JSON.stringify(data);
    },
  });

  const paragraphs = [...read("reference/core-syntax/").querySelectorAll("#new-labels ~ p")];
  assert.deepEqual(
    paragraphs.map((p) => [textOf(p), p.querySelector(".badge")?.textContent]),
    [
      ["Known from use It worked.", "Known from use"],
      ["Not tested Nobody ran it.", "Not tested"],
      ["Not verified: It may work.", undefined],
      ["It may work (not verified on an installed 2021 build).", undefined],
    ],
  );
  const used = (name) => read(`reference/functions/${name}/`).querySelector(".evidence .badge-box");
  checkStatus(used("abs"), usedAndManual, "abs");
  checkStatus(used("sin"), usedAlone, "sin");

  const rows = [...read("reference/functions/").querySelectorAll("table.functions tbody tr")];
  const inList = (name) =>
    rows.find((row) => textOf(row.querySelector("td")) === name).querySelector("td:last-child .badge-box");
  checkStatus(inList("getActualCurvePoint"), usedAlone, "getActualCurvePoint");
  // "Neither label" is the old form of "Not tested".
  for (const name of ["convert", "addToFileUtf8"]) {
    assert.equal(textOf(inList(name).querySelector(".badge")), "Not tested", name);
  }
});
