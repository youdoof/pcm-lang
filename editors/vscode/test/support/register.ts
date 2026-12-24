// Loaded before every test file (package.json, "test"): VS Code gives an
// extension the module "vscode", which is on no disk, so the tests get the
// stand-in instead.
import { registerHooks } from "node:module";
import * as path from "node:path";
import { pathToFileURL } from "node:url";

const standIn = pathToFileURL(path.join(__dirname, "vscode-module.js")).href;

registerHooks({
  resolve: (specifier, context, nextResolve) =>
    specifier === "vscode" ? { url: standIn, format: "commonjs", shortCircuit: true } : nextResolve(specifier, context),
});
