// What the scripts add to a page: the light/dark switch, the copy buttons, and
// closing what is open. Each script runs on a built page, with stand-ins for
// what only a browser has.
import * as assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import * as path from "node:path";
import { test } from "node:test";
import { publicDir, readPage, textOf } from "./support/site.js";

/**
 * Opens a page, or a "document" made from it, and runs its scripts. "stored" outlives the page, as localStorage does.
 * @param {string} address
 * @param {{ dark?: boolean, stored?: Map<string, string>, clipboard?: { writeText(text: string): Promise<void> }, document?: Document }} options
 */
function open(address, { dark = false, stored = new Map(), clipboard, document = readPage(address) } = {}) {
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

/**
 * Gives the side list of a page a place on a screen: it shows 600 pixels, from 100
 * down, and the link of the page stands at "at" as long as nothing is scrolled.
 */
function layOut(document, at) {
  const list = document.querySelector("nav.menu .menu-list");
  const link = list.querySelector('[aria-current="page"]');
  const size = { shown: true };
  list.scrollTop = 0;
  list.getBoundingClientRect = () => ({ top: 100, height: size.shown ? 600 : 0 });
  if (link) {
    link.getBoundingClientRect = () => ({ top: size.shown ? at - list.scrollTop : 0, height: size.shown ? 20 : 0 });
  }
  return { list, size };
}

test("the side list scrolls until the page's own entry is in the middle", () => {
  const document = readPage(address);
  const { list } = layOut(document, 2000);
  open(address, { document });
  assert.equal(list.scrollTop, 1610); // 2000 - 1610 = 390, and 100 + 600 / 2 - 20 / 2 = 390
});

test("on a narrow window the list scrolls when it opens, because a hidden one cannot", () => {
  const document = readPage(address);
  const { list, size } = layOut(document, 2000);
  size.shown = false;
  open(address, { document });
  assert.equal(list.scrollTop, 0);
  size.shown = true;
  const toggle = (newState) =>
    document
      .querySelector("nav.menu")
      .dispatchEvent(Object.assign(new document.defaultView.Event("toggle"), { newState }));
  toggle("open");
  assert.equal(list.scrollTop, 1610);
});

test("the list of a page that stands in no list stays at its top", () => {
  const document = readPage("why/");
  const { list } = layOut(document, 2000);
  open("why/", { document });
  assert.equal(list.scrollTop, 0);
});

/** Opens a page and returns what the side list shows of itself. "type" puts a text in the box above it. */
function openList(address, document = readPage(address)) {
  open(address, { document });
  const list = document.querySelector("nav.menu .menu-list");
  const input = /** @type {HTMLInputElement} */ (document.querySelector("nav.menu input"));
  const seen = (element) => !element.closest("[hidden]");
  const inClosed = (element) => {
    const box = element.closest("details:not([open])");
    return box && (element.localName !== "summary" || element.parentElement !== box);
  };
  return {
    document,
    list,
    type(text) {
      input.value = text;
      input.dispatchEvent(new document.defaultView.Event("input", { bubbles: true }));
    },
    /** The names a reader sees, without the mark of a warning: links, and what opens and closes. */
    names: () =>
      [...list.querySelectorAll("a, summary")]
        .filter((element) => seen(element) && !inClosed(element))
        .map((element) => textOf(element.querySelector("code") ?? element)),
    tasks: () => [...list.querySelectorAll(".task > span")].filter((e) => seen(e) && !inClosed(e)).map(textOf),
    message: () => [...list.querySelectorAll("p")].filter(seen).map(textOf).join(),
  };
}

test("typing narrows the side list to the names that hold the text, and opens what they stand in", () => {
  const side = openList("about/");
  const all = side.names();
  side.type(" INSTR ");
  assert.deepEqual(side.names(), ["Functions", "String Handling", "inStr"]);
  assert.equal(side.tasks().length, 1);
  side.type("inStr("); // as in a script
  assert.deepEqual(side.names(), ["Functions", "String Handling", "inStr"]);
  side.type("control");
  assert.deepEqual(side.names(), ["PCM language", "Control flow"]);
  side.type("flow control"); // the words of a name in any order
  assert.deepEqual(side.names(), ["PCM language", "Control flow"]);
  side.type("");
  assert.deepEqual(side.names(), all);
});

test("a group or a task whose own name holds the text keeps all its functions", () => {
  const side = openList("about/");
  side.type("rotary table");
  assert.deepEqual([...new Set(side.tasks())], ["Rotary table"]); // two groups have it
  assert.ok(side.names().includes("rotateAbsolute"), side.names().join());
  side.type("string handling"); // closed: no single function matches
  assert.deepEqual(side.names(), ["Functions", "String Handling"]);
  side.document.querySelectorAll("nav.menu details").forEach((box) => box.setAttribute("open", ""));
  assert.ok(side.names().includes("inStr"), side.names().join());
});

test("an emptied box brings back the list as the reader left it", () => {
  const document = readPage(address);
  const { list } = layOut(document, 2000);
  const side = openList(address, document);
  const [, other] = document.querySelectorAll("nav.menu details");
  other.setAttribute("open", "");
  const before = side.names();
  side.type("del");
  assert.notDeepEqual(side.names(), before);
  assert.equal(list.scrollTop, 0);
  side.type("delete");
  side.type("");
  assert.deepEqual(side.names(), before);
  assert.equal(list.scrollTop, 1610);
});

test("a text that no name holds says so, and words that only a screen reader hears do not count", () => {
  const side = openList("about/");
  assert.equal(side.message(), "");
  for (const text of ["§§§", "overview", "warning"]) {
    side.type(text);
    assert.deepEqual(side.names(), [], text);
    assert.equal(side.message(), "No name in this list matches.");
  }
  side.type("");
  assert.equal(side.message(), "");
});

test("/ puts the cursor in the search box, and opens the list where it is hidden", () => {
  for (const wide of [true, false]) {
    const { document } = openList(address);
    const { Event, HTMLElement } = document.defaultView;
    const done = [];
    const input = document.querySelector("nav.menu input");
    HTMLElement.prototype.focus = function () {
      done.push(this === input ? "focus" : "focus elsewhere");
    };
    Object.assign(input, { select: () => done.push("select") });
    Object.assign(document.querySelector("nav.menu"), {
      checkVisibility: () => wide,
      showPopover: () => done.push("open"),
    });
    const press = (target, more = {}) => {
      const event = Object.assign(new Event("keydown", { bubbles: true, cancelable: true }), { key: "/", ...more });
      target.dispatchEvent(event);
      return event.defaultPrevented;
    };
    for (const modifier of ["ctrlKey", "altKey", "metaKey"]) {
      assert.ok(!press(document.body, { [modifier]: true }), modifier);
    }
    assert.ok(!press(input), "the box itself takes a /");
    assert.ok(!press(document.body, { key: "a" }));
    assert.deepEqual(done, []);
    assert.ok(press(document.querySelector("main a")), "the / must not land in the box");
    assert.deepEqual(done, wide ? ["focus", "select"] : ["open", "focus", "select"]);
  }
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
