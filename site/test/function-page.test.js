// The page of one function, /reference/functions/<name>/. What a page shows is
// tested on made-up functions, because the text of a real one can change.
import * as assert from "node:assert/strict";
import { after, test } from "node:test";
import { readPage, textOf } from "./support/site.js";
import { buildVariant, madeUpFunctions } from "./support/variant.js";
import { hasOwnPage, plainText, vocabularyRows } from "./support/vocabulary.js";

const mainOf = (name) => readPage(`reference/functions/${name}/`).querySelector("main");

test("the tab and the only main heading name the function", () => {
  const page = readPage("reference/functions/instr/");
  assert.equal(page.title, "inStr - PCM Language Reference");
  assert.deepEqual([...page.querySelectorAll("h1")].map(textOf), ["inStr"]);
});

test("the description of the function's file opens its page", () => {
  const rows = vocabularyRows().filter((row) => hasOwnPage(row) && row.Description !== "—");
  assert.ok(rows.length >= 208);
  for (const row of rows) {
    const description = mainOf(row.Name.toLowerCase()).querySelector("h1").nextElementSibling;
    assert.equal(textOf(description), plainText(row.Description), row.Name);
  }
});

test("the call forms and the scripts of every page are coloured", () => {
  for (const { Name } of vocabularyRows().filter(hasOwnPage)) {
    for (const block of mainOf(Name.toLowerCase()).querySelectorAll("pre")) {
      assert.ok(block.matches(".shiki"), Name);
      assert.ok(block.querySelector("span[style*='--shiki-light']"), Name);
      assert.ok(block.querySelector("span[style*='--shiki-dark']"), Name);
    }
  }
  const [call, example] = mainOf("instr").querySelectorAll(".calls pre, #example ~ pre");
  assert.match(call.textContent, /^inStr\(/);
  assert.match(example.textContent, /\binStr\(/);
});

const readMore = (name) => {
  const heading = mainOf(name).querySelector("#read-more");
  return (
    heading &&
    [...heading.nextElementSibling.querySelectorAll("a")].map((link) => [textOf(link), link.getAttribute("href")])
  );
};

test("Read more comes last, and leads to the sections of the Reference that use the function", () => {
  assert.equal([...mainOf("val").querySelectorAll("h2")].map(textOf).at(-1), "Read more");
  assert.deepEqual(readMore("val"), [["Core syntax: Calculate", "/pcm-lang/reference/core-syntax/#calculate"]]);
  // The second one calls it inside another call: text(qm() == chr(34)).
  assert.deepEqual(readMore("qm").slice(1), [
    ["Core syntax: Calling functions", "/pcm-lang/reference/core-syntax/#calling-functions"],
    ["Attributes: Strings", "/pcm-lang/reference/attributes/#strings"],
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

const value = (type, text, name) => ({ name, type, text });
const madeUp = {
  abs: {
    description: "How far a *Number* is from `0`.",
    calls: ["abs(value)"],
    body: "\n## Example\n\n```pcm\nfoo = abs(-3)  // 3\n```\n",
    arguments: [value("Number", "The *Number*, see [`mod`](/docs/reference/functions/mod.md).", "value")],
    returns: value("Number", "The distance from `0`."),
    labels: ["Documented"],
    manual: "p. 1-63",
  },
  mid: {
    description: "Cuts a piece out of a String.",
    calls: ["mid(string, startIndex, [length])"],
    body: `
## Example

\`\`\`pcm
display(mid("abc", 2))
\`\`\`

## Common mistake

\`\`\`pcm
foo = mid("abc", 1, 3)
\`\`\`

The third value is a length.

## Notes

- **Observed in CALYPSO:** It ran.
- **Not verified:** Nobody knows.
`,
    arguments: [
      value("String", "The *String*.", "string"),
      value("Number", "Where to start.", "startIndex"),
      value("unknown", "How many.", "length"),
    ],
    returns: value("String or Number", "The piece."),
    labels: ["Documented", "Observed in CALYPSO"],
    manual: "pp. 1-65–1-66",
    evidence: "docs/evidence/functions/mid.md",
  },
  deleteFile: {
    description: "Deletes a file.",
    calls: ["deleteFile(path)"],
    body: "\n## Notes\n\n- A note.\n",
    arguments: [value("String", "The file.", "path")],
    returns: null,
    labels: ["Documented", "Known from use"],
    manual: "p. 1-71",
    warning: "This deletes a file for good. Read it with `getProbe` first.",
  },
  zipDir: {
    body: "",
    description: "Zips a folder.",
    calls: ["zipDir(folder, name, ...)"],
    arguments: [value("String", "The folder.", "folder"), value("Any", "A name.", "name")],
    repeats: 2,
    returns: null,
    labels: ["Known from use"],
  },
  max: { calls: ["max(value, ...)"] },
  baseSystem: { calls: ["baseSystem().attribute"] },
  getActual: { calls: ["getActual()", "getActual(name, [loopIndex]).attribute"] },

  // Pages that are not rewritten yet: such a file has no types or texts for the
  // arguments, and its labels cover the name alone.
  round: {
    body: "\n## Example\n\n```pcm\nfoo = round(2.5)\n```\n\n## Behavior\n\n**Documented:** It rounds.\n",
    description: "Number rounded.",
    calls: ["round(value, [places])"],
    arguments: [value("", "", "value"), value("", "", "places")],
    manual: "p. 1-64",
    citation: "“Other functions” (p. 1-64)",
    status: "Observed in CALYPSO",
  },
  setFilter: {
    description: "Sets the filter.",
    calls: ["setFilter(name)"],
    arguments: [value("", "", "name")],
    manual: "p. 1-101",
    citation: "“PCM functions” (p. 1-101)",
    status: "Documented",
    notes:
      "Returns `0`, see [Names](/docs/reference/core-syntax.md#names). **Documented:** the name comes first. " +
      "**Observed in CALYPSO:** it ran.",
  },
  arccos: {
    description: "Arc cosine.",
    calls: ["arccos(value)"],
    arguments: [value("", "", "value")],
    manual: "p. 1-62",
    citation: "“Functions” (p. 1-62)",
    status: "Documented",
  },
  unzipFile: {},
};
const { read } = buildVariant({ after }, madeUpFunctions(madeUp));
const madeUpMain = (name) => read(`reference/functions/${name.toLowerCase()}/`).querySelector("main");
const headingsOf = (main) => [...main.querySelectorAll("h2")].map(textOf);
const evidenceOf = (main) => [...main.querySelectorAll(".card > .evidence:last-child > *")].map((part) => textOf(part));

test("each call form stands in a block of its own", () => {
  const callsOf = (name) => [...madeUpMain(name).querySelectorAll(".calls pre")];
  assert.deepEqual(
    callsOf("mid").map((call) => call.textContent),
    ["mid(string, startIndex, [length])"],
  );
  assert.deepEqual(
    callsOf("getActual").map((call) => call.textContent),
    ["getActual()", "getActual(name, [loopIndex]).attribute"],
  );
});

test("a line below the call form explains the signs it uses, and only those", () => {
  const hint = (name) => madeUpMain(name).querySelector(".notation");
  assert.equal(textOf(hint("mid")), "[ ] marks an optional parameter. How to read a call");
  assert.equal(
    hint("mid").querySelector("a").getAttribute("href"),
    "/pcm-lang/reference/functions/#how-to-read-call-description-and-notes",
  );
  assert.equal(textOf(hint("max")), "... repeats the parameter before it. How to read a call");
  assert.equal(textOf(hint("baseSystem")), ".attribute stands for the attribute to read. How to read a call");
  assert.equal(
    textOf(hint("getActual")),
    "[ ] marks an optional parameter. .attribute stands for the attribute to read. How to read a call",
  );
  assert.equal(hint("abs"), null);
});

test("in the notes of an old page, each evidence label starts a paragraph", () => {
  assert.deepEqual([...madeUpMain("setFilter").querySelectorAll("#notes ~ p")].map(textOf), [
    "Returns 0, see Names.",
    "Documented the name comes first.",
    "Observed in CALYPSO it ran.",
  ]);
  assert.equal(
    madeUpMain("setFilter").querySelector("#notes ~ p a").getAttribute("href"),
    "/pcm-lang/reference/core-syntax/#names",
  );
});

test("an old page keeps its text and its notes, and shows no empty part", () => {
  assert.deepEqual(headingsOf(madeUpMain("round")), ["Example", "Behavior"]);
  assert.equal(textOf(madeUpMain("round").querySelector("#behavior ~ p .badge")), "Documented");
  assert.deepEqual(headingsOf(madeUpMain("setFilter")), ["Notes"]);
  assert.deepEqual(headingsOf(madeUpMain("arccos")), []);
  for (const name of ["round", "arccos"]) {
    assert.equal(madeUpMain(name).querySelector(".card table, .warning"), null, name);
  }
  assert.deepEqual(evidenceOf(madeUpMain("round")), [
    "Observed in CALYPSO",
    "2021 manual, p. 1-64",
    "Describes CALYPSO 2021",
  ]);
});

test("an undocumented function without a card shows that it is not tested, and nothing else", () => {
  const main = madeUpMain("unzipFile");
  assert.deepEqual(evidenceOf(main), ["Not tested", "Not in the manual", "Describes CALYPSO 2021"]);
  assert.equal(main.querySelector(".description, .calls, .card table, h2"), null);
});

/** Returns the rows of the card's table, each as the texts of its cells. */
const rowsOf = (main) => [...main.querySelectorAll(".card table tr")].map((row) => [...row.children].map(textOf));

test("the card gives each argument with its type and text, and what the function returns last", () => {
  const main = madeUpMain("mid");
  assert.deepEqual(rowsOf(main), [
    ["string", "String", "The String."],
    ["startIndex", "Number", "Where to start."],
    ["length", "Not known", "How many."],
    ["Returns", "String or Number", "The piece."],
  ]);
  const rows = [...main.querySelectorAll(".card tr")];
  assert.deepEqual(
    rows.map((row) => row.className),
    ["", "", "", "returns"],
  );
  assert.equal(rows[0].querySelector("td:last-child em").textContent, "String");
  assert.equal(
    madeUpMain("abs").querySelector(".card td a").getAttribute("href"),
    "/pcm-lang/reference/functions/mod/",
  );
  assert.deepEqual(
    rowsOf(madeUpMain("deleteFile")).map(([name]) => name),
    ["path"],
  );
});

test("the last row of the card has the labels, the manual page and the record of the runs", () => {
  const about = "Describes CALYPSO 2021";
  assert.deepEqual(evidenceOf(madeUpMain("mid")), [
    "Documented",
    "Observed in CALYPSO",
    "2021 manual, pp. 1-65–1-66",
    "How we checked this",
    about,
  ]);
  assert.deepEqual(evidenceOf(madeUpMain("abs")), ["Documented", "2021 manual, p. 1-63", about]);
  assert.deepEqual(evidenceOf(madeUpMain("zipDir")), ["Known from use", "Not in the manual", about]);
  assert.equal(
    madeUpMain("mid").querySelector(".evidence > a").getAttribute("href"),
    "https://github.com/youdoof/pcm-lang/blob/master/docs/evidence/functions/mid.md",
  );
});

test("the labels of a rewritten card have their full meaning", () => {
  const badge = madeUpMain("mid").querySelector(".evidence .badge-documented");
  assert.equal(badge.getAttribute("aria-description"), "The CALYPSO 2021 manual says this, on the page given.");
});

test("a warning stands in a box right below the card, which gets the class for the red border", () => {
  const card = madeUpMain("deleteFile").querySelector(".card");
  assert.ok(card.classList.contains("risky"));
  const box = card.nextElementSibling;
  assert.ok(box.classList.contains("warning"));
  assert.equal(textOf(box), "Warning: This deletes a file for good. Read it with getProbe first.");
  assert.equal(box.querySelector("strong").textContent, "Warning:");
  assert.equal(box.querySelector("code").textContent, "getProbe");
  assert.equal(madeUpMain("mid").querySelector(".risky, .warning"), null);
});

test("Example and Common mistake stand in a panel of their own, and Notes below", () => {
  const main = madeUpMain("mid");
  const [first, ...others] = [...main.querySelector(".with-example").children];
  assert.ok(first.querySelector(".card"));
  assert.deepEqual(
    others.map((part) => headingsOf(part)),
    [["Example", "Common mistake"], ["Notes"]],
  );
  assert.ok(others[0].classList.contains("examples"));
  const script = others[0].querySelector("#example").nextElementSibling;
  assert.match(script.textContent, /^display\(mid\("abc", 2\)\)\n?$/);
  assert.match(textOf(others[0]), /The third value is a length\.$/);
  assert.match(textOf(others[1]), /^Notes Observed in CALYPSO It ran\. Not verified: Nobody knows\.$/);
});

test("a rewritten page leaves out what it does not have", () => {
  assert.deepEqual(headingsOf(madeUpMain("abs")), ["Example"]);
  assert.deepEqual(headingsOf(madeUpMain("deleteFile")), ["Notes"]);
  assert.equal(madeUpMain("deleteFile").querySelector(".examples, .with-example"), null);
  assert.deepEqual(headingsOf(madeUpMain("zipDir")), []);
});

test("the line below the call form says when two arguments repeat together", () => {
  assert.match(
    textOf(madeUpMain("zipDir").querySelector(".notation")),
    /^\.\.\. repeats the two parameters before it together\. /,
  );
});
