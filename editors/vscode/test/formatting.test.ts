import * as assert from "node:assert/strict";
import { existsSync, readFileSync, writeFileSync } from "node:fs";
import * as path from "node:path";
import { test, type TestContext } from "node:test";
import { TextDocumentSaveReason } from "vscode";
import { showFindings } from "../src/diagnostics";
import { formatScripts } from "../src/formatting";
import { includedProgram } from "../src/program";
import { cancellation, eventually, fakeEditor, node, untitled } from "./support/editor";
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

/**
 * Formats a text that must stay as it is, as "Format Document" does, and
 * returns the reason that the user reads and what the log adds to it.
 */
async function failure(
  text: string,
  settings: Record<string, unknown>,
  options: { tabSize?: number } = {},
): Promise<{ reason: string; details: string }> {
  const editor = fakeEditor(settings);
  formatScripts(editor.context(folder));
  const document = editor.open(untitled("script"), text);
  assert.deepEqual(await editor.format(document, options), []);
  assert.equal(document.getText(), text);
  assert.equal(editor.warnings.length, 1);
  const { message, buttons } = editor.warnings[0]!;
  assert.deepEqual(buttons, ["Open settings", "Show log"]);
  const start = "script was not formatted. ";
  assert.ok(message.startsWith(start), message);
  assert.equal(editor.log.lines.length, 1);
  assert.ok(editor.log.lines[0]!.startsWith(`PCM: ${message}`), editor.log.lines[0]);
  return {
    reason: message.slice(start.length),
    details: editor.log.lines[0]!.slice(`PCM: ${message}`.length).trim(),
  };
}

const useStandIn = { "pcm.format.path": program };

test("a missing program", async () => {
  const missing = path.join(folder, "missing", "pcm-fmt");
  const { reason } = await failure("a=1", { "pcm.format.path": missing });
  assert.equal(reason, `There is no program at ${missing}.`);
  // The folder of this extension holds none for this system either.
  assert.match((await failure("a=1", {})).reason, /^There is no program at .*pcm-fmt(\.exe)?\.$/);
});

test("a program the system does not start", async () => {
  // Linux refuses it because it may not be executed, Windows because it is no program.
  const blocked = path.join(folder, "blocked.exe");
  writeFileSync(blocked, "This is not a program.", { mode: 0o644 });
  const { reason } = await failure("a=1", { "pcm.format.path": blocked });
  assert.match(reason, /^The system did not let pcm-fmt start \([A-Z]+\)\.$/);
});

test("pcm.format.path must be a full path, and PATH is not searched", async () => {
  const { reason } = await failure("a=1", { "pcm.format.path": "go" });
  assert.equal(reason, 'The setting pcm.format.path needs a full path, not "go".');
});

test("pcm.format.path must be text", async () => {
  for (const value of [5, 0, false, null, ["pcm-fmt"]]) {
    const { reason } = await failure("a=1", { "pcm.format.path": value });
    assert.equal(reason, `The setting pcm.format.path needs a full path, not ${JSON.stringify(value)}.`);
  }
});

test("a system without an included program", async (t) => {
  const real = Object.getOwnPropertyDescriptor(process, "platform")!;
  t.after(() => Object.defineProperty(process, "platform", real));
  Object.defineProperty(process, "platform", { ...real, value: "darwin" });
  assert.equal(
    (await failure("a=1", {})).reason,
    `The extension includes no pcm-fmt for macOS (${process.arch}). ` +
      "To format scripts, set pcm.format.path to the full path of one.",
  );
});

test("output of a run that fails is never applied", async () => {
  const refuses = act({ stdout: "half of", stderr: "-: error: Cannot decode file.\n", exit: 2 });
  assert.equal((await failure(refuses, useStandIn)).reason, "Cannot decode file.");
  const panics = act({ stdout: "half of", stderr: "panic: oh no", exit: 3 });
  const { reason, details } = await failure(panics, useStandIn);
  assert.equal(reason, "pcm-fmt stopped unexpectedly (exit status 3).");
  assert.equal(details, `Program: ${program}\npanic: oh no`);
});

