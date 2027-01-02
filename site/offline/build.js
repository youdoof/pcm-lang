// Turns the built site in public/ into the offline copy, which works when a
// reader opens its index.html, with no server and no network:
//   node offline/build.js X.Y.Z FOLDER
// FOLDER must not exist. `make offline-copy` builds the site, runs this, and
// checks the result. public/ stays as it is.
import { copyFileSync, cpSync, mkdirSync, readdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import * as path from "node:path";
import { build } from "esbuild";
import { fileOf } from "./address.js";

const live = "https://youdoof.github.io/pcm-lang/";
const github = "https://github.com/youdoof/pcm-lang";

const [version, copy] = process.argv.slice(2);
if (!version || !copy) {
  throw new Error("usage: node offline/build.js X.Y.Z FOLDER");
}
const here = import.meta.dirname;
const publicDir = path.join(here, "../public");

cpSync(publicDir, copy, { recursive: true, errorOnExist: true, force: false });
await writeScripts(copy);
writeIndex(copy);
for (const file of ["banner.css", "banner.js"]) {
  copyFileSync(path.join(here, file), path.join(copy, file));
}
for (const file of filesIn(copy).filter((name) => name.endsWith(".html"))) {
  const page = path.join(copy, file);
  writeFileSync(page, offlinePage(readFileSync(page, "utf8"), "../".repeat(file.split(path.sep).length - 1) || "./"));
}

/** @param {string} folder */
function filesIn(folder) {
  return readdirSync(folder, { recursive: true, encoding: "utf8" }).sort();
}

/**
 * Makes ordinary scripts of the modules, which browsers block on file://. Each
 * keeps its file name.
 * @param {string} folder
 */
async function writeScripts(folder) {
  /** @type {import("esbuild").BuildOptions} */
  const ordinary = { bundle: true, format: "iife", target: "es2022", allowOverwrite: true, logLevel: "silent" };
  const scripts = filesIn(path.join(folder, "js")).map((file) => path.join(folder, "js", file));
  const [search, ...others] = filesIn(path.join(folder, "search"));
  if (!search || others.length) {
    throw new Error("search/ must hold one script");
  }
  const built = [
    await build({ ...ordinary, entryPoints: scripts, outdir: path.join(folder, "js") }),
    await build({
      ...ordinary,
      entryPoints: [path.join(here, "search.js")],
      outfile: path.join(folder, "search", search),
      minify: true,
      alias: { "built-pagefind": path.join(publicDir, "pagefind/pagefind.js") },
      inject: [path.join(here, "files.js")], // its "fetch" takes the place of the browser's
      define: { "import.meta.url": "undefined" }, // Pagefind looks for its folder there, and we name it
    }),
  ];
  const warnings = built.flatMap((result) => result.warnings.map(({ text }) => text));
  if (warnings.length) {
    throw new Error(`esbuild: ${warnings.join("; ")}`);
  }
}

/** Packs the files that Pagefind asks for into pagefind/data.js, which files.js loads. @param {string} folder */
function writeIndex(folder) {
  const pagefind = path.join(folder, "pagefind");
  /** @type {Record<string, string>} */
  const files = {};
  for (const file of filesIn(pagefind)) {
    if (/\.(json|pagefind|pf_\w+)$/.test(file)) {
      files[file.replaceAll(path.sep, "/")] = readFileSync(path.join(pagefind, file)).toString("base64");
    }
  }
  rmSync(pagefind, { recursive: true });
  mkdirSync(pagefind);
  writeFileSync(path.join(pagefind, "data.js"), `offlineFiles(${JSON.stringify(files)});\n`);
}

/**
 * Returns a page of the site as the copy holds it. "root" leads from the page to
 * the folder of the copy.
 * @param {string} page
 * @param {string} root
 */
function offlinePage(page, root) {
  const banner =
    `<div class="offline-banner" role="note">Offline copy of version ${version}. Links to GitHub and the ` +
    `<a href="${live}">live site</a> need an internet connection.</div>\n<script src="${root}banner.js"></script>\n`;
  return page
    .replaceAll(' data-site="/pcm-lang/"', ` data-site="${root}"`)
    .replace(/ (href|src)="\/pcm-lang\/([^"]*)"/g, (_, name, address) => ` ${name}="${root}${fileOf(address)}"`)
    .replaceAll('<script type="module" src=', "<script defer src=")
    .replace(/<p class="development-version">.*?<\/p>\n?/s, "")
    .replace(new RegExp(`(?<=href="${github}/(?:blob|tree)/)master(?=/)`, "g"), `v${version}`)
    .replace(/(?<=\/issues\/new\?page=[^"&]*)(?=["&])/g, `+%28offline+copy+${version}%29`)
    .replace("</head>", `<link rel="stylesheet" href="${root}banner.css">\n</head>`)
    .replace(/<a class="skip".*?<\/a>\n/, (skip) => skip + banner);
}
