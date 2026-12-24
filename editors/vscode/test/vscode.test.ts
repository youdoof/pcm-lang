import * as assert from "node:assert/strict";
import { test } from "node:test";
import * as vscode from "vscode";
import { textDocument, useVscode } from "./support/vscode";

test("code under test sees the parts the test gives", () => {
  const shown: string[] = [];
  useVscode({ window: { showWarningMessage: async (message: string) => void shown.push(message) } });
  void vscode.window.showWarningMessage("careful");
  assert.deepEqual(shown, ["careful"]);
});

test("a part no test gave fails and names itself", () => {
  useVscode({ window: {} });
  assert.throws(() => vscode.languages, /vscode\.languages/);
  assert.throws(() => vscode.window.showErrorMessage("x"), /vscode\.window\.showErrorMessage/);
});

test("a document gives its lines and text", () => {
  const document = textDocument("a = 1\r\n  b = 2\r\n");
  assert.equal(document.languageId, "pcm");
  assert.equal(document.lineCount, 3);
  assert.equal(document.lineAt(1).text, "  b = 2");
  assert.equal(document.getText(), "a = 1\r\n  b = 2\r\n");
  assert.equal(document.getText(new vscode.Range(0, 4, 1, 3)), "1\r\n  b");
  assert.equal(document.offsetAt(new vscode.Position(1, 2)), 9);
  assert.deepEqual(document.positionAt(9), new vscode.Position(1, 2));
});