test("a failed guarantee check is a fault in pcm-fmt, not in the script", async () => {
  // What pcm-fmt prints; a test in cmd/pcm-fmt pins it.
  const sentence =
    "Formatting line 1 could change what the script does, so nothing was written. " +
    "This is a fault in pcm-fmt, not in the script.";
  const { reason } = await failure(act({ stderr: `-: error: ${sentence}\n`, exit: 2 }), useStandIn);
  assert.equal(reason, sentence);
});

test("a tab size that pcm-fmt refuses is no fault in pcm-fmt", async () => {
  const real = includedProgram("pcm-fmt", extensionFolder, process.platform, process.arch);
  const { reason } = await failure("a=1", { "pcm.format.path": real }, { tabSize: 101 });
  assert.equal(reason, "pcm-fmt cannot use the tab size 101: --indent needs a whole number from 1 to 100.");
});

test("a program that does not know the options says so", async () => {
  // What pcm-lint prints when pcm.format.path names it by mistake.
  const usage = act({ stderr: 'Unknown option "--indent".\nUsage: pcm-lint [--help] FILE...\n', exit: 2 });
  assert.equal(
    (await failure(usage, useStandIn)).reason,
    'The program does not take the options that the extension gives it: Unknown option "--indent".',
  );
});

// Such as another program that pcm.format.path names by mistake.
test("output that is not the same script is never applied", async () => {
  for (const stdout of ["", "something else"]) {
    assert.equal((await failure(act({ stdout }), useStandIn)).reason, "The program did not return the same script.");
  }
});

test("a run is stopped after 5 seconds and leaves no process behind", async () => {
  const file = path.join(folder, "slow");
  const { reason } = await failure(act({ stdout: "half of", hang: file }), useStandIn);
  assert.equal(reason, "pcm-fmt took longer than 5 seconds and was stopped.");
  const pid = Number(readFileSync(file, "utf8"));
  await eventually(() => assert.throws(() => process.kill(pid, 0), { code: "ESRCH" }));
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
  assert.deepEqual(editor.warnings, []);
});

const crashes = act({ exit: 3 });

/** An editor in which pcm-fmt crashes on the open script. */
function withCrash() {
  const editor = fakeEditor(useStandIn);
  const context = editor.context(folder);
  formatScripts(context);
  const document = editor.open(untitled("script"), crashes);
  return {
    editor,
    context,
    document,
    /** How many warnings an action adds. */
    async warningsFrom(action: () => Promise<unknown>): Promise<number> {
      const before = editor.warnings.length;
      await action();
      return editor.warnings.length - before;
    },
    /** "Format Document" by hand. */
    byHand: () => editor.format(document),
    /** A save that formats, with the event before a save first, as VS Code normally does it. */
    async save(): Promise<void> {
      editor.beginSave(document);
      await editor.format(document);
      editor.save(document);
    },
  };
}

/** Holds the clock and what waits for it, and returns a way to move it on by so many milliseconds. */
function holdClock(t: TestContext): (milliseconds: number) => void {
  t.mock.timers.enable({ apis: ["Date", "setTimeout"], now: Date.now() });
  return (milliseconds) => t.mock.timers.tick(milliseconds);
}

const minute = 60_000;

test("the buttons open the formatting settings and the log", async () => {
  for (const button of ["Open settings", "Show log"]) {
    const { editor, byHand } = withCrash();
    editor.willPress(button);
    await byHand();
    await eventually(() => assert.ok(editor.log.shown || editor.executed.length > 0));
    assert.equal(editor.log.shown, button === "Show log");
    const opened = [["workbench.action.openSettings", "pcm.format"]];
    assert.deepEqual(editor.executed, button === "Open settings" ? opened : []);
  }
});

