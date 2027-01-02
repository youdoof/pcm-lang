// The files of the offline copy, read without a browser.
import * as assert from "node:assert/strict";
import { existsSync, readdirSync, readFileSync } from "node:fs";
import * as path from "node:path";
import { test } from "node:test";
import { pageAddresses, readPage, textOf } from "../../test/support/site.js";
import { copyDir, version } from "./support/copy.js";

const addresses = pageAddresses(copyDir);
const pages = new Map(addresses.map((address) => [address, readPage(address, copyDir)]));
const hrefs = (page) => [...page.querySelectorAll("a[href]")].map((link) => link.getAttribute("href"));

test("the copy has every page of the live site, with the same text but for the line about the development version", () => {
  assert.deepEqual(addresses, pageAddresses());
  for (const [address, page] of pages) {
    const live = readPage(address);
    live.querySelector(".development-version")?.remove();
    assert.equal(textOf(page.querySelector("main")), textOf(live.querySelector("main")), address);
    assert.equal(textOf(page.querySelector("nav.menu")), textOf(live.querySelector("nav.menu")), address);
    assert.doesNotMatch(page.body.textContent, /latest development version/, address);
  }
});

test("every page starts with one line that names the version and leads to the live site", () => {
  for (const [address, page] of pages) {
    const banners = page.querySelectorAll(".offline-banner");
    assert.equal(banners.length, 1, address);
    assert.equal(
      textOf(banners[0]),
      `Offline copy of version ${version}. Links to GitHub and the live site need an internet connection.`,
    );
    assert.deepEqual(hrefs(banners[0]), ["https://youdoof.github.io/pcm-lang/"]);
    assert.equal(banners[0].querySelector("button"), null);
  }
});

test("no page needs a server: no module, and no address from the root", () => {
  for (const address of addresses) {
    const text = readFileSync(path.join(copyDir, address, "index.html"), "utf8");
    assert.doesNotMatch(text, /<script[^>]*\stype=["']?module/, address);
    assert.doesNotMatch(text, /\s(?:href|src|data-site)=["']?\//, address);
  }
});

test("each internal link names a file of the copy, and each section an id on that page", () => {
  const ids = new Map(
    [...pages].map(([address, page]) => [
      `${address}index.html`,
      new Set([...page.querySelectorAll("[id]")].map(({ id }) => id)),
    ]),
  );
  const files = new Set(
    readdirSync(copyDir, { recursive: true, withFileTypes: true })
      .filter((entry) => entry.isFile())
      .map((entry) => path.relative(copyDir, path.join(entry.parentPath, entry.name))),
  );
  const broken = new Set();
  let sections = 0;
  for (const [address, page] of pages) {
    for (const element of page.querySelectorAll("[href], [src]")) {
      const link = element.getAttribute("href") ?? element.getAttribute("src");
      if (/^https?:/.test(link)) {
        continue;
      }
      const [where, section] = link.split("#");
      const target = where ? path.posix.join(address, where) : `${address}index.html`;
      if (!files.has(target)) {
        broken.add(`/${address}: ${link} leads to no file`);
      } else if (section !== undefined) {
        sections++;
        if (!ids.get(target)?.has(decodeURIComponent(section))) {
          broken.add(`/${address}: ${link} leads to no section`);
        }
      }
    }
  }
  assert.deepEqual([...broken].slice(0, 20), []); // a diff of them all takes too long
  assert.ok(sections > 1000, `${sections} links to a section`);
});

test("each link to a file of the repository leads to the release's tag, and no other link to another site changes", () => {
  const github = "https://github.com/youdoof/pcm-lang";
  const outside = (page) => {
    // A test of its own reads the banner, and another "Report a mistake".
    page.querySelectorAll(".development-version, .offline-banner").forEach((line) => line.remove());
    const [report] = hrefs(page.querySelector(".site-footer"));
    return hrefs(page).filter((link) => /^https?:/.test(link) && link !== report);
  };
  for (const address of addresses) {
    const expected = outside(readPage(address)).map((link) =>
      link
        .replace(`${github}/blob/master/`, `${github}/blob/v${version}/`)
        .replace(`${github}/tree/master/`, `${github}/tree/v${version}/`),
    );
    assert.deepEqual(outside(readPage(address, copyDir)), expected, address);
  }
  const source = (address) => hrefs(pages.get(address).querySelector(".site-footer"))[1];
  assert.equal(source("reference/parameters/"), `${github}/blob/v${version}/docs/reference/parameters.md`);
  assert.equal(source("reference/functions/"), `${github}/tree/v${version}/docs/reference/functions/`);
  for (const address of addresses) {
    const text = readFileSync(path.join(copyDir, address, "index.html"), "utf8");
    assert.doesNotMatch(text, /github\.com\/youdoof\/pcm-lang\/\w+\/master\b/, address);
  }
});

test('"Report a mistake" sends the live address of the page and the version', () => {
  for (const [address, page] of pages) {
    const [report] = hrefs(page.querySelector(".site-footer"));
    const url = new URL(report);
    assert.equal(url.origin + url.pathname, "https://github.com/youdoof/pcm-lang/issues/new");
    assert.deepEqual(Object.fromEntries(url.searchParams), {
      template: "mistake.yml",
      page: `https://youdoof.github.io/pcm-lang/${address} (offline copy ${version})`,
    });
  }
});

test("the index of the search is one script, and the copy opens at index.html", () => {
  assert.deepEqual(readdirSync(path.join(copyDir, "pagefind")), ["data.js"]);
  assert.ok(existsSync(path.join(copyDir, "index.html")));
});
