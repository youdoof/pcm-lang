// The colours of PCM code, in both modes, against the shared samples and
// palette. tools/highlight/README.md describes the .tokens files.
import * as assert from "node:assert/strict";
import { mkdtempSync, readdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import * as path from "node:path";
import { test } from "node:test";
import { parseHTML } from "linkedom";
import { colourPCM } from "../pcm-colours.js";
import colourPages from "../steps/10-pcm-colours.js";
import { repoDir } from "./support/site.js";

const highlightDir = path.join(repoDir, "tools/highlight");
const palette = JSON.parse(readFileSync(path.join(highlightDir, "palette.json"), "utf8"));

const samples = readdirSync(path.join(highlightDir, "samples"))
  .filter((file) => file.endsWith(".pcm"))
  .map((file) => {
    const read = (name) => readFileSync(path.join(highlightDir, "samples", name), "utf8");
    const name = path.basename(file, ".pcm");
    return { name, lines: read(file).split("\r\n").slice(0, -1), tokens: read(`${name}.tokens`).split(/\r?\n/) };
  });

/** Returns the class of each character of each line of a sample; no token names white space or plain text. */
function expectedClasses({ lines, tokens }) {
  const classes = lines.map((line) => Array.from(line, () => "plain"));
  for (const token of tokens.filter((row) => row !== "" && !row.startsWith("#"))) {
    const [line, column, text, name] = token.split("\t");
    classes[line - 1].fill(name, column - 1, column - 1 + text.length);
  }
  return classes;
}

/** Returns each character of a coloured script with the style variables that apply to it. */
function drawnCharacters(html) {
  const characters = [];
  const walk = (node, inherited) => {
    if (node.nodeType === 3) {
      characters.push(...Array.from(node.textContent, (character) => ({ character, style: inherited })));
      return;
    }
    const own = (node.getAttribute("style") ?? "")
      .split(";")
      .filter(Boolean)
      .map((rule) => rule.split(":"));
    const style = { ...inherited, ...Object.fromEntries(own) };
    node.childNodes.forEach((child) => walk(child, style));
  };
  walk(parseHTML(html).document.querySelector("pre"), {});
  return characters;
}

test("every character of the shared samples has the colour of its class, light and dark", () => {
  assert.ok(samples.length >= 13);
  const seen = new Set();
  const differences = [];
  for (const sample of samples) {
    const drawn = drawnCharacters(colourPCM(sample.lines.join("\n")));
    assert.equal(drawn.map(({ character }) => character).join(""), sample.lines.join("\n"));
    const classes = expectedClasses(sample).flatMap((line, i) => (i === 0 ? line : ["line end", ...line]));
    drawn.forEach(({ character, style }, i) => {
      if (classes[i] === "line end") {
        return;
      }
      seen.add(classes[i]);
      const { light, dark, underline } = palette.classes[classes[i]];
      const want = [light, dark, underline ? "underline" : "none", underline ? "underline" : "none"];
      const got = [
        style["--shiki-light"],
        style["--shiki-dark"],
        style["--shiki-light-text-decoration"] ?? "none",
        style["--shiki-dark-text-decoration"] ?? "none",
      ];
      if (got.join() !== want.join()) {
        differences.push(
          `${sample.name}, character ${i + 1}, ${JSON.stringify(character)} (${classes[i]}): ${got}, want ${want}`,
        );
      }
    });
  }
  assert.deepEqual(differences, []);
  assert.deepEqual([...seen].sort(), Object.keys(palette.classes).sort(), "the samples show every class");
});

test("both modes have the palette's background", () => {
  const [{ style }] = drawnCharacters(colourPCM("a"));
  assert.equal(style["--shiki-light-bg"], palette.background.light);
  assert.equal(style["--shiki-dark-bg"], palette.background.dark);
});

test("the script on a page keeps its text, however Hugo escapes it", (t) => {
  const folder = mkdtempSync(path.join(tmpdir(), "pages-"));
  t.after(() => rmSync(folder, { recursive: true }));
  const file = path.join(folder, "index.html");
  writeFileSync(
    file,
    '<p>a</p><pre><code class="language-pcm">a = &quot;&lt;&#34; &#43; &#x27;&amp;lt;\r\nb\r\n</code></pre><pre><code>$&amp;</code></pre>',
  );
  colourPages(folder);
  const blocks = [...parseHTML(readFileSync(file, "utf8")).document.querySelectorAll("pre")];
  assert.deepEqual(
    blocks.map((block) => block.textContent),
    [`a = "<" + '&lt;\nb`, "$&"],
  );
});