test("a failure on save warns once per session, and by hand every time", async (t) => {
  const wait = holdClock(t);
  const { editor, warningsFrom, byHand, save } = withCrash();
  const warnings: number[] = [];
  for (const action of [byHand, save, save, byHand, save, byHand, byHand]) {
    warnings.push(await warningsFrom(action));
    wait(minute);
  }
  assert.deepEqual(warnings, [1, 1, 0, 1, 0, 1, 1]);
  assert.equal(editor.log.lines.length, 7);
});

test("saves in quick succession warn once", async () => {
  const { warningsFrom, save } = withCrash();
  assert.deepEqual([await warningsFrom(save), await warningsFrom(save), await warningsFrom(save)], [1, 0, 0]);
});

test("a save goes ahead after a failure, without waiting for an answer", async () => {
  const { editor, document, save } = withCrash();
  editor.willNotAnswer();
  await save();
  assert.equal(editor.warnings.length, 1);
  assert.equal(document.getText(), crashes);
  assert.equal(document.isDirty, false);
});

test("by hand says why after a save that never completes", async (t) => {
  holdClock(t);
  const { editor, document, warningsFrom, byHand, save } = withCrash();
  await save(); // the session's one warning
  const unfinished = async () => {
    editor.beginSave(document);
    await editor.format(document);
  };
  assert.equal(await warningsFrom(unfinished), 0);
  assert.equal(await warningsFrom(byHand), 1);
});

test("by hand says why after a save that stops before it formats", async (t) => {
  const wait = holdClock(t);
  const { editor, document, warningsFrom, byHand, save } = withCrash();
  await save();
  wait(minute);
  editor.beginSave(document);
  wait(2001);
  assert.equal(await warningsFrom(byHand), 1);
});

// The extension takes this failure for the save's at first, and nothing else would say why.
test("by hand says why right after a save that stops before it formats", async (t) => {
  const wait = holdClock(t);
  const { editor, document, warningsFrom, byHand, save } = withCrash();
  await save();
  wait(minute);
  editor.beginSave(document);
  await byHand();
  assert.equal(await warningsFrom(async () => wait(2001)), 1);
  assert.equal(await warningsFrom(async () => wait(minute)), 0);
});

test("the end of another save does not hide a failure by hand", async (t) => {
  const wait = holdClock(t);
  const { editor, document, warningsFrom, byHand, save } = withCrash();
  await save();
  for (const reason of [TextDocumentSaveReason.Manual, TextDocumentSaveReason.AfterDelay]) {
    wait(minute);
    editor.beginSave(document);
    await byHand();
    const another = async () => {
      editor.beginSave(document, reason);
      editor.save(document);
      wait(minute);
    };
    assert.equal(await warningsFrom(another), 1, "once pcm-fmt has failed");
    editor.beginSave(document);
    const formatting = byHand();
    await another();
    assert.equal(await warningsFrom(() => formatting), 1, "while pcm-fmt runs");
  }
});

// "Save without Formatting" has no event before it.
test("a save without that event does not hide a failure while pcm-fmt runs", async (t) => {
  const wait = holdClock(t);
  const { editor, document, warningsFrom, byHand, save } = withCrash();
  await save();
  wait(minute);
  editor.beginSave(document);
  const formatting = byHand();
  editor.save(document);
  await formatting;
  assert.equal(await warningsFrom(async () => wait(2001)), 1);
});

test("a cancelled formatting does not hide the failure of a later one", async (t) => {
  const wait = holdClock(t);
  const { editor, document, warningsFrom, byHand, save } = withCrash();
  await save();
  wait(minute);
  const file = path.join(folder, "overtaken");
  editor.edit(document, act({ hang: file }));
  const { token, cancel } = cancellation();
  editor.beginSave(document);
  const cancelled = editor.format(document, { token });
  await eventually(() => assert.ok(existsSync(file)));
  editor.edit(document, crashes);
  editor.beginSave(document);
  await byHand();
  cancel();
  await cancelled;
  assert.equal(await warningsFrom(async () => wait(2001)), 1);
});

