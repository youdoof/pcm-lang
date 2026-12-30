// The how-to guides and full examples, read from their files in site/content/guides/.
import { readdirSync, readFileSync } from "node:fs";
import * as path from "node:path";
import { repoDir } from "./site.js";

const folder = path.join(repoDir, "site/content/guides");

/**
 * Every guide and full example, in the order of the site. "off" marks one that
 * its own file takes off the site, "full" a full example.
 */
export const guideFiles = readdirSync(folder)
  .filter((file) => file.endsWith(".md") && file !== "_index.md")
  .map((file) => {
    const text = readFileSync(path.join(folder, file), "utf8");
    const [, matter, title] = text.match(/^---\r?\n([\s\S]*?)^---\r?\n[\s\S]*?^# (.+?)\r?$/m) ?? [];
    return {
      file,
      address: `/pcm-lang/guides/${path.basename(file, ".md")}/`,
      title,
      weight: Number(matter?.match(/^weight: (\d+)/m)?.[1]),
      off: /^draft: true\b/m.test(matter ?? ""),
      full: /^full_example: true\b/m.test(matter ?? ""),
    };
  })
  .sort((a, b) => a.weight - b.weight);

/** Those that the site shows. */
export const liveGuides = guideFiles.filter((guide) => !guide.off);
