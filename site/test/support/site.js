// The built site, as the tests read it.
import { existsSync, readdirSync, readFileSync } from "node:fs";
import * as path from "node:path";
import { parseHTML } from "linkedom";

const siteDir = path.resolve(import.meta.dirname, "../..");

/** The repository's root folder. */
export const repoDir = path.dirname(siteDir);

/** The folder build.js writes, served as /pcm-lang/. */
export const publicDir = path.join(siteDir, "public");

/** Returns the document at an address below /pcm-lang/, such as "reference/functions/instr/", of the site built in a folder. */
export function readPage(address, folder = publicDir) {
  const file = path.join(folder, address, "index.html");
  if (!existsSync(file)) {
    throw new Error(`the site has no page ${address}`);
  }
  return parseHTML(readFileSync(file, "utf8")).document;
}

/** Returns the address of every page of the site, in the form readPage takes. The home page is "". */
export function pageAddresses(folder = publicDir) {
  return readdirSync(folder, { recursive: true })
    .map((file) => file.split(path.sep).join("/"))
    .filter((file) => file === "index.html" || file.endsWith("/index.html"))
    .map((file) => file.slice(0, -"index.html".length))
    .sort();
}

/** Returns the text a reader sees in an element, with each run of white space made one space. The notes of its badges are hidden. */
export function textOf(element) {
  const seen = element.cloneNode(true);
  seen.querySelectorAll(".badge-note").forEach((note) => note.remove());
  return seen.textContent.replace(/\s+/g, " ").trim();
}
