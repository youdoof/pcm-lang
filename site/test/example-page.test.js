// The pages of examples/, read in place: the list, and one page for each example.
import * as assert from "node:assert/strict";
import { existsSync, readdirSync, readFileSync } from "node:fs";
import * as path from "node:path";
import { test } from "node:test";
import { pageAddresses, publicDir, readPage, repoDir, textOf } from "./support/site.js";

const folder = path.join(repoDir, "examples");
const examples = readdirSync(folder)
  .filter((file) => file.endsWith(".para"))
  .map((file) => path.basename(file, ".para"));

test("every example has a page, and the list leads to it", () => {
  assert.ok(examples.includes("core-syntax") && examples.includes("if-missing-endif"));
  const pages = pageAddresses().filter((address) => address.startsWith("examples/"));
  assert.deepEqual(pages, ["examples/", ...examples.map((name) => `examples/${name}/`)].sort());
  const list = readPage("examples/");
  assert.equal(list.title, "PCM examples - PCM Language Reference");
  const links = [...list.querySelectorAll("main a")].map((link) => link.getAttribute("href"));
  for (const name of examples) {
    assert.ok(links.includes(`/pcm-lang/examples/${name}/`), `examples/README.md does not list ${name}`);
  }
});

test("the page shows the script of the .para file, coloured, below the title", () => {
  for (const name of examples) {
    const script = readPage(`examples/${name}/`).querySelector("h1").nextElementSibling;
    assert.ok(script.matches("pre.shiki"), name);
    const file = readFileSync(path.join(folder, `${name}.para`), "utf8");
    assert.equal(script.textContent, file.replace(/\r\n/g, "\n").replace(/\n$/, ""), name);
  }
  assert.match(
    readPage("examples/if-missing-endif/").querySelector("pre.shiki").textContent,
    /^slotsPacked = 5\nif slotsPacked >= 4 then\n/,
  );
});

test("the download is the file of the repository, byte for byte, with CR LF line ends", () => {
  for (const name of examples) {
    const link = readPage(`examples/${name}/`).querySelector("main a[download]");
    assert.equal(link?.getAttribute("href"), `/pcm-lang/examples/${name}.para`);
    const built = path.join(publicDir, "examples", `${name}.para`);
    assert.ok(existsSync(built), `${name}.para is not on the site`);
    const bytes = readFileSync(built);
    assert.ok(bytes.equals(readFileSync(path.join(folder, `${name}.para`))), name);
    // .gitattributes gives every checkout CR LF, whatever Git stores.
    assert.doesNotMatch(bytes.toString("latin1"), /(^|[^\r])\n/, `${name}.para has a line that does not end in CR LF`);
  }
});

test("the page says that the line ends of the file matter", () => {
  for (const name of examples) {
    const note = readPage(`examples/${name}/`).querySelector("main .download");
    assert.match(textOf(note), /CR LF/, name);
    assert.ok(
      [...note.querySelectorAll("a")].some((link) => link.getAttribute("href").endsWith("#line-ends")),
      name,
    );
  }
});

test("entry point, setup and expected outcome come from the companion page", () => {
  const text = textOf(readPage("examples/core-syntax/").querySelector("main"));
  assert.match(text, /Entry point: In the PCM editor, paste the snippet, select the whole snippet, and choose Compute/);
  assert.match(text, /Setup: Open a scratch measurement plan with PCM available\./);
  assert.match(text, /Expected outcome Behavior: CALYPSO ignores the comments and blank line/);
});
