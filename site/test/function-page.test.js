// The page of one function, /reference/functions/<name>/.
import * as assert from "node:assert/strict";
import { after, test } from "node:test";
import { readPage, textOf } from "./support/site.js";
import { buildVariant } from "./support/variant.js";

const page = readPage("reference/functions/instr/");
const article = page.querySelector("main");

test("the tab and the only main heading name the function", () => {
  assert.equal(page.title, "inStr - PCM Language Reference");
  assert.deepEqual([...page.querySelectorAll("h1")].map(textOf), ["inStr"]);
});

test("the description opens the page", () => {
  const description = article.querySelector("h1").nextElementSibling;
  assert.equal(textOf(description), "Position of the first match of one text in another.");
});

test("the call form is the function file's, coloured", () => {
  const call = article.querySelector(".calls pre.shiki");
  assert.equal(call.textContent, "inStr([startIndex], text, search)");
  assert.ok(call.querySelector("span[style*='--shiki-light']"));
});

test("the example comes from the function's own file, coloured", () => {
  const heading = [...article.querySelectorAll("h2")].find((h2) => textOf(h2) === "Example");
  const script = heading.nextElementSibling;
  assert.ok(script.matches("pre.shiki"));
  assert.match(script.textContent, /inStr\(4, "abcabc", "bc"\)/);
  assert.ok(script.querySelector("span[style*='--shiki-dark']"));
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

test("in long notes, each evidence label starts a paragraph", () => {
  const notes = [...mainOf("setfilter").querySelectorAll("#notes ~ p")].map(textOf);
  assert.equal(notes.length, 3);
  assert.match(notes[0], /^Exercised by coupon bundle 1 /);
  assert.match(notes[1], /^Documented without subelement, /);
  assert.match(notes[2], /^Observed in CALYPSO the run’s call /);
});

test("a link inside the notes leads to the page of the site", () => {
  const links = [...mainOf("angle").querySelectorAll("#notes ~ p a")].map((link) => link.getAttribute("href"));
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
  assert.deepEqual([...mainOf("val").querySelectorAll("h2")].map(textOf), ["Behavior", "Read more"]);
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

// A page that is not rewritten yet: its file has no types or texts for the
// arguments, and its labels cover the name alone.
const headingsOf = (main) => [...main.querySelectorAll("h2")].map(textOf);
const evidenceOf = (main) => [...main.querySelectorAll(".card > .evidence:last-child > *")].map((part) => textOf(part));

test("an old page keeps its text and its notes, and shows no empty part", () => {
  assert.deepEqual(headingsOf(mainOf("instr")), ["Example", "Behavior"]);
  assert.deepEqual(headingsOf(mainOf("setfilter")), ["Notes"]);
  assert.deepEqual(headingsOf(mainOf("arccos")), []);
  for (const name of ["instr", "arccos"]) {
    const main = mainOf(name);
    assert.equal(main.querySelector(".card table, .warning"), null, name);
  }
  assert.deepEqual(evidenceOf(mainOf("instr")), [
    "Observed in CALYPSO",
    "2021 manual, p. 1-65",
    "Describes CALYPSO 2021",
  ]);
});

test("an undocumented function without a card shows that it is not tested, and nothing else", () => {
  const main = mainOf("zipdir");
  assert.deepEqual(evidenceOf(main), ["Not tested", "Not in the manual", "Describes CALYPSO 2021"]);
  assert.equal(main.querySelector(".description, .calls, .card table, h2"), null);
});

// No page is rewritten yet, so this builds some: a plain function, one with a
// trap, one with a warning, and one that the manual lacks.
const value = (type, text, name) => ({ name, type, text });
const rewritten = {
  abs: {
    body: "\n## Example\n\n```pcm\nfoo = abs(-3)  // 3\n```\n",
    arguments: [value("Number", "The *Number*, see [`mod`](/docs/reference/functions/mod.md).", "value")],
    returns: value("Number", "The distance from `0`."),
    labels: ["Documented"],
    manual: "p. 1-63",
  },
  mid: {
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
};
const { read } = buildVariant(
  { after },
  {
    "site/data/functions.json": (text) => {
      const data = JSON.parse(text);
      for (const [name, { body, ...facts }] of Object.entries(rewritten)) {
        const one = data.functions.find((other) => other.name === name);
        Object.assign(one, { notes: "", read_more: [] }, facts);
      }
      return JSON.stringify(data);
    },
    ...Object.fromEntries(
      Object.entries(rewritten).map(([name, { body }]) => [
        `docs/reference/functions/${name}.md`,
        () => `---\nname: ${name}\n---\n${body}`,
      ]),
    ),
  },
);
const rewrittenMain = (name) => read(`reference/functions/${name.toLowerCase()}/`).querySelector("main");

/** Returns the rows of the card's table, each as the texts of its cells. */
const rowsOf = (main) => [...main.querySelectorAll(".card table tr")].map((row) => [...row.children].map(textOf));

test("the card gives each argument with its type and text, and what the function returns last", () => {
  const main = rewrittenMain("mid");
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
    rewrittenMain("abs").querySelector(".card td a").getAttribute("href"),
    "/pcm-lang/reference/functions/mod/",
  );
  assert.deepEqual(
    rowsOf(rewrittenMain("deleteFile")).map(([name]) => name),
    ["path"],
  );
});

test("the last row of the card has the labels, the manual page and the record of the runs", () => {
  const about = "Describes CALYPSO 2021";
  assert.deepEqual(evidenceOf(rewrittenMain("mid")), [
    "Documented",
    "Observed in CALYPSO",
    "2021 manual, pp. 1-65–1-66",
    "How we checked this",
    about,
  ]);
  assert.deepEqual(evidenceOf(rewrittenMain("abs")), ["Documented", "2021 manual, p. 1-63", about]);
  assert.deepEqual(evidenceOf(rewrittenMain("zipDir")), ["Known from use", "Not in the manual", about]);
  assert.equal(
    rewrittenMain("mid").querySelector(".evidence > a").getAttribute("href"),
    "https://github.com/youdoof/pcm-lang/blob/master/docs/evidence/functions/mid.md",
  );
});

test("the labels of a rewritten card have their full meaning", () => {
  const badge = rewrittenMain("mid").querySelector(".evidence .badge-documented");
  assert.equal(badge.getAttribute("aria-description"), "The CALYPSO 2021 manual says this, on the page given.");
});

test("a warning stands in a box right below the card, which gets the class for the red border", () => {
  const card = rewrittenMain("deleteFile").querySelector(".card");
  assert.ok(card.classList.contains("risky"));
  const box = card.nextElementSibling;
  assert.ok(box.classList.contains("warning"));
  assert.equal(textOf(box), "Warning: This deletes a file for good. Read it with getProbe first.");
  assert.equal(box.querySelector("strong").textContent, "Warning:");
  assert.equal(box.querySelector("code").textContent, "getProbe");
  assert.equal(rewrittenMain("mid").querySelector(".risky, .warning"), null);
});

test("Example and Common mistake stand in a panel of their own, and Notes below", () => {
  const main = rewrittenMain("mid");
  const [first, ...others] = [...main.querySelector(".with-example").children];
  assert.ok(first.querySelector(".card"));
  assert.deepEqual(
    others.map((part) => headingsOf(part)),
    [["Example", "Common mistake"], ["Notes"]],
  );
  assert.ok(others[0].classList.contains("examples"));
  assert.match(textOf(others[0]), /The third value is a length\.$/);
  assert.match(textOf(others[1]), /^Notes Observed in CALYPSO It ran\. Not verified: Nobody knows\.$/);
});

test("a rewritten page leaves out what it does not have", () => {
  assert.deepEqual(headingsOf(rewrittenMain("abs")), ["Example"]);
  assert.deepEqual(headingsOf(rewrittenMain("deleteFile")), ["Notes"]);
  assert.equal(rewrittenMain("deleteFile").querySelector(".examples, .with-example"), null);
  assert.deepEqual(headingsOf(rewrittenMain("zipDir")), []);
});

test("the line below the call form says when two arguments repeat together", () => {
  assert.match(
    textOf(rewrittenMain("zipDir").querySelector(".notation")),
    /^\.\.\. repeats the two parameters before it together\. /,
  );
});
