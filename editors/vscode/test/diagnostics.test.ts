import * as assert from "node:assert/strict";
import { existsSync, writeFileSync } from "node:fs";
import * as path from "node:path";
import { test } from "node:test";
import { Uri } from "vscode";
import { showFindings } from "../src/diagnostics";
import { delay, eventually, fakeEditor } from "./support/editor";
import { extensionFolderWithPcmLint, temporaryFolder } from "./support/pcm-lint";

const extensionFolder = extensionFolderWithPcmLint();
const scripts = temporaryFolder();

/** Writes a script and returns its address. */
function script(name: string, text: string): Uri {
  const file = path.join(scripts, name);
  writeFileSync(file, text);
  return Uri.file(file);
}

test("an opened file shows its findings", async () => {
  const editor = fakeEditor();
  showFindings(editor.context(extensionFolder));
  const text = "a = 1\r\n    for i = 1 to 3 // count\r\n";
  const document = editor.open(script("Prüfung 1.para", text), text);
  await editor.shows(document, ["2 error unclosed-block"]);
  assert.deepEqual(editor.problems(document), ["2:4-18 Missing next for this for block."]);
  assert.equal(editor.diagnostics(document)[0]!.source, "pcm-lint");
});

const unclosed = "for i = 1 to 3\r\n";
const closed = "for i = 1 to 3\r\nnext i\r\n";
const untitled = (name: string) => Uri.parse(`untitled:${name}`);

/** Long enough for a run that should not happen to show up. */
const aWhile = () => delay(700);

test("files that are open at the start are checked", async () => {
  const editor = fakeEditor();
  const document = editor.open(untitled("start"), unclosed);
  showFindings(editor.context(extensionFolder));
  await editor.shows(document, ["1 error unclosed-block"]);
});

test("the file on disk is read until it is edited", async () => {
  const editor = fakeEditor();
  showFindings(editor.context(extensionFolder));
  // The editor makes mixed line ends the same when it opens a file.
  const document = editor.open(script("mixed.para", "a = 1\r\nb = 2\nc = 3\r\n"), "a = 1\r\nb = 2\r\nc = 3\r\n");
  await editor.shows(document, ["3 error bare-line-feed"]);
  editor.edit(document, "a = 1\r\nb = 2\r\nfor c = 3 to 4\r\n");
  await editor.shows(document, ["3 error unclosed-block"]);
});

test("a file that is no file on disk is read from the editor", async () => {
  const editor = fakeEditor();
  showFindings(editor.context(extensionFolder));
  const document = editor.open(Uri.parse("vscode-vfs://github/a/b.para"), unclosed);
  await editor.shows(document, ["1 error unclosed-block"]);
});

test("other languages and older versions of a file are left alone", async () => {
  const editor = fakeEditor();
  showFindings(editor.context(extensionFolder));
  const plain = editor.open(untitled("plain"), unclosed, { languageId: "plaintext" });
  const old = editor.open(Uri.parse("git:/a/b.para"), unclosed);
  editor.edit(plain, unclosed);
  await aWhile();
  assert.deepEqual([...editor.problems(plain), ...editor.problems(old)], []);
});

test("onType checks once the typing stops for 300 ms", async (t) => {
  const editor = fakeEditor();
  showFindings(editor.context(extensionFolder));
  const document = editor.open(untitled("typed"), closed);
  await aWhile();
  t.mock.timers.enable({ apis: ["setTimeout"] });
  editor.edit(document, unclosed);
  t.mock.timers.tick(299);
  editor.edit(document, `// more\r\n${unclosed}`);
  t.mock.timers.tick(299);
  await aWhile();
  assert.deepEqual(editor.problems(document), []);
  t.mock.timers.tick(1);
  await editor.shows(document, ["2 error unclosed-block"]);
});

test("onSave checks when a file opens and when it is saved", async () => {
  const editor = fakeEditor({ "pcm.lint.run": "onSave" });
  showFindings(editor.context(extensionFolder));
  const uri = script("saved.para", unclosed);
  const document = editor.open(uri, unclosed);
  await editor.shows(document, ["1 error unclosed-block"]);
  editor.edit(document, closed);
  await aWhile();
  assert.equal(editor.problems(document).length, 1);
  script("saved.para", closed);
  editor.save(document);
  await editor.shows(document, []);
});

test("off checks nothing, and a changed setting applies at once", async () => {
  const editor = fakeEditor({ "pcm.lint.run": "off" });
  showFindings(editor.context(extensionFolder));
  const document = editor.open(untitled("off"), unclosed);
  editor.edit(document, unclosed);
  editor.save(document);
  await aWhile();
  assert.deepEqual(editor.problems(document), []);
  editor.configure("pcm.lint.run", "onType");
  await editor.shows(document, ["1 error unclosed-block"]);
  editor.configure("pcm.lint.run", "off");
  await editor.shows(document, []);
});

