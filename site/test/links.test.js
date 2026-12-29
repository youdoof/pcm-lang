// Every link of every page: to the site, and to this repository on GitHub.
import * as assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { existsSync, readFileSync } from "node:fs";
import * as path from "node:path";
import { test } from "node:test";
import GitHubSlugger from "github-slugger";
import { pageAddresses, publicDir, readPage, repoDir } from "./support/site.js";

const site = "https://youdoof.github.io/pcm-lang/";
const pages = new Map(pageAddresses().map((address) => [address, readPage(address)]));

// The files Git tracks or would track: an ignored folder is not on GitHub.
const repoFiles = new Set(
  execFileSync("git", ["ls-files", "--cached", "--others", "--exclude-standard"], { cwd: repoDir, encoding: "utf8" })
    .split("\n")
    .filter((file) => file && existsSync(path.join(repoDir, file))),
);
const repoFolders = new Set(
  [...repoFiles].flatMap((file) =>
    file
      .split("/")
      .slice(0, -1)
      .map((_, i, parts) => parts.slice(0, i + 1).join("/")),
  ),
);

/** Returns the anchors GitHub gives the headings of a Markdown file. */
function anchorsOnGitHub(file) {
  const slugger = new GitHubSlugger();
  const text = readFileSync(path.join(repoDir, file), "utf8").replace(/^( *)(```|~~~)[\s\S]*?^\1\2/gm, "");
  return [...text.matchAll(/^#{1,6} +(.*?)\r?$/gm)].map(([, heading]) =>
    slugger.slug(heading.replace(/\[([^\]]*)\]\([^)]*\)/g, "$1")),
  );
}

/** Returns what is wrong with an address on a page, or nothing. */
function problem(address, link) {
  const url = new URL(link, new URL(address, site));
  const anchor = decodeURIComponent(url.hash.slice(1));
  if (url.href.startsWith(site)) {
    const target = decodeURIComponent(url.pathname.slice(new URL(site).pathname.length));
    if (pages.has(target)) {
      return anchor && !pages.get(target).getElementById(anchor) ? "the page has no such anchor" : undefined;
    }
    return target !== "" && !target.endsWith("/") && existsSync(path.join(publicDir, target))
      ? undefined
      : "the site has no such page";
  }
  if (url.origin === new URL(site).origin) {
    return "it leaves /pcm-lang/";
  }
  const [, view, target] =
    url.href.match(/^https:\/\/github\.com\/youdoof\/pcm-lang\/(blob|tree)\/master\/([^#?]*)/) ?? [];
  if (view === "tree") {
    return repoFolders.has(target.replace(/\/$/, "")) ? undefined : "the repository has no such folder";
  }
  if (view === "blob") {
    if (!repoFiles.has(target)) {
      return "the repository has no such file";
    }
    return anchor && target.endsWith(".md") && !anchorsOnGitHub(target).includes(anchor)
      ? "the file has no such heading"
      : undefined;
  }
  return undefined;
}

test("every link leads to a page, file or heading that exists", () => {
  const broken = [];
  let checked = 0;
  for (const [address, page] of pages) {
    for (const element of page.querySelectorAll("[href], [src]")) {
      const link = element.getAttribute("href") ?? element.getAttribute("src");
      const wrong = problem(address, link);
      checked++;
      if (wrong) {
        broken.push(`/${address} links to ${link}: ${wrong}`);
      }
    }
  }
  assert.ok(checked > 100);
  assert.deepEqual(broken, []);
});

test("the check finds each kind of broken link", () => {
  const github = "https://github.com/youdoof/pcm-lang";
  const cases = [
    ["../expressions/", undefined],
    ["../expressions/#operator-precedence-and-parentheses", undefined],
    ["../none/", "the site has no such page"],
    ["../expressions.md", "the site has no such page"],
    ["#none", "the page has no such anchor"],
    ["/reference/", "it leaves /pcm-lang/"],
    [`${github}/blob/master/GLOSSARY.md`, undefined],
    [`${github}/blob/master/NONE.md`, "the repository has no such file"],
    [`${github}/blob/master/docs/lint.md#none`, "the file has no such heading"],
    [`${github}/tree/master/docs/adr`, undefined],
    [`${github}/tree/master/docs/none`, "the repository has no such folder"],
    [`${github}/blob/master/docs/adr`, "the repository has no such file"],
  ];
  for (const [link, wrong] of cases) {
    assert.equal(problem("reference/control-flow/", link), wrong, link);
  }
});

test("a link to a page of the site stays on it, and any other goes to GitHub", () => {
  const linksOf = (address) =>
    [...pages.get(address).querySelectorAll("main a")].map((link) => link.getAttribute("href"));
  assert.ok(linksOf("reference/control-flow/").includes("#branch-with-if"));
  assert.ok(
    linksOf("reference/keywords/").includes("/pcm-lang/reference/expressions/#operator-precedence-and-parentheses"),
  );
  assert.ok(linksOf("reference/keywords/").includes("/pcm-lang/reference/#evidence-labels"));
  assert.ok(linksOf("reference/functions/").includes("https://github.com/youdoof/pcm-lang/blob/master/GLOSSARY.md"));
});

test("the anchor of each heading is the one GitHub makes", () => {
  let checked = 0;
  for (const [address, page] of pages) {
    const slugger = new GitHubSlugger();
    for (const heading of page.querySelectorAll("main :is(h1, h2, h3, h4, h5, h6)[id]")) {
      assert.equal(heading.id, slugger.slug(heading.textContent), address);
      checked++;
    }
  }
  assert.ok(checked > 60);
});
