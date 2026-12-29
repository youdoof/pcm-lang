import * as assert from "node:assert/strict";
import { test } from "node:test";
import type { TextDocument, Uri } from "vscode";
import { warnAboutLostLetters } from "../src/encoding";
import { extensionContext, textDocument, useVscode } from "./support/vscode";

const lost = "a = 1 // Winkel in \uFFFD\r\n";

function pcmFile(text: string, extra: Partial<TextDocument> = {}): TextDocument {
  return textDocument(text, { uri: { scheme: "file", path: "/scripts/bore_pcm.txt" } as Uri, ...extra });
}

/**
 * Starts the feature with some documents already open. Returns the warnings
 * shown, and a function that opens one more document. The stand-in has no way
 * to edit or save, so the feature fails here if it tries to.
 */
function start(...open: TextDocument[]) {
  const warnings: string[] = [];
  const listeners: ((document: TextDocument) => unknown)[] = [];
  useVscode({
    window: { showWarningMessage: async (message: string) => void warnings.push(message) },
    workspace: {
      textDocuments: open,
      onDidOpenTextDocument: (listener) => {
        listeners.push(listener);
        return { dispose: () => void listeners.splice(listeners.indexOf(listener), 1) };
      },
    },
  });
  const context = extensionContext();
  warnAboutLostLetters(context);
  const opens = (document: TextDocument) => listeners.forEach((listener) => listener(document));
  return { warnings, opens, context };
}

test("a PCM file that opens with lost letters draws one warning that says what to do", () => {
  const { warnings, opens } = start();
  opens(pcmFile(lost));
  assert.equal(warnings.length, 1);
  assert.match(warnings[0]!, /bore_pcm\.txt/);
  assert.match(warnings[0]!, /reopen .*Windows-1252 before saving/i);
  assert.match(warnings[0]!, /lost/);
});

test("a PCM file without lost letters draws no warning", () => {
  const { warnings, opens } = start();
  opens(pcmFile("a = 1 // Winkel in °, Maß in µm, für ä\r\n"));
  assert.deepEqual(warnings, []);
});

// Opening the first PCM file is what starts the extension.
test("a PCM file that was open before the extension started draws the warning", () => {
  const { warnings } = start(pcmFile(lost), pcmFile("a = 1\r\n"));
  assert.equal(warnings.length, 1);
});

const others: [name: string, document: TextDocument][] = [
  ["a file of another language", pcmFile(lost, { languageId: "plaintext" })],
  [
    "a new file, which has no encoding to reopen with",
    pcmFile(lost, { uri: { scheme: "untitled", path: "Untitled-1" } as Uri }),
  ],
  [
    "the old version in a Git comparison, which cannot be saved",
    pcmFile(lost, { uri: { scheme: "git", path: "/scripts/bore_pcm.txt" } as Uri }),
  ],
];

for (const [name, document] of others) {
  test(`${name} draws no warning`, () => {
    const { warnings, opens } = start();
    opens(document);
    assert.deepEqual(warnings, []);
  });
}

test("nothing is watched after the extension stops", () => {
  const { warnings, opens, context } = start();
  context.subscriptions.forEach((subscription) => subscription.dispose());
  opens(pcmFile(lost));
  assert.deepEqual(warnings, []);
});
