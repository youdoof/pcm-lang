// A real Chrome or Chromium, with no way to the network. Its tabs note every
// fault of a page that a reader's browser would hide.
import * as assert from "node:assert/strict";
import * as path from "node:path";
import { after } from "node:test";
import { pathToFileURL } from "node:url";
import puppeteer from "puppeteer-core";
import { copyDir } from "./copy.js";

export const wide = { width: 1400, height: 900 };
export const narrow = { width: 340, height: 700 };

/**
 * Starts the browser that CHROME names, which tools/release/offline-copy.sh finds.
 * It ends after the tests of the file.
 */
export async function openBrowser() {
  const executablePath = process.env.CHROME;
  if (!executablePath) {
    throw new Error("CHROME is not set: run `make offline-copy`");
  }
  const browser = await puppeteer.launch({
    executablePath,
    headless: true,
    // No name has an address, and the proxy for anything else does not exist.
    args: ["--host-resolver-rules=MAP * ~NOTFOUND", "--proxy-server=http://127.0.0.1:9"],
  });
  after(() => browser.close());
  return browser;
}

/**
 * Opens a tab on the copy in a folder. "faults" fills with the errors of the
 * pages it visits, the requests that fail and the requests that leave the folder.
 * @param {import("puppeteer-core").Browser} browser
 * @param {string} folder
 */
export async function openTab(browser, folder, size = wide) {
  const page = await browser.newPage();
  await page.setViewport(size);
  const root = `${pathToFileURL(folder).href}/`;
  const faults = [];
  const fault = (text) => faults.push(`${page.url().replace(root, "")}: ${text}`);
  page.on("pageerror", (error) => fault(error instanceof Error ? error.message : String(error)));
  page.on("console", (message) => {
    if (["error", "warn"].includes(message.type())) {
      fault(`console: ${message.text()}`);
    }
  });
  page.on("request", (request) => {
    if (!request.url().startsWith(root) && !request.url().startsWith("data:")) {
      fault(`asks for ${request.url()}`);
    }
  });
  page.on("requestfailed", (request) => fault(`did not get ${request.url()}`));
  return {
    page,
    faults,
    /** The address of a file of the copy, as the browser shows it. */
    url: (file) => root + file,
    /** Where the browser is, from the folder of the copy. */
    where: () => decodeURIComponent(page.url().replace(root, "")),
    /** Loads a file of the copy, from a fresh start also when only the #section differs. */
    async visit(file) {
      await page.goto("about:blank");
      await page.goto(root + file, { waitUntil: "load" });
    },
    /** Clicks a link and waits for the page it leads to. */
    async follow(selector) {
      await Promise.all([page.waitForNavigation({ waitUntil: "load" }), page.click(selector)]);
    },
    /** Types a text in a search box and waits for its results. */
    async search(text, form = "nav.menu form.site-search") {
      await page.type(`${form} input`, text);
      await page.waitForSelector(`${form} .search-panel:not([hidden])`, { timeout: 10_000 });
    },
  };
}

/** Joins a path of the copy with the slashes of an address. @param {string} address */
export const fileAt = (address) => path.posix.join(address, "index.html");

/** Opens a tab on the copy under test, and fails the test at its end when a page had a fault. */
export async function openCopy(t, browser, size = wide) {
  const tab = await openTab(browser, copyDir, size);
  t.after(async () => {
    await tab.page.close();
    assert.deepEqual(tab.faults, []);
  });
  return tab;
}

/** Cuts a list into parts of about the same size, one for each of the tabs that work side by side. */
export function inParts(list, count) {
  const size = Math.ceil(list.length / count);
  return Array.from({ length: count }, (_, i) => list.slice(i * size, (i + 1) * size));
}
