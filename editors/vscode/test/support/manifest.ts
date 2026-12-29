import { readFileSync } from "node:fs";
import * as path from "node:path";
import { extensionDir } from "./paths";

/** Reads a JSON file of the extension, its path relative to editors/vscode. */
export function readJson(file: string): ReturnType<typeof JSON.parse> {
  return JSON.parse(readFileSync(path.join(extensionDir, file), "utf8"));
}

/** The extension's package.json. */
export const manifest = readJson("package.json");
