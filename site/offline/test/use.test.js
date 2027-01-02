// What a reader does in the offline copy, in a real browser over file://.
import * as assert from "node:assert/strict";
import { test } from "node:test";
import { narrow, openBrowser, openCopy } from "./support/browser.js";

const browser = await openBrowser();

test("the light/dark switch works, and the next page keeps the choice", async (t) => {
  const tab = await openCopy(t, browser);
  const ground = () => tab.page.evaluate(() => getComputedStyle(document.body).backgroundColor);
  await tab.visit("index.html");
  const before = await ground();
  await tab.page.click("button.light-dark");
  const chosen = await ground();
  assert.notEqual(chosen, before);
  await tab.visit("reference/functions/abs/index.html");
  assert.equal(await ground(), chosen);
  await tab.page.click("button.light-dark");
  assert.equal(await ground(), before);
});

test("the side list marks the page, leads to another, and narrows to what is typed", async (t) => {
  const tab = await openCopy(t, browser);
  const own = () => tab.page.$eval('nav.menu [aria-current="page"]', (link) => link.textContent.trim());
  await tab.visit("about/index.html");
  await tab.follow('nav.menu a[href$="getting-started/index.html"]');
  assert.equal(tab.where(), "getting-started/index.html");
  assert.equal(await own(), "Getting started");
  await tab.search("getActual");
  const names = await tab.page.$$eval("nav.menu .menu-list a", (links) =>
    links.filter((link) => link.checkVisibility()).map((link) => link.textContent.trim()),
  );
  assert.ok(names.includes("getActual") && !names.includes("abs"), names.join());
});

test("on a wide window the side list stays below the banner and the header when the page scrolls", async (t) => {
  const tab = await openCopy(t, browser);
  await tab.visit("tools/pcm-lint/index.html");
  const [scrolled, gap] = await tab.page.evaluate(() => {
    scrollTo(0, 2000);
    const edge = (selector, side) => document.querySelector(selector).getBoundingClientRect()[side];
    return [scrollY, edge("nav.menu", "top") - edge(".site-header", "bottom")];
  });
  assert.equal(scrolled, 2000);
  assert.ok(Math.abs(gap) <= 1, `${gap}`);
});

test("on a narrow window the side list opens below the banner and the header, and its search works", async (t) => {
  const tab = await openCopy(t, browser, narrow);
  await tab.visit("reference/functions/abs/index.html");
  await tab.page.click("button.open-menu");
  const gap = await tab.page.evaluate(
    () =>
      document.querySelector("nav.menu").getBoundingClientRect().top -
      document.querySelector(".site-header").getBoundingClientRect().bottom,
  );
  assert.ok(Math.abs(gap) <= 1, `${gap}`);
  await tab.search("sqrt");
  await tab.follow("nav.menu .search-panel a");
  assert.equal(tab.where(), "reference/functions/sqrt/index.html");
});

test("a copy button puts the script on the clipboard", async (t) => {
  const tab = await openCopy(t, browser);
  await tab.visit("reference/control-flow/index.html");
  const script = await tab.page.$eval("main pre", (block) => block.textContent);
  await tab.page.click("main button.copy");
  await tab.page.waitForFunction(() => document.querySelector("main button.copy").textContent === "Copied");
  await tab.page.evaluate(() => {
    const paper = document.createElement("textarea");
    document.querySelector("main").prepend(paper);
    paper.focus();
  });
  await tab.page.keyboard.press("KeyV", { commands: ["Paste"] });
  assert.equal(await tab.page.$eval("textarea", (paper) => paper.value), script);
});

test("typing in either box finds a page, and Enter or a click opens it", async (t) => {
  const tab = await openCopy(t, browser);
  await tab.visit("about/index.html");
  await tab.page.keyboard.press("/");
  await tab.page.keyboard.type("inStr");
  await tab.page.waitForSelector("nav.menu .search-panel:not([hidden])");
  await Promise.all([tab.page.waitForNavigation(), tab.page.keyboard.press("Enter")]);
  assert.equal(tab.where(), "reference/functions/instr/index.html");

  await tab.search("for loop");
  const section = "nav.menu .search-panel ul a";
  const target = await tab.page.$eval(section, (link) => link.href);
  await tab.follow(section);
  assert.equal(tab.page.url(), target);
  assert.match(tab.where(), /^reference\/control-flow\/index\.html#./);

  await tab.page.setViewport(narrow);
  await tab.visit("index.html");
  await tab.search("abs", "main form.site-search");
  await tab.follow("main .search-panel a");
  assert.equal(tab.where(), "reference/functions/abs/index.html");
});
