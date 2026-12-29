// The how-to guides and the full examples, below /guides/. "draft: true" in the
// front matter of one takes it off the site.
import * as assert from "node:assert/strict";
import { appendFileSync, cpSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import * as path from "node:path";
import { after, before, test } from "node:test";
import { runHugo } from "../hugo.js";
import { guideFiles, liveGuides } from "./support/guides.js";
import { readLinks } from "./support/links.js";
import { pageAddresses, readPage, repoDir, textOf } from "./support/site.js";

const linksIn = (page, part) => [...page.querySelectorAll(`${part} a`)].map((link) => link.getAttribute("href"));
const headings = (page) => [...page.querySelectorAll("main h2")].map(textOf);
const plan = {
  "pattern-order.md": "Change the order a pattern is measured in",
  "choose-what-to-run.md": "Let the operator choose what to run",
  "ask-for-a-value.md": "Ask for a value and check it",
  "results-to-a-file.md": "Add a row of results to a file",
  "script-did-nothing.md": "My script did nothing: what to check",
};

test("the site plan's five guides have their files, in its order", () => {
  const guides = guideFiles.filter((guide) => !guide.full);
  assert.deepEqual(
    guides.map(({ file, title }) => [file, title]),
    Object.entries(plan),
  );
});

test("the guides page opens with the line about CALYPSO's own settings, and lists each guide", () => {
  const page = readPage("guides/");
  assert.match(textOf(page.querySelector("main h1 + p")), /^Check first whether CALYPSO already has a setting/);
  assert.deepEqual(
    linksIn(page, "main"),
    liveGuides.map((guide) => guide.address),
  );
  const examples = liveGuides.some((guide) => guide.full);
  assert.deepEqual(headings(page), examples ? ["Guides", "Full examples"] : ["Guides"]);
  for (const line of page.querySelectorAll("main li")) {
    assert.match(textOf(line), /: .+\.$/, "each guide has a line that says what it is for");
  }
});

// Copies of the site whose files the tests change: one has no full example, the
// other has one, one guide taken off, and a link to that guide left on About.
const copies = mkdtempSync(path.join(tmpdir(), "guides-"));
after(() => rmSync(copies, { recursive: true, force: true }));

/** Builds a copy of the site without marks and full examples, after a change to its content, and returns the folder. */
function buildCopy(name, change) {
  const copy = path.join(copies, name);
  const left = ["node_modules", "public", "resources", ".hugo", ".hugo_build.lock"];
  const read = ["editors/notepadpp/INSTALL.txt", "editors/vscode/README.md", "lexers/pygments/README.md"];
  for (const part of ["site", "docs", ...read]) {
    cpSync(path.join(repoDir, part), path.join(copy, part), {
      recursive: true,
      filter: (file) => !left.includes(path.basename(file)),
    });
  }
  const content = path.join(copy, "site/content");
  for (const { file, full } of guideFiles) {
    const guide = path.join(content, "guides", file);
    if (full) {
      rmSync(guide);
    } else {
      writeFileSync(guide, readFileSync(guide, "utf8").replace(/^draft: true\r?\n/m, ""));
    }
  }
  change(content);
  const built = path.join(copy, "site/public");
  runHugo(path.join(copy, "site"), built);
  return built;
}

const all = Object.keys(plan).map((file) => `/pcm-lang/guides/${path.basename(file, ".md")}/`);
const example = "/pcm-lang/guides/try-out/";
let plain = "";
let changed = "";
before(() => {
  plain = buildCopy("plain", () => {});
  changed = buildCopy("changed", (content) => {
    const guide = path.join(content, "guides/pattern-order.md");
    writeFileSync(guide, readFileSync(guide, "utf8").replace(/^---\r?\n/, "---\ndraft: true\n"));
    appendFileSync(path.join(content, "about.md"), "\nSee [the guide](/site/content/guides/pattern-order.md).\n");
    writeFileSync(
      path.join(content, "guides/try-out.md"),
      "---\ndescription: Shows a whole script.\nweight: 60\nfull_example: true\n---\n\n# A whole script\n\nText.\n",
    );
  });
});

test("a guide with the mark has no page, and the menu, the guides page and Home leave it out", () => {
  const guidesIn = (folder, address, part) =>
    linksIn(readPage(address, folder), part).filter((link) => /\/guides\/./.test(link));
  for (const [folder, guides, examples] of /** @type {[string, string[], string[]][]} */ ([
    [plain, all, []],
    [changed, all.slice(1), [example]],
  ])) {
    assert.equal(pageAddresses(folder).includes("guides/pattern-order/"), guides.includes(all[0]));
    assert.deepEqual(guidesIn(folder, "guides/", "main"), [...guides, ...examples]);
    assert.deepEqual(guidesIn(folder, "", "main"), guides);
    assert.deepEqual(guidesIn(folder, "why/", "nav.menu"), [...guides, ...examples]);
  }
});

test("the link check names every link that still points to a guide with the mark", () => {
  const named = (folder) => readLinks(folder).broken.filter((line) => line.includes("pattern-order"));
  const file = "https://github.com/youdoof/pcm-lang/blob/master/site/content/guides/pattern-order.md";
  assert.deepEqual(named(plain), []);
  assert.deepEqual(named(changed), [`/about/ links to ${file}: that page is taken off the site`]);
});

test("the section Full examples stands on the guides page only when there is one without the mark", () => {
  assert.deepEqual(headings(readPage("guides/", plain)), ["Guides"]);
  const page = readPage("guides/", changed);
  assert.deepEqual(headings(page), ["Guides", "Full examples"]);
  assert.deepEqual([...page.querySelectorAll("#full-examples + ul li")].map(textOf), [
    "A whole script: Shows a whole script.",
  ]);
});
