// The guides of the released tools, below /tools/.
import * as assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import * as path from "node:path";
import { test } from "node:test";
import { pageAddresses, readPage, repoDir, textOf } from "./support/site.js";

// The addresses are fixed: people keep links to them.
const guides = {
  "tools/pcm-lint/": ["PCM linter guide", "docs/lint.md"],
  "tools/install/": ["Install pcm-lint and pcm-fmt", "docs/install.md"],
  "tools/pcm-fmt/": ["PCM formatter guide", "docs/fmt.md"],
  "tools/vscode/": ["PCM for CALYPSO (unofficial)", "editors/vscode/README.md"],
  "tools/notepadpp/": ["PCM for CALYPSO in Notepad++ (unofficial)", "editors/notepadpp/INSTALL.txt"],
  "tools/pygments/": ["PCM for Pygments (unofficial)", "lexers/pygments/README.md"],
};
const readSource = (file) => readFileSync(path.join(repoDir, file), "utf8");

test("each released tool has its guide, titled by its first heading", () => {
  assert.deepEqual(
    pageAddresses().filter((address) => /^tools\/./.test(address)),
    Object.keys(guides).sort(),
  );
  for (const [address, [title, file]] of Object.entries(guides)) {
    const page = readPage(address);
    assert.deepEqual([...page.querySelectorAll("h1")].map(textOf), [title], address);
    assert.equal(page.title, `${title} - PCM Language Reference`, address);
    assert.match(
      readSource(file),
      file.endsWith(".md") ? /^# / : /^PCM /,
      `${file} starts with its title, not with front matter`,
    );
  }
});

test("the start page of the tools leads to each guide", () => {
  const links = [...readPage("tools/").querySelectorAll("main a")].map((link) => link.getAttribute("href"));
  assert.deepEqual(
    links.sort(),
    Object.keys(guides)
      .map((address) => `/pcm-lang/${address}`)
      .sort(),
  );
});

test("the Notepad++ guide holds the install notes of the zip, word for word but for the version", () => {
  const words = (text) => text.replace(/\s+/g, " ").trim();
  const notes = readSource(guides["tools/notepadpp/"][1])
    .replace(/^Version 0\.0\.0$/m, "")
    .replace(/^[=-]{3,}$/gm, "") // the lines under the titles
    .replace(/^(\d+\.|-) /gm, "") // the browser numbers the steps
    .replace(/^(\S+) {2,}/gm, "$1: "); // the list of files
  const text = [...readPage("tools/notepadpp/").querySelectorAll("main > :not(.development-version)")]
    .map(textOf)
    .join(" ");
  assert.equal(words(text), words(notes));
});

test("no guide shows a placeholder version", () => {
  for (const address of Object.keys(guides)) {
    assert.doesNotMatch(textOf(readPage(address).querySelector("main")), /0\.0\.0/, address);
  }
});

test("the steps and lists of the install notes are lists on the page", () => {
  const items = (heading) => {
    const list = readPage("tools/notepadpp/").getElementById(heading).nextElementSibling;
    return [...(list.matches("ul, ol") ? list : list.nextElementSibling).querySelectorAll("li")].map(textOf);
  };
  assert.equal(items("install").length, 6);
  assert.equal(items("update").length, 3);
  assert.ok(
    items("what-is-in-the-zip").includes("autoCompletion\\: two optional completion files, with the same names"),
  );
  assert.ok(items("what-to-expect").includes("Only the documented spelling gets its color: for, not FOR."));
});

test("every guide, and no other page, says that it follows the development version", () => {
  const line =
    "This page follows the latest development version. For the guide that matches your download, open it at your release's tag on GitHub.";
  for (const address of pageAddresses()) {
    const lines = [...readPage(address).querySelectorAll(".development-version")];
    assert.deepEqual(lines.map(textOf), address in guides ? [line] : [], address);
    if (address in guides) {
      assert.equal(lines[0].previousElementSibling.localName, "h1", address);
    }
  }
});

// Which section explains each check, as the VS Code extension links to it.
const guideAnchors = new Map(
  [...readSource("editors/vscode/src/guide-anchors.ts").matchAll(/^ {2}"(.+)": "(.+)",$/gm)].map(
    ([, check, anchor]) => [check, anchor],
  ),
);

test("the linter guide has each check at the anchor that the VS Code extension uses", () => {
  assert.ok(guideAnchors.size > 60);
  const guide = readPage("tools/pcm-lint/");
  for (const [check, anchor] of guideAnchors) {
    const heading = guide.getElementById(anchor);
    assert.ok(heading, `the guide has no anchor ${anchor}`);
    assert.equal(textOf(heading.nextElementSibling), `Check name: ${check}`, anchor);
  }
});

test("the linter guide starts with an index of every check name", () => {
  const index = readPage("tools/pcm-lint/").querySelector("main .check-index");
  const links = [...index.querySelectorAll("a")].map((link) => [textOf(link), link.getAttribute("href")]);
  assert.deepEqual(
    links,
    [...guideAnchors].map(([check, anchor]) => [check, `#${anchor}`]),
  );
  const named = [...readSource("docs/lint.md").matchAll(/^Check name: `(.+)`\r?$/gm)].map(([, check]) => check);
  assert.deepEqual(
    links.map(([check]) => check),
    named,
  );
  assert.equal(index.nextElementSibling.id, "how-to-read-a-finding");
  assert.equal(readPage("tools/pcm-fmt/").querySelector(".check-index"), null);
});

test("a guide's links to the Reference and to other guides stay on the site", () => {
  const linksOf = (address) =>
    [...readPage(address).querySelectorAll("main a")].map((link) => link.getAttribute("href"));
  assert.ok(linksOf("tools/vscode/").includes("/pcm-lang/tools/pcm-lint/#bare-line-feed-error"));
  assert.ok(linksOf("tools/install/").includes("/pcm-lang/tools/notepadpp/"));
  assert.ok(linksOf("tools/pcm-lint/").includes("/pcm-lang/reference/core-syntax/#mistakes-in-a-call"));
  const blob = "https://github.com/youdoof/pcm-lang/blob/master/";
  const published = [...Object.values(guides).map(([, file]) => file), "docs/reference/"];
  // The rules in the README, the keywords and the other names are on GitHub alone.
  const notPages = ["README.md#", "keywords.md", "other-names.md"].map((file) => `docs/reference/${file}`);
  const startsWithOne = (link, files) => files.some((file) => link.startsWith(blob + file));
  for (const address of pageAddresses()) {
    const away = linksOf(address).filter((link) => startsWithOne(link, published) && !startsWithOne(link, notPages));
    assert.deepEqual(away, [], address);
  }
});
