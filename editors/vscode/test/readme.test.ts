import * as assert from "node:assert/strict";
import { existsSync, readFileSync } from "node:fs";
import * as path from "node:path";
import { test } from "node:test";
import { manifest } from "./support/manifest";
import { extensionDir } from "./support/paths";

const readme = readFileSync(path.join(extensionDir, "README.md"), "utf8");

/** The names in the first column of the tables under a second-level heading. */
function namesUnder(heading: string): string[] {
  const section = readme.split(/^## /m).find((text) => text.startsWith(`${heading}\n`));
  assert.ok(section, `README.md has no section "${heading}"`);
  return [...section.matchAll(/^\| `([^`]+)`/gm)].map((match) => match[1]!).sort();
}

test("the README lists exactly the extension's settings", () => {
  assert.deepEqual(namesUnder("Settings"), Object.keys(manifest.contributes.configuration.properties).sort());
});

test("the README lists exactly the editor defaults that the extension changes", () => {
  assert.deepEqual(
    namesUnder("Changed editor defaults"),
    Object.keys(manifest.contributes.configurationDefaults["[pcm]"]).sort(),
  );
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
