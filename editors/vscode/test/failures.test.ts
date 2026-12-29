import * as assert from "node:assert/strict";
import { readFileSync, writeFileSync } from "node:fs";
import * as path from "node:path";
import { test } from "node:test";
import { Uri } from "vscode";
import { showFindings } from "../src/diagnostics";
import { eventually, fakeEditor, node, untitled } from "./support/editor";
import { temporaryFolder } from "./support/programs";

const folder = temporaryFolder();

const finds = 'console.log("-:1: error: Made up. [zero-step]"); process.exitCode = 1;';
const crashes = 'console.error("What went wrong"); process.exitCode = 3;';

test("a crash takes the findings away and says so", async () => {
  const editor = fakeEditor(node);
  showFindings(editor.context(folder));
  const document = editor.open(untitled("crash"), finds);
  await editor.shows(document, ["1 error zero-step"]);
  assert.deepEqual(editor.warnings, []);
  assert.equal(editor.status(), undefined);
  editor.edit(document, crashes);
  await editor.shows(document, []);
  const message = "crash was not checked. pcm-lint stopped unexpectedly (exit status 3).";
  assert.deepEqual(editor.warnings, [{ message, buttons: ["Open settings", "Show log"] }]);
  assert.equal(editor.status(), message);
  assert.equal(editor.log.lines.length, 1);
  assert.match(editor.log.lines[0]!, /^PCM: crash was not checked\. .*What went wrong/s);
  assert.ok(editor.log.lines[0]!.includes(process.execPath));
});

/** Opens a document that pcm-lint cannot check, and returns the reason the user reads. */
async function reasonFor(text: string, settings: Record<string, unknown> = node): Promise<string> {
  const editor = fakeEditor(settings);
  showFindings(editor.context(folder));
  const document = editor.open(untitled("script"), text);
  await eventually(() => assert.equal(editor.warnings.length, 1));
  assert.deepEqual(editor.problems(document), []);
  const { message } = editor.warnings[0]!;
  assert.equal(editor.status(), message);
  assert.ok(editor.log.lines[0]!.startsWith(`PCM: ${message}`));
  const start = "script was not checked. ";
  assert.ok(message.startsWith(start), message);
  return message.slice(start.length);
}

const exits = (status: number, stderr: string) =>
  `console.error(${JSON.stringify(stderr)}); process.exitCode = ${status};`;

test("a missing program", async () => {
  const missing = path.join(folder, "missing", "pcm-lint");
  assert.equal(await reasonFor("", { "pcm.lint.path": missing }), `There is no program at ${missing}.`);
  // The folder of this extension holds none for this system either.
  assert.match(await reasonFor("", {}), /^There is no program at .*pcm-lint(\.exe)?\.$/);
});

test("a program the system does not start", async () => {
  // Linux refuses it because it may not be executed, Windows because it is no program.
  const blocked = path.join(folder, "blocked.exe");
  writeFileSync(blocked, "This is not a program.", { mode: 0o644 });
  assert.match(
    await reasonFor("", { "pcm.lint.path": blocked }),
    /^The system did not let pcm-lint start \([A-Z]+\)\.$/,
  );
});

test("a program too old for standard input", async () => {
  assert.equal(
    // What v1.0.1 prints.
    await reasonFor(exits(2, 'Unknown option "-".\nUsage: pcm-lint [--help] [--] FILE...')),
    "This pcm-lint is too old: the extension needs v1.1.0 or later.",
  );
});

test("exit status 2 is never a clean script", async () => {
  assert.equal(
    await reasonFor(exits(2, "-: error: Cannot decode file: byte 0x81 is unmapped in Windows-1252.")),
    "Cannot decode file: byte 0x81 is unmapped in Windows-1252.",
  );
  assert.equal(await reasonFor(exits(2, "panic: oh no")), "pcm-lint stopped unexpectedly (exit status 2).");
});

test("a program that is killed", async () => {
  // Windows knows no signals: there the program ends with exit status 1.
  assert.match(
    await reasonFor('process.kill(process.pid, "SIGKILL")'),
    /^pcm-lint stopped unexpectedly \((SIGKILL|exit status 1)\)\.$/,
  );
});

test("exit status 1 without an error is no result", async () => {
  assert.equal(await reasonFor("process.exitCode = 1"), "pcm-lint stopped unexpectedly (exit status 1).");
});

test("a run is stopped after 5 seconds and leaves no process behind", async () => {
  const file = path.join(folder, "pid");
  const hangs = `process.on("SIGTERM", () => {});
    require("node:fs").writeFileSync(${JSON.stringify(file)}, String(process.pid));
    setInterval(() => {}, 1000);`;
  const start = Date.now();
  assert.equal(await reasonFor(hangs), "pcm-lint took longer than 5 seconds and was stopped.");
  assert.ok(Date.now() - start >= 4900);
  const pid = Number(readFileSync(file, "utf8"));
  await eventually(() => assert.throws(() => process.kill(pid, 0), { code: "ESRCH" }));
});

