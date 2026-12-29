// The links of a built site: to its pages, and to this repository on GitHub.
import { execFileSync } from "node:child_process";
import { existsSync, readFileSync } from "node:fs";
import * as path from "node:path";
import GitHubSlugger from "github-slugger";
import { pageAddresses, publicDir, readPage, repoDir } from "./site.js";

const site = "https://youdoof.github.io/pcm-lang/";
const blob = "https://github.com/youdoof/pcm-lang/blob/master/";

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

/**
 * Reads the links of the site built in a folder. "problem" returns what is wrong
 * with a link on the page at an address, or nothing. "broken" returns a line for
 * each link of the site with a problem, and "checked" counts the links.
 */
export function readLinks(folder = publicDir) {
  const pages = new Map(pageAddresses(folder).map((address) => [address, readPage(address, folder)]));
  // The files the pages are made from, as "View on GitHub" gives them.
  const sources = new Set(
    [...pages.values()].flatMap((page) =>
      [...page.querySelectorAll(".site-footer a")].map((link) => link.getAttribute("href")),
    ),
  );

  function problem(address, link) {
    const url = new URL(link, new URL(address, site));
    const anchor = decodeURIComponent(url.hash.slice(1));
    if (url.href.startsWith(site)) {
      const target = decodeURIComponent(url.pathname.slice(new URL(site).pathname.length));
      if (pages.has(target)) {
        return anchor && !pages.get(target).getElementById(anchor) ? "the page has no such anchor" : undefined;
      }
      return target !== "" && !target.endsWith("/") && existsSync(path.join(folder, target))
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
      if (target.startsWith("site/content/") && !sources.has(blob + target)) {
        return "that page is taken off the site";
      }
      return anchor && target.endsWith(".md") && !anchorsOnGitHub(target).includes(anchor)
        ? "the file has no such heading"
        : undefined;
    }
    return undefined;
  }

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
  return { problem, broken, checked };
}
