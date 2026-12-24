import * as assert from "node:assert/strict";
import * as path from "node:path";
import { test } from "node:test";
import { manifest } from "./support/manifest";
import { extensionDir } from "./support/paths";
import { extensionContext, useVscode } from "./support/vscode";

test("the program the manifest names starts", () => {
  useVscode({
    languages: {
      registerCompletionItemProvider: () => ({ dispose: () => {} }),
      registerSignatureHelpProvider: () => ({ dispose: () => {} }),
    },
    workspace: { textDocuments: [], onDidOpenTextDocument: () => ({ dispose: () => {} }) },
  });
  const extension = require(path.join(extensionDir, manifest.main));
  assert.doesNotThrow(() => extension.activate(extensionContext()));
});
