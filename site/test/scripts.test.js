// What the scripts add to a page: the light/dark switch, the copy buttons, and
// closing what is open. Each script runs on a built page, with stand-ins for
// what only a browser has.
import * as assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import * as path from "node:path";
import { test } from "node:test";
import { publicDir, readPage, textOf } from "./support/site.js";

/**
 * Opens a page and runs its scripts. "stored" outlives the page, as localStorage does.
 * @param {string} address
 * @param {{ dark?: boolean, stored?: Map<string, string>, clipboard?: { writeText(text: string): Promise<void> } }} options
 */
function open(address, { dark = false, stored = new Map(), clipboard } = {}) {
  const document = readPage(address);
  let selected;
  const listeners = [];
  const system = { matches: dark, addEventListener: (_, listener) => listeners.push(listener) };
  const windowListeners = {};
  const globals = {
    document,
    localStorage: {
      getItem: (key) => stored.get(key) ?? null,
      setItem: (key, value) => stored.set(key, String(value)),
    },
    matchMedia: () => system,
    navigator: { clipboard },
    addEventListener: (name, listener) => (windowListeners[name] = listener),
    getSelection: () => ({ selectAllChildren: (element) => (selected = element) }),
    setTimeout: () => 0,
    clearTimeout: () => {},
  };
  for (const script of document.querySelectorAll("script[src]")) {
    const code = readFileSync(path.join(publicDir, script.getAttribute("src").slice("/pcm-lang/".length)), "utf8");
    new Function(...Object.keys(globals), code)(...Object.values(globals));
  }
  document.dispatchEvent(new document.defaultView.Event("DOMContentLoaded"));
  return {
    document,
    selected: () => selected,
    mode: () => document.documentElement.style.colorScheme || "system",
    toggle: /** @type {HTMLButtonElement} */ (document.querySelector("button.light-dark")),
    setSystem(value) {
      system.matches = value;
      listeners.forEach((listener) => listener());
    },
    comeBack: () => windowListeners.pageshow(),
  };
}

const address = "reference/functions/instr/";

test("the switch follows the system until the reader chooses", () => {
  const page = open(address, { dark: true });
  assert.equal(page.mode(), "system");
  assert.equal(textOf(page.toggle), "Light mode");
  assert.ok(!page.toggle.hidden);
  page.setSystem(false);
  assert.equal(textOf(page.toggle), "Dark mode");
});

test("the reader's choice holds on the next page, whatever the system says", () => {
  const stored = new Map();
  const page = open(address, { stored });
  page.toggle.click();
  assert.equal(page.mode(), "dark");
  assert.equal(textOf(page.toggle), "Light mode");
  const next = open("about/", { stored });
  assert.equal(next.mode(), "dark");
  next.toggle.click();
  assert.equal(next.mode(), "light");
  next.setSystem(true);
  assert.equal(next.mode(), "light");
  assert.equal(textOf(next.toggle), "Dark mode");
  page.comeBack(); // with the browser's Back button
  assert.equal(page.mode(), "light");
});

test("without JavaScript there is no dead switch", () => {
  assert.ok(readPage(address).querySelector("button.light-dark").hasAttribute("hidden"));
});

test("each code block has a button that copies the script exactly", async () => {
  const copied = [];
  const { document } = open("reference/control-flow/", {
    clipboard: { writeText: async (text) => void copied.push(text) },
  });
  const blocks = [...document.querySelectorAll("main pre")];
  const buttons = /** @type {HTMLButtonElement[]} */ ([...document.querySelectorAll("main button.copy")]);
  assert.ok(blocks.length > 3);
  assert.equal(buttons.length, blocks.length);
  for (const button of buttons) {
    assert.equal(textOf(button), "Copy");
    button.click();
    await Promise.resolve();
  }
  assert.deepEqual(
    copied,
    blocks.map((block) => block.textContent),
  );
  const source = readFileSync(path.join(publicDir, "../../docs/reference/control-flow.md"), "utf8").replace(
    /\r\n/g,
    "\n",
  );
  const scripts = [...source.matchAll(/^```pcm\n([\s\S]*?)\n```$/gm)].map(([, script]) => script);
  assert.deepEqual(
    copied.filter((text) => scripts.includes(text)),
    scripts,
  );
});

test("a copy that worked says so, and one that failed selects the script", async () => {
  const page = open(address, { clipboard: { writeText: async () => {} } });
  /** @type {HTMLButtonElement} */
  const button = page.document.querySelector("button.copy");
  button.click();
  await new Promise(setImmediate);
  assert.equal(textOf(button), "Copied");
  assert.equal(textOf(page.document.querySelector("body > [role=status]")), "Copied");

  const refused = open(address, { clipboard: { writeText: () => Promise.reject(new Error("no")) } });
  /** @type {HTMLButtonElement} */
  const other = refused.document.querySelector("button.copy");
  other.click();
  await new Promise(setImmediate);
  assert.equal(textOf(other), "Selected");
  assert.equal(refused.selected(), refused.document.querySelector("main pre code"));
});

test("following the contents list closes it", () => {
  const { document } = open("reference/control-flow/");
  /** @type {HTMLElement} */
  const list = document.querySelector("nav.contents");
  let closed = 0;
  list.hidePopover = () => void closed++;
  list.querySelector("a").click();
  assert.equal(closed, 1);
});

test("Esc closes the note of a badge until the reader comes back to it", () => {
  const { document } = open(address);
  const { Event } = document.defaultView;
  const box = document.querySelector(".badge-box");
  document.dispatchEvent(Object.assign(new Event("keydown"), { key: "Escape" }));
  assert.ok(box.classList.contains("closed"));
  box.dispatchEvent(new Event("mouseleave"));
  assert.ok(!box.classList.contains("closed"));
});
