import * as assert from "node:assert/strict";
import { existsSync, readFileSync } from "node:fs";
import * as path from "node:path";
import { test } from "node:test";
import { manifest } from "./support/manifest";
import { extensionDir } from "./support/paths";

const readme = readFileSync(path.join(extensionDir, "README.md"), "utf8");

/**
 * The first two columns of the table under a second-level heading: each
 * setting's name and its value as written. A Windows checkout may give the
 * file CR LF line ends.
 */
function valuesUnder(heading: string): Record<string, string> {
  const section = readme.split(/^## /m).find((text) => text.split(/\r?\n/)[0] === heading);
  assert.ok(section, `README.md has no section "${heading}"`);
  const rows = [...section.matchAll(/^\| `([^`]+)` \| (.*?) \|/gm)];
  return Object.fromEntries(rows.map((row) => [row[1]!, row[2]!]));
}

test("the README lists exactly the extension's settings, with their defaults", () => {
  const settings = Object.entries<{ default: unknown }>(manifest.contributes.configuration.properties);
  assert.deepEqual(
    valuesUnder("Settings"),
    Object.fromEntries(
      settings.map(([name, setting]) => [name, setting.default === "" ? "empty" : `\`${setting.default}\``]),
    ),
  );
});

test("the README lists exactly the editor defaults that the extension changes, with their values", () => {
  // They are written as the user would write them in settings.json.
  const listed = Object.entries(valuesUnder("Changed editor defaults")).map(([name, value]) => [
    name,
    JSON.parse(value.replace(/^`(.*)`$/, "$1")),
  ]);
  assert.deepEqual(Object.fromEntries(listed), manifest.contributes.configurationDefaults["[pcm]"]);
});

test("the README shows the setting that turns on formatting on save, for PCM files only", () => {
  const blocks = [...readme.matchAll(/^ *```json\r?\n([\s\S]*?)^ *```/gm)].map((match) => JSON.parse(`{${match[1]}}`));
  assert.ok(blocks.some((settings) => settings["[pcm]"]?.["editor.formatOnSave"] === true));
  assert.ok(blocks.every((settings) => !("editor.formatOnSave" in settings)));
});

test("the README says that the project is independent, and which CALYPSO it was checked against", () => {
  assert.ok(
    readme.includes(
      "This is an independent project. It is not made, endorsed or supported by ZEISS. " +
        "ZEISS and CALYPSO are trademarks of their respective owners.",
    ),
  );
  assert.ok(readme.includes("Checked against CALYPSO 2021. Other versions may differ."));
});

// Packaging turns them into GitHub addresses without looking at the files.
test("the README's relative links lead to files", () => {
  const links = [...readme.matchAll(/\]\((?!https?:)([^)#]+)/g)].map((match) => match[1]!);
  assert.deepEqual(
    links.filter((link) => !existsSync(path.join(extensionDir, link))),
    [],
  );
});
