// Colours PCM as VS Code does: Shiki with the extension's grammar, and the
// light and dark theme that cmd/catalogen writes from the shared palette.
import { readFileSync } from "node:fs";
import * as path from "node:path";
import { createHighlighter } from "shiki";

/** @param {string} file */
const readJSON = (file) => JSON.parse(readFileSync(path.resolve(import.meta.dirname, file), "utf8"));

/** @type {{ themes: import("shiki").ThemeRegistrationRaw[] }} */
const { themes } = readJSON("data/themes.json");
const [light, dark] = themes.map((theme) => theme.name ?? "");

const shiki = await createHighlighter({
  themes,
  // Shiki finds a language by the grammar's name, which is "PCM" there.
  langs: [{ ...readJSON("../editors/vscode/syntaxes/pcm.tmLanguage.json"), name: "pcm" }],
});

/**
 * Returns a script as an HTML <pre>. Each token carries its colours as the
 * variables --shiki-light and --shiki-dark, and assets/css/code.css picks one.
 * @param {string} script
 */
export function colourPCM(script) {
  return shiki.codeToHtml(script, {
    lang: "pcm",
    themes: { light, dark },
    defaultColor: false,
    // Otherwise the space before an undocumented function is underlined with it.
    mergeWhitespaces: "never",
  });
}
