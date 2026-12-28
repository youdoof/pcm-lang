// Writes the search index of all pages to pagefind/, with the settings in
// assets/search/settings.js. It must run last: it reads the finished pages.
import { readdirSync, rmSync } from "node:fs";
import * as path from "node:path";
import { close, createIndex } from "pagefind";
import { index as settings, pages } from "../assets/search/settings.js";

export default async function writeSearchIndex(publicDir) {
  const outputPath = path.join(publicDir, "pagefind");
  try {
    const { index, errors } = await createIndex(settings);
    fail(errors);
    fail((await index.addDirectory({ path: publicDir, glob: pages })).errors);
    fail((await index.writeFiles({ outputPath })).errors);
  } finally {
    await close();
  }
  // Pagefind's ready-made search boxes and its highlighter, which the site does not use.
  for (const file of readdirSync(outputPath)) {
    if (/^pagefind-(.*ui|highlight)\./.test(file)) {
      rmSync(path.join(outputPath, file));
    }
  }
}

function fail(errors) {
  if (errors?.length) {
    throw new Error(`Pagefind: ${errors.join("; ")}`);
  }
}