test("a save that completes in time stays silent for good", async (t) => {
  const wait = holdClock(t);
  const { editor, document, warningsFrom, save } = withCrash();
  await save();
  const slowSave = async () => {
    editor.beginSave(document);
    await editor.format(document);
    wait(1900);
    editor.save(document);
    wait(minute);
  };
  assert.equal(await warningsFrom(slowSave), 0);
  assert.equal(await warningsFrom(slowSave), 0);
});

test("a file that closes while its save is unclear does not take the message with it", async (t) => {
  const wait = holdClock(t);
  const { editor, document, warningsFrom, byHand, save } = withCrash();
  await save();
  wait(minute);
  editor.beginSave(document);
  await byHand();
  editor.close(document);
  assert.equal(await warningsFrom(async () => wait(2001)), 1);
  assert.match(editor.warnings.at(-1)!.message, /^script was not formatted\. /);
});

test("nothing waits on after the window closes", async (t) => {
  const wait = holdClock(t);
  const { editor, context, document, warningsFrom, byHand, save } = withCrash();
  await save();
  wait(minute);
  editor.beginSave(document);
  await byHand();
  context.subscriptions.forEach((subscription) => subscription.dispose());
  assert.equal(await warningsFrom(async () => wait(minute)), 0);
  assert.equal(editor.log.lines.length, 2, "the log has both failures");
});

// VS Code can do this after its extension host restarts. Nothing then tells the
// two apart while pcm-fmt runs, so every failure is shown.
test("no failure is hidden when the event before a save comes after the formatting", async (t) => {
  const wait = holdClock(t);
  const { editor, document, warningsFrom, byHand, save } = withCrash();
  await save();
  wait(minute);
  const lateEvent = async () => {
    await editor.format(document);
    editor.beginSave(document);
  };
  assert.equal(await warningsFrom(lateEvent), 1);
  assert.equal(await warningsFrom(byHand), 1, "after a save that never completes");
  wait(minute);
  assert.equal(await warningsFrom(lateEvent), 1);
  editor.save(document);
  assert.equal(await warningsFrom(byHand), 1, "after a save that completes");
});

test("a save without formatting hides nothing", async (t) => {
  const wait = holdClock(t);
  const { editor, document, warningsFrom, byHand, save } = withCrash();
  await save();
  wait(minute);
  editor.beginSave(document);
  editor.save(document);
  assert.equal(await warningsFrom(byHand), 1);
  wait(minute);
  // VS Code never formats when it saves by itself after a delay.
  editor.beginSave(document, TextDocumentSaveReason.AfterDelay);
  assert.equal(await warningsFrom(byHand), 1);
});

test("the save of one file does not hide a failure by hand in another", async () => {
  const { editor, document, warningsFrom, save } = withCrash();
  const other = editor.open(untitled("other"), crashes);
  await save();
  editor.beginSave(document);
  assert.equal(await warningsFrom(() => editor.format(other)), 1);
});

test("the linter's findings, message and status are its own", async () => {
  const editor = fakeEditor({ ...node, ...useStandIn });
  const context = editor.context(folder);
  showFindings(context);
  formatScripts(context);
  // Node runs the text as pcm-lint; the stand-in for pcm-fmt cannot read it, and crashes.
  const finds = 'console.log("-:1: error: Made up. [zero-step]"); process.exitCode = 1;';
  const document = editor.open(untitled("both"), finds);
  await editor.shows(document, ["1 error zero-step"]);
  editor.beginSave(document);
  await editor.format(document);
  assert.match(editor.warnings[0]!.message, /^both was not formatted\. /);
  assert.equal(editor.problems(document).length, 1);
  assert.equal(editor.status(), undefined);
  editor.edit(document, "process.exitCode = 3;");
  await eventually(() => assert.equal(editor.warnings.length, 2));
  assert.match(editor.warnings[1]!.message, /^both was not checked\. /);
  assert.equal(editor.status(), editor.warnings[1]!.message);
});
