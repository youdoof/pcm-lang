// What every page has around its text: header, footer, and the data for search
// engines and link previews.
import * as assert from "node:assert/strict";
import { readdirSync, readFileSync } from "node:fs";
import * as path from "node:path";
import { test } from "node:test";
import { pageAddresses, publicDir, readPage, repoDir, textOf } from "./support/site.js";
import { buildVariant } from "./support/variant.js";
import { groupAddress, plainText, vocabularyRows } from "./support/vocabulary.js";

const pages = pageAddresses().map((address) => [address, readPage(address)]);
const linkNamed = (page, name) =>
  [...page.querySelectorAll("a")].find((link) => textOf(link) === name)?.getAttribute("href");

test("every page names the site and says what it is for", () => {
  for (const [address, page] of pages) {
    const header = page.querySelector(".site-header");
    assert.equal(linkNamed(header, "PCM Language Reference"), "/pcm-lang/", address);
    assert.equal(textOf(header.querySelector(".site-name")), "PCM Language Reference for ZEISS CALYPSO", address);
  }
});

test("the footer of every page carries the disclaimer", () => {
  for (const [address, page] of pages) {
    assert.match(
      textOf(page.querySelector(".site-footer")),
      /This is an independent project\. It is not made, endorsed or supported by ZEISS\. ZEISS and CALYPSO are trademarks of their respective owners\./,
      address,
    );
  }
});

test("a mistake is reported in the form for the Reference or site, with the page filled in", () => {
  const form = readFileSync(path.join(repoDir, ".github/ISSUE_TEMPLATE/mistake.yml"), "utf8");
  assert.match(form, /^ +id: page\r?$/m);
  for (const [address, page] of pages) {
    const link = new URL(linkNamed(page.querySelector(".site-footer"), "Report a mistake"));
    assert.equal(link.origin + link.pathname, "https://github.com/youdoof/pcm-lang/issues/new", address);
    assert.deepEqual(Object.fromEntries(link.searchParams), {
      template: "mistake.yml",
      page: `https://youdoof.github.io/pcm-lang/${address}`,
    });
  }
});

test("a page's source on GitHub is the file to change", () => {
  const source = (address) => linkNamed(readPage(address).querySelector(".site-footer"), "View on GitHub");
  const repo = "https://github.com/youdoof/pcm-lang";
  const files = `${repo}/blob/master/`;
  assert.equal(source("reference/where-code-goes/"), `${files}docs/reference/where-code-goes.md`);
  assert.equal(source("reference/"), `${files}site/content/reference/_index.md`);
  assert.equal(source("reference/functions/"), `${repo}/tree/master/docs/reference/functions/`);
  assert.equal(source("reference/functions/instr/"), `${files}docs/reference/functions/inStr.md`);
  assert.equal(source("reference/functions/abs/"), `${files}docs/reference/functions/abs.md`);
  assert.equal(source("about/"), `${files}site/content/about.md`);
  for (const [address, page] of pages) {
    assert.ok(linkNamed(page.querySelector(".site-footer"), "View on GitHub"), address);
  }
});

test("a link preview shows the page's own title and description, and the one image", () => {
  for (const [address, page] of pages) {
    const meta = (name) =>
      page.querySelector(`meta[property="${name}"], meta[name="${name}"]`)?.getAttribute("content");
    assert.equal(
      meta("og:title"),
      textOf(page.querySelector("title")).replace(/ - PCM Language Reference$/, ""),
      address,
    );
    assert.equal(meta("og:url"), `https://youdoof.github.io/pcm-lang/${address}`);
    assert.equal(meta("og:site_name"), "PCM Language Reference");
    assert.equal(meta("twitter:card"), "summary_large_image");
    assert.equal(meta("og:description"), meta("description"), address);
    assert.ok(meta("description") && meta("description").length <= 200, `${address}: ${meta("description")}`);
    assert.doesNotMatch(meta("description"), /<[a-z/]|\n|&\w+;|^Documented/, address);
    assert.match(meta("og:image"), /^https:\/\/youdoof\.github\.io\/pcm-lang\/.+\.png$/, address);
    const image = readFileSync(path.join(publicDir, new URL(meta("og:image")).pathname.slice("/pcm-lang/".length)));
    assert.deepEqual([image.readUInt32BE(16), image.readUInt32BE(20)], [1280, 640]);
    assert.deepEqual([meta("og:image:width"), meta("og:image:height")], ["1280", "640"]);
  }
  const description = (address) => readPage(address).querySelector('meta[name="description"]').getAttribute("content");
  const inStr = vocabularyRows().find((row) => row.Name === "inStr");
  assert.equal(description("reference/functions/instr/"), plainText(inStr.Description));
  assert.match(description("about/"), /^The PCM Language Reference describes Parameter Coded Measurement \(PCM\), /);
});