test("findings go when the file closes, and a run that is still going adds none", async () => {
  const editor = fakeEditor();
  showFindings(editor.context(extensionFolder));
  const document = editor.open(untitled("closing"), unclosed);
  await editor.shows(document, ["1 error unclosed-block"]);
  editor.close(document);
  assert.deepEqual(editor.problems(document), []);
  editor.close(editor.open(document.uri, unclosed));
  await aWhile();
  assert.deepEqual(editor.problems(document), []);
});

// Node stands in for a pcm-lint of the test's own making: given "-" it runs
// the document's text as a program.
const node = { "pcm.lint.path": process.execPath };
const says = (line: number) => `console.log("-:${line}: error: Made up. [zero-step]");\n`;

test("a slow run never overwrites the findings of a newer one", async () => {
  const editor = fakeEditor(node);
  showFindings(editor.context(extensionFolder));
  const started = path.join(scripts, "started");
  const slow = `require("node:fs").writeFileSync(${JSON.stringify(started)}, ""); setTimeout(() => { ${says(1)} }, 1500);`;
  const document = editor.open(untitled("slow"), slow);
  await eventually(() => assert.ok(existsSync(started)));
  editor.edit(document, `\n${says(2)}`);
  await editor.shows(document, ["2 error zero-step"]);
  await delay(1600);
  await editor.shows(document, ["2 error zero-step"]);
});

test("a run that fails takes the old findings away", async () => {
  const editor = fakeEditor(node);
  showFindings(editor.context(extensionFolder));
  const document = editor.open(untitled("fails"), says(1));
  await editor.shows(document, ["1 error zero-step"]);
  editor.edit(document, `${says(1)}process.exitCode = 2;`);
  await editor.shows(document, []);
});

test("pcm.lint.path never searches PATH", async () => {
  const editor = fakeEditor({ "pcm.lint.path": path.basename(process.execPath) });
  showFindings(editor.context(extensionFolder));
  const document = editor.open(untitled("relative"), says(1));
  await aWhile();
  assert.deepEqual(editor.problems(document), []);
});

test("each kind has its severity, and each optional check its setting", async () => {
  const editor = fakeEditor();
  showFindings(editor.context(extensionFolder));
  const document = editor.open(
    untitled("kinds"),
    "for i = 1 to 3 step 0\r\nnext i\r\na = 2 ** 3 ** 2\r\nb = other[i]\r\nc = seen\r\nrepeat\r\n",
  );
  const always = ["1 warning zero-step", "6 error unclosed-block"];
  await editor.shows(document, always);
  editor.configure("pcm.lint.externalParams", true);
  await editor.shows(document, [always[0]!, "5 information external-parameter-read", always[1]!]);
  editor.configure("pcm.lint.externalParams", false);
  editor.configure("pcm.lint.extraWarnings", true);
  await editor.shows(document, [always[0]!, "3 warning chained-power", always[1]!]);
});

test("the underline covers the code, or the whole line when there is none", async () => {
  const editor = fakeEditor(node);
  showFindings(editor.context(extensionFolder));
  const text = `\t${says(1).trimEnd()} \t// comment // more\n  // only a comment\n\n`;
  const document = editor.open(untitled("underline"), text + says(2) + says(3) + says(99));
  await editor.shows(document, [1, 2, 3, 7].map((line) => `${line} error zero-step`));
  assert.deepEqual(editor.problems(document), [
    "1:1-49 Made up.",
    "2:2-19 Made up.",
    "3:0-0 Made up.",
    "7:0-0 Made up.",
  ]);
});

test("a check name links to its section of the guide, at the extension's release", async () => {
  const links = async (version: string) => {
    const editor = fakeEditor(node);
    showFindings(editor.context(extensionFolder, version));
    const document = editor.open(untitled("links"), says(1) + says(2).replace("zero-step", "a-later-check"));
    await editor.shows(document, ["1 error zero-step", "2 error a-later-check"]);
    return editor.diagnostics(document).map(({ code }) => String((code as { target: Uri }).target));
  };
  assert.deepEqual(await links("1.2.3"), [
    "https://github.com/youdoof/pcm-lang/blob/v1.2.3/docs/lint.md#step-0-warning",
    "https://github.com/youdoof/pcm-lang/blob/v1.2.3/docs/lint.md",
  ]);
  assert.match((await links("0.0.0"))[0]!, /\/blob\/master\/docs\/lint\.md#step-0-warning$/);
});
