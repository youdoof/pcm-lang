// The built site, as the tests read it.
import { existsSync, readFileSync } from "node:fs";
import * as path from "node:path";
import { parseHTML } from "linkedom";

const siteDir = path.resolve(import.meta.dirname, "../..");

/** The repository's root folder. */
export const repoDir = path.dirname(siteDir);

/** The folder build.js writes, served as /pcm-lang/. */
export const publicDir = path.join(siteDir, "public");

/** Returns the document at an address below /pcm-lang/, such as "reference/functions/instr/". */
export function readPage(address) {
  const file = path.join(publicDir, address, "index.html");
  if (!existsSync(file)) {
    throw new Error(`the site has no page ${address}`);
  }
  return parseHTML(readFileSync(file, "utf8")).document;
}

/** Returns an element's text with each run of white space made one space. */
export function textOf(element) {
  return element.textContent.replace(/\s+/g, " ").trim();
}
