// Colours every PCM code block of every page.
import { readdirSync, readFileSync, writeFileSync } from "node:fs";
import * as path from "node:path";
import { colourPCM } from "../pcm-colours.js";

const block = /<pre[^>]*><code class="language-pcm"[^>]*>([\s\S]*?)<\/code><\/pre>/g;

/** @param {string} publicDir */
export default function colourPages(publicDir) {
  for (const name of readdirSync(publicDir, { recursive: true, encoding: "utf8" })) {
    if (!name.endsWith(".html")) {
      continue;
    }
    const file = path.join(publicDir, name);
    const page = readFileSync(file, "utf8");
    const coloured = page.replace(block, (_, code) =>
      colourPCM(textOfHTML(code).replace(/\r\n/g, "\n").replace(/\n$/, "")),
    );
    if (coloured.includes("language-pcm")) {
      throw new Error(`${name}: a PCM code block was not coloured`);
    }
    if (coloured !== page) {
      writeFileSync(file, coloured);
    }
  }
}

/** @type {Record<string, string>} */
const named = { amp: "&", lt: "<", gt: ">", quot: '"', apos: "'" };

/** Decodes the character references Hugo writes: Markdown gives &quot;, a layout gives &#34;. @param {string} html */
function textOfHTML(html) {
  return html.replace(/&(?:#x([0-9a-f]+)|#([0-9]+)|([a-z]+));/gi, (reference, hex, decimal, name) => {
    if (name) {
      if (!Object.hasOwn(named, name)) {
        throw new Error(`unknown character reference ${reference} in a PCM code block`);
      }
      return named[name];
    }
    return String.fromCodePoint(hex ? parseInt(hex, 16) : Number(decimal));
  });
}
