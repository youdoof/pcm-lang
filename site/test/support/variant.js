// A second build of the site, with changes that no real page has yet.
import { execFileSync } from "node:child_process";
import { cpSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import * as path from "node:path";
import { parseHTML } from "linkedom";
import { repoDir } from "./site.js";

/**
 * Builds a copy of the site with Hugo alone, after changing files in it, and
 * returns a function that reads its pages as readPage does. Each change is the
 * path of a file in the repository and what makes its new text from the old.
 * A Hugo warning is an error, as in build.js.
 */
export function buildVariant(t, changes) {
  const copy = mkdtempSync(path.join(tmpdir(), "variant-"));
  t.after(() => rmSync(copy, { recursive: true }));
  const skipped = new Set(["node_modules", "public", ".hugo"]);
  for (const folder of ["site", "docs", "examples", "editors", "lexers"]) {
    cpSync(path.join(repoDir, folder), path.join(copy, folder), {
      recursive: true,
      filter: (file) => !skipped.has(path.basename(file)),
    });
  }
  for (const [file, change] of Object.entries(changes)) {
    writeFileSync(path.join(copy, file), change(readFileSync(path.join(copy, file), "utf8")));
  }
  const hugo = execFileSync("bash", [path.join(repoDir, "site/hugo.sh")], { encoding: "utf8" }).trim();
  const publicDir = path.join(copy, "site/public");
  execFileSync(hugo, ["--source", path.join(copy, "site"), "--destination", publicDir, "--panicOnWarning"]);
  return (address) => parseHTML(readFileSync(path.join(publicDir, address, "index.html"), "utf8")).document;
}
