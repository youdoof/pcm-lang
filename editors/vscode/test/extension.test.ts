import * as assert from "node:assert/strict";
import * as path from "node:path";
import { test } from "node:test";
import { manifest } from "./support/manifest";
import { extensionDir } from "./support/paths";
import { fakeEditor } from "./support/editor";

test("the program the manifest names starts", () => {
  const context = fakeEditor().context(extensionDir);
  const extension = require(path.join(extensionDir, manifest.main));
  assert.doesNotThrow(() => extension.activate(context));
});
