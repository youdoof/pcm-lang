// A second build of the site, with changes that no real page has yet.
import { cpSync, existsSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import * as path from "node:path";
import { runHugo } from "../../hugo.js";
import { readPage, repoDir } from "./site.js";

/**
 * Builds a copy of the site with Hugo alone, after changing files in it, and
 * returns the folder of the built site and "read", which reads its pages as
 * readPage does. Each change is the path of a file in the repository and what
 * makes its new text from the old: from "" for a new file, and undefined deletes
 * one. "t" deletes the copy after the test, or after all tests of the file.
 * A Hugo warning is an error, as in build.js.
 */
export function buildVariant(t, changes) {
  const copy = mkdtempSync(path.join(tmpdir(), "variant-"));
  t.after(() => rmSync(copy, { recursive: true }));
  const skipped = new Set(["node_modules", "public", ".hugo", ".hugo_build.lock"]);
  for (const folder of ["site", "docs", "editors", "lexers"]) {
    cpSync(path.join(repoDir, folder), path.join(copy, folder), {
      recursive: true,
      filter: (file) => !skipped.has(path.basename(file)),
    });
  }
  for (const [name, change] of Object.entries(changes)) {
    const file = path.join(copy, name);
    const text = change(existsSync(file) ? readFileSync(file, "utf8") : "");
    if (text === undefined) {
      rmSync(file);
    } else {
      writeFileSync(file, text);
    }
  }
  const publicDir = path.join(copy, "site/public");
  runHugo(path.join(copy, "site"), publicDir);
  return { publicDir, read: (address) => readPage(address, publicDir) };
}

/** The facts of a function in site/data/functions.json that has none. */
const noFacts = {
  ...{ calls: [], arguments: [], repeats: 0, returns: null, labels: [], manual: "", evidence: "", description: "" },
  ...{ citation: "", status: "Neither label", warning: "", notes: "", read_more: [] },
};

/**
 * Returns the changes for buildVariant that replace all that the site knows about
 * some functions, but their group and task. "functions" gives for each name its
 * facts as in site/data/functions.json, and in "body" the text below the block
 * of its file. What is not given is empty, so that a test does not depend on
 * what the real page says.
 */
export function madeUpFunctions(functions) {
  const bodies = Object.entries(functions).map(([name, { body = "" }]) => [
    `docs/reference/functions/${name}.md`,
    () => `---\nname: ${name}\n---\n${body}`,
  ]);
  return {
    "site/data/functions.json": (text) => {
      const data = JSON.parse(text);
      for (const [name, { body, ...facts }] of Object.entries(functions)) {
        Object.assign(
          data.functions.find((one) => one.name === name),
          noFacts,
          facts,
        );
      }
      return JSON.stringify(data);
    },
    ...Object.fromEntries(bodies),
  };
}
