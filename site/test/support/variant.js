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
