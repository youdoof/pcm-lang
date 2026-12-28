import * as assert from "node:assert/strict";
import { existsSync, readFileSync } from "node:fs";
import * as path from "node:path";
import { test } from "node:test";
import { formatScripts } from "../src/formatting";
import { cancellation, eventually, fakeEditor, untitled } from "./support/editor";
import { act, extensionFolderWith, standIn, temporaryFolder } from "./support/programs";

const extensionFolder = extensionFolderWith("pcm-fmt");
const folder = temporaryFolder();
const program = standIn();

test("an unindented block is indented", async () => {
  const editor = fakeEditor();
  formatScripts(editor.context(extensionFolder));
  const document = editor.open(untitled("block"), "if a > 1 then\r\nb = 2\r\nendif\r\n");
  await editor.format(document);
  assert.equal(document.getText(), "if a > 1 then\r\n    b = 2\r\nendif\r\n");
  assert.deepEqual(editor.log.lines, []);
});

test("letters and line ends go through unchanged", async () => {
  const editor = fakeEditor();
  formatScripts(editor.context(extensionFolder));
  const windows = editor.open(untitled("windows"), 'if a > 1 then\r\nb = "ä 20° µm €"\r\nendif');
  await editor.format(windows);
  assert.equal(windows.getText(), 'if a > 1 then\r\n    b = "ä 20° µm €"\r\nendif');
  // CALYPSO does not end a line at a bare line feed, so this holds no block to indent.
  const unix = editor.open(untitled("unix"), "if a > 1 then\nb = 2\nendif\n");
  assert.deepEqual(await editor.format(unix), []);
});

test("the editor's tab size is the width of an indent", async () => {
  const editor = fakeEditor();
  formatScripts(editor.context(extensionFolder));
  const document = editor.open(untitled("width"), "if a > 1 then\r\nb = 2\r\nendif\r\n");
  await editor.format(document, { tabSize: 2 });
  assert.equal(document.getText(), "if a > 1 then\r\n  b = 2\r\nendif\r\n");
});

test("a formatted script gets no edit", async () => {
  const editor = fakeEditor();
  formatScripts(editor.context(extensionFolder));
  const document = editor.open(untitled("formatted"), "if a > 1 then\r\n    b = 2\r\nendif\r\n");
  assert.deepEqual(await editor.format(document), []);
  assert.deepEqual(editor.log.lines, []);
});

// The stand-in throws if the extension registers anything else, such as the
// formatting of a selection.
test("whole PCM files are formatted, and nothing else", () => {
  const editor = fakeEditor();
  formatScripts(editor.context(extensionFolder));
  assert.equal(editor.formats(), "pcm");
});

test("notes go to the log only", async () => {
  const editor = fakeEditor();
  formatScripts(editor.context(extensionFolder));
  const document = editor.open(untitled("notes"), "b  =  2\r\nnext i\r\n");
  await editor.format(document);
  assert.equal(document.getText(), "b = 2\r\nnext i\r\n");
  assert.equal(editor.log.lines.length, 1);
  assert.match(editor.log.lines[0]!, /^PCM: notes:2: note: This next line does not fit the blocks around it\./);
  assert.deepEqual(editor.warnings, []);
});

/** Formats a text that must stay as it is, and returns what the log says. */
async function failure(text: string, settings: Record<string, unknown>): Promise<string> {
  const editor = fakeEditor(settings);
  formatScripts(editor.context(folder));
  const document = editor.open(untitled("script"), text);
  assert.deepEqual(await editor.format(document), []);
  assert.equal(document.getText(), text);
  assert.equal(editor.log.lines.length, 1);
  const start = "PCM: script was not formatted. ";
  assert.ok(editor.log.lines[0]!.startsWith(start), editor.log.lines[0]);
  return editor.log.lines[0]!.slice(start.length);
}

const useStandIn = { "pcm.format.path": program };

test("a missing program changes nothing", async () => {
  const missing = path.join(folder, "missing", "pcm-fmt");
  assert.ok((await failure("a=1", { "pcm.format.path": missing })).startsWith(`There is no program at ${missing}.`));
  // The folder of this extension holds none for this system either.
  assert.match(await failure("a=1", {}), /^There is no program at .*pcm-fmt(\.exe)?\.\n/);
});

test("pcm.format.path must be a full path, and PATH is not searched", async () => {
  assert.equal(await failure("a=1", { "pcm.format.path": "go" }), 'The setting pcm.format.path needs a full path, not "go".');
});

test("output of a run that fails is never applied", async () => {
  const refuses = act({ stdout: "half of", stderr: "-: error: Cannot decode file.\n", exit: 2 });
  assert.match(await failure(refuses, useStandIn), /^Cannot decode file\.\nProgram: /);
  const crashes = act({ stdout: "half of", stderr: "panic: oh no", exit: 3 });
  assert.match(await failure(crashes, useStandIn), /^pcm-fmt stopped unexpectedly \(exit status 3\)\.\n.*panic: oh no/s);
});

test("a tab size that pcm-fmt refuses changes nothing", async () => {
  const editor = fakeEditor();
  formatScripts(editor.context(extensionFolder));
  const document = editor.open(untitled("wide"), "a=1");
  assert.deepEqual(await editor.format(document, { tabSize: 101 }), []);
  assert.match(editor.log.lines[0]!, /--indent needs a whole number from 1 to 100/);
});

// Such as another program that pcm.format.path names by mistake.
test("output that is not the same script is never applied", async () => {
  for (const stdout of ["", "something else"]) {
    assert.match(await failure(act({ stdout }), useStandIn), /^The program did not return the same script\./);
  }
});

test("a run is stopped after 5 seconds", async () => {
  const hangs = act({ stdout: "half of", hang: path.join(folder, "slow") });
  assert.match(await failure(hangs, useStandIn), /^pcm-fmt took longer than 5 seconds and was stopped\./);
});

test("a cancelled request stops the program and is no failure", async () => {
  const editor = fakeEditor(useStandIn);
  formatScripts(editor.context(folder));
  const file = path.join(folder, "cancelled");
  const document = editor.open(untitled("cancelled"), act({ hang: file }));
  const { token, cancel } = cancellation();
  const formatting = editor.format(document, { token });
  await eventually(() => assert.ok(existsSync(file) && readFileSync(file, "utf8")));
  cancel();
  assert.deepEqual(await formatting, []);
  const pid = Number(readFileSync(file, "utf8"));
  await eventually(() => assert.throws(() => process.kill(pid, 0), { code: "ESRCH" }));
  assert.deepEqual(editor.log.lines, []);
});
