// Builds the site into public/: Hugo first, then each step in steps/ over
// Hugo's output, in name order. A step is a file whose default export is a
// function that gets the folder. Any Hugo warning fails the build.
import { execFileSync } from "node:child_process";
import { readdirSync, rmSync } from "node:fs";
import * as path from "node:path";

const siteDir = import.meta.dirname;
const publicDir = path.join(siteDir, "public");

const hugo = execFileSync("bash", [path.join(siteDir, "hugo.sh")], {
  encoding: "utf8",
  stdio: ["ignore", "pipe", "inherit"],
}).trim();
rmSync(publicDir, { recursive: true, force: true }); // Hugo leaves old pages there
execFileSync(hugo, ["--source", siteDir, "--destination", publicDir, "--panicOnWarning"], { stdio: "inherit" });

for (const file of readdirSync(path.join(siteDir, "steps")).sort()) {
  const step = await import(`./steps/${file}`);
  await step.default(publicDir);
}
