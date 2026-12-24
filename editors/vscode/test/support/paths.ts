import * as path from "node:path";

/** The extension's folder, editors/vscode. This file runs from out/test/support/. */
export const extensionDir = path.resolve(__dirname, "../../..");

/** The repository's root folder. */
export const repoDir = path.resolve(extensionDir, "../..");
