import * as assert from "node:assert/strict";
import * as path from "node:path";
import { test } from "node:test";
import type { Extension, languages } from "vscode";
import { manifest } from "./support/manifest";
import { extensionDir } from "./support/paths";
import { extensionContext, useVscode } from "./support/vscode";

test("the program the manifest names starts", () => {
  const dispose = () => {};
  const register = () => ({ dispose });
  useVscode({
    languages: {
      registerCompletionItemProvider: register,
      registerSignatureHelpProvider: register,
      createDiagnosticCollection: (() => ({ dispose })) as unknown as typeof languages.createDiagnosticCollection,
    },
    workspace: {
      textDocuments: [],
      onDidOpenTextDocument: register,
      onDidChangeTextDocument: register,
      onDidSaveTextDocument: register,
      onDidCloseTextDocument: register,
      onDidChangeConfiguration: register,
    },
  });
  const context = extensionContext({
    extensionPath: extensionDir,
    extension: { packageJSON: manifest } as Extension<unknown>,
  });
  const extension = require(path.join(extensionDir, manifest.main));
  assert.doesNotThrow(() => extension.activate(context));
});