test("the tab has the site's icon", () => {
  for (const [address, page] of pages) {
    const icon = page.querySelector('link[rel="icon"][type="image/svg+xml"]')?.getAttribute("href") ?? "none";
    assert.match(readFileSync(path.join(publicDir, icon.slice("/pcm-lang/".length)), "utf8"), /^<svg /, address);
  }
});

test("a reader without a mouse can skip the menu", () => {
  for (const [address, page] of pages) {
    const first = page.querySelector("body a, body button");
    assert.equal(textOf(first), "Skip to the text", address);
    assert.equal(page.getElementById(first.getAttribute("href").slice(1)), page.querySelector("main"));
  }
});

test("above the title stand the section and a link to the group", () => {
  const place = (address) => {
    const line = readPage(address).querySelector(".place");
    return [line && textOf(line), line?.querySelector("a")?.getAttribute("href")];
  };
  assert.deepEqual(place("reference/functions/deletefile/"), [
    "Functions › File Handling",
    groupAddress("File Handling"),
  ]);
  assert.deepEqual(place("reference/control-flow/"), ["PCM language", undefined]);
  assert.deepEqual(place("reference/functions/"), ["Functions", undefined]);
  assert.deepEqual(place("tools/pcm-lint/"), ["Tools", undefined]);
  assert.deepEqual(place(""), [null, undefined]);
  assert.deepEqual(place("why/"), [null, undefined]); // it stands in no section
  for (const [address, page] of pages) {
    const line = page.querySelector(".place");
    assert.ok(!line || line.compareDocumentPosition(page.querySelector("h1")) & 4, `${address}: 4 is "follows"`);
  }
});

test("the overview of a group stands in its group, and everything that leads to the group leads there", (t) => {
  const { read } = buildVariant(t, {
    "site/content/reference/functions/file-handling.md": () => "# File Handling\n\nText.\n",
  });
  const address = "/pcm-lang/reference/functions/file-handling/";
  const overview = read("reference/functions/file-handling/");
  assert.equal(textOf(overview.querySelector(".place")), "Functions");
  assert.equal(overview.querySelector("nav.menu [aria-current=page]").getAttribute("href"), address);
  assert.equal(textOf(overview.querySelector("nav.menu details[open] > summary")), "File Handling");
  const page = read("reference/functions/deletefile/");
  assert.equal(page.querySelector(".place a").getAttribute("href"), address);
  assert.equal(page.querySelectorAll(`nav.menu a[href="${address}"]`).length, 1);
});

test("a button opens the list on a narrow window, and another closes it, without JavaScript", () => {
  for (const [address, page] of pages) {
    const button = (name, part) =>
      [...page.querySelectorAll(`${part} button[popovertarget]`)].find((candidate) => textOf(candidate) === name);
    const open = button("Search and menu", ".site-header");
    const list = page.getElementById(open.getAttribute("popovertarget"));
    assert.ok(list.matches("nav.menu[popover]"), address);
    const close = button("Close", "nav.menu");
    assert.equal(close.getAttribute("popovertarget"), list.id, address);
    assert.equal(close.getAttribute("popovertargetaction"), "hide", address);
  }
});

test("the search stands on top of the list, above what scrolls", () => {
  for (const [address, page] of pages) {
    const [top, list, ...more] = page.querySelector("nav.menu").children;
    assert.ok(top.querySelector("form.site-search"), address);
    assert.ok(list.matches(".menu-list"), address);
    assert.equal(more.length, 0, address);
  }
});

test("a page loads nothing from another site and sets no cookie", () => {
  const loaded = "script[src], img, iframe, video, audio, source, embed, object, link:not([rel=canonical])";
  for (const [address, page] of pages) {
    for (const element of page.querySelectorAll(loaded)) {
      const link = element.getAttribute("src") ?? element.getAttribute("href") ?? element.getAttribute("data") ?? "";
      assert.match(link, /^\/pcm-lang\//, `${address}: ${element.outerHTML}`);
      assert.ok(!element.hasAttribute("srcset"), address);
    }
  }
  const files = readdirSync(publicDir, { recursive: true, encoding: "utf8" }).filter((file) =>
    /\.(css|js)$/.test(file),
  );
  assert.ok(files.some((file) => file.endsWith(".css")));
  for (const file of files) {
    const code = readFileSync(path.join(publicDir, file), "utf8");
    assert.doesNotMatch(code, /document\.cookie|sendBeacon|@import|url\(\s*["']?(https?:)?\/\//, file);
  }
});
