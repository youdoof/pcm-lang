// Builds the site into public/: Hugo first, then each step in steps/ over
// Hugo's output, in name order. A step is a file whose default export is a
// function that gets the folder.
import { readdirSync, rmSync } from "node:fs";
import * as path from "node:path";
import { runHugo } from "./hugo.js";

const siteDir = import.meta.dirname;
const publicDir = path.join(siteDir, "public");

rmSync(publicDir, { recursive: true, force: true }); // Hugo leaves old pages there
runHugo(siteDir, publicDir);

for (const file of readdirSync(path.join(siteDir, "steps")).sort()) {
  const step = await import(`./steps/${file}`);
  await step.default(publicDir);
}