test("a system without an included program", async (t) => {
  const real = Object.getOwnPropertyDescriptors(process);
  t.after(() => Object.defineProperties(process, { platform: real.platform, arch: real.arch }));
  const on = (platform: string, arch: string) => {
    Object.defineProperties(process, {
      platform: { ...real.platform, value: platform },
      arch: { ...real.arch, value: arch },
    });
    return reasonFor("", {});
  };
  const advice = "To check scripts, set pcm.lint.path to the full path of one.";
  assert.equal(await on("darwin", "arm64"), `The extension includes no pcm-lint for macOS (arm64). ${advice}`);
  assert.equal(await on("linux", "riscv64"), `The extension includes no pcm-lint for Linux (riscv64). ${advice}`);
  assert.equal(await on("freebsd", "x64"), `The extension includes no pcm-lint for freebsd (x64). ${advice}`);
});

test("pcm.lint.path must be a full path", async () => {
  assert.equal(
    await reasonFor("", { "pcm.lint.path": "pcm-lint" }),
    'The setting pcm.lint.path needs a full path, not "pcm-lint".',
  );
});

test("pcm.lint.path must be text", async () => {
  for (const value of [5, 0, false, null, ["pcm-lint"]]) {
    assert.equal(
      await reasonFor("", { "pcm.lint.path": value }),
      `The setting pcm.lint.path needs a full path, not ${JSON.stringify(value)}.`,
    );
  }
});

test("one message per session, whose buttons open the settings and the log", async () => {
  for (const button of ["Open settings", "Show log"]) {
    const editor = fakeEditor(node);
    showFindings(editor.context(folder));
    editor.willPress(button);
    const document = editor.open(untitled("once"), crashes);
    await eventually(() => assert.equal(editor.log.lines.length, 1));
    editor.edit(document, `${crashes}\n`);
    await eventually(() => assert.equal(editor.log.lines.length, 2));
    assert.equal(editor.warnings.length, 1);
    assert.equal(editor.log.shown, button === "Show log");
    const opened = [["workbench.action.openSettings", "pcm.lint"]];
    assert.deepEqual(editor.executed, button === "Open settings" ? opened : []);
  }
});

test("a click on the warning in the status area shows the log", async () => {
  const editor = fakeEditor(node);
  showFindings(editor.context(folder));
  editor.open(untitled("click"), crashes);
  await eventually(() => assert.ok(editor.status()));
  assert.equal(editor.log.shown, false);
  editor.clickStatus();
  assert.equal(editor.log.shown, true);
});

test("the status area keeps its warning until a run succeeds or the file closes", async () => {
  const editor = fakeEditor(node);
  showFindings(editor.context(folder));
  const document = editor.open(untitled("status"), crashes);
  await eventually(() => assert.ok(editor.status()));
  editor.edit(document, `${crashes}\n`);
  assert.ok(editor.status());
  editor.edit(document, "// clean");
  await eventually(() => assert.equal(editor.status(), undefined));
  editor.edit(document, crashes);
  await eventually(() => assert.ok(editor.status()));
  editor.close(document);
  assert.equal(editor.status(), undefined);
});

test("no warning stays when checking is switched off", async () => {
  const editor = fakeEditor(node);
  showFindings(editor.context(folder));
  editor.open(untitled("off"), crashes);
  await eventually(() => assert.ok(editor.status()));
  editor.configure("pcm.lint.run", "off");
  assert.equal(editor.status(), undefined);
});

test("one file's success does not hide that another was not checked", async () => {
  const editor = fakeEditor(node);
  showFindings(editor.context(folder));
  editor.open(untitled("bad"), crashes);
  await eventually(() => assert.ok(editor.status()));
  await editor.shows(editor.open(untitled("good"), finds), ["1 error zero-step"]);
  assert.match(String(editor.status()), /^bad was not checked/);
});

test("once the linter works again, every file that failed is checked again", async () => {
  const editor = fakeEditor(node);
  showFindings(editor.context(folder));
  const repaired = path.join(folder, "repaired");
  const text = `if (require("node:fs").existsSync(${JSON.stringify(repaired)})) { ${finds} } else { ${crashes} }`;
  const first = editor.open(untitled("first"), text);
  const second = editor.open(untitled("second"), text);
  await eventually(() => assert.equal(editor.log.lines.length, 2));
  writeFileSync(repaired, "");
  editor.edit(first, `${text}\n`);
  await editor.shows(second, ["1 error zero-step"]);
  assert.equal(editor.status(), undefined);
});

test("a file that is gone from disk is read from the editor", async () => {
  const editor = fakeEditor(node);
  showFindings(editor.context(folder));
  const document = editor.open(Uri.file(path.join(folder, "gone.para")), finds);
  await editor.shows(document, ["1 error zero-step"]);
  assert.deepEqual(editor.warnings, []);
});
