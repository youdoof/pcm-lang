// Runs the pinned Hugo.
import { execFileSync } from "node:child_process";
import * as path from "node:path";

/**
 * Builds the pages of the site in a folder, such as this one, into another.
 * Any Hugo warning fails the build.
 * @param {string} siteDir
 * @param {string} publicDir
 */
export function runHugo(siteDir, publicDir) {
  const hugo = execFileSync("bash", [path.join(import.meta.dirname, "hugo.sh")], {
    encoding: "utf8",
    stdio: ["ignore", "pipe", "inherit"],
  }).trim();
  execFileSync(hugo, ["--source", siteDir, "--destination", publicDir, "--panicOnWarning"], {
    stdio: ["ignore", "ignore", "inherit"],
  });
}
