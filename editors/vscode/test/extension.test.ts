import * as assert from "node:assert/strict";
import * as path from "node:path";
import { test } from "node:test";
import { eventually, fakeEditor, untitled } from "./support/editor";
import { manifest } from "./support/manifest";
import { extensionDir } from "./support/paths";

test("the program the manifest names starts, and completion works when pcm-lint cannot run", async () => {
  const editor = fakeEditor({ "pcm.lint.path": path.join(extensionDir, "missing") });
  const document = editor.open(untitled("script"), "");
  const extension = require(path.join(extensionDir, manifest.main));
  extension.activate(editor.context(extensionDir));
  await eventually(() => assert.equal(editor.warnings.length, 1));
  const items = (await editor.completions(document)) as { label: unknown }[];
  assert.ok(items.some(({ label }) => label === "endif"));
  assert.equal(editor.formats(), "pcm");
});
