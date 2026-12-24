import { existsSync } from "node:fs";
import * as path from "node:path";
import * as vscode from "vscode";
import { reportFailures } from "./failures";
import { guideAnchors } from "./guide-anchors";
import { type Finding, lint, type Outcome } from "./linter";
import { includedProgram } from "./program";

/** How long the typing must stop before a script is checked, in milliseconds. */
const typingPause = 300;

/** Shows what pcm-lint finds in the open PCM files. */
export function showFindings(context: vscode.ExtensionContext): void {
  const collection = vscode.languages.createDiagnosticCollection("pcm-lint");
  const failures = reportFailures(context);
  const guide = guideAddress(context.extension.packageJSON.version);
  /** The check of each document that waits or runs. Aborting it cancels its wait or stops its run. */
  const checks = new Map<vscode.TextDocument, AbortController>();

  const cancel = (document: vscode.TextDocument) => {
    checks.get(document)?.abort();
    checks.delete(document);
  };
  const clear = (document: vscode.TextDocument) => {
    cancel(document);
    collection.delete(document.uri);
    failures.remove(document);
  };
  const check = (document: vscode.TextDocument, wait = 0) => {
    cancel(document);
    const controller = new AbortController();
    const { signal } = controller;
    checks.set(document, controller);
    const timer = setTimeout(async () => {
      const outcome = await lintDocument(document, context.extensionPath, signal);
      if (!signal.aborted) {
        checks.delete(document);
        show(document, outcome);
      }
    }, wait);
    signal.addEventListener("abort", () => clearTimeout(timer));
  };

  /** The one place where every run ends, unless a newer check or a close cancelled it. */
  const show = (document: vscode.TextDocument, outcome: Outcome) => {
    if ("failure" in outcome) {
      collection.delete(document.uri);
      failures.add(document, outcome.failure);
      return;
    }
    collection.set(
      document.uri,
      outcome.findings.map((finding) => diagnostic(document, finding, guide)),
    );
    // What stopped pcm-lint may be gone for the other files too.
    if (failures.remove(document)) {
      failures
        .documents()
        .filter((other) => !checks.has(other))
        .forEach((other) => check(other));
    }
  };

  const checkUnlessOff = (document: vscode.TextDocument) => {
    if (isEditablePcm(document) && runSetting(document) !== "off") {
      check(document);
    }
  };
  const checkAgain = (document: vscode.TextDocument) => {
    clear(document);
    checkUnlessOff(document);
  };

  context.subscriptions.push(
    collection,
    { dispose: () => checks.forEach((controller) => controller.abort()) },
    vscode.workspace.onDidOpenTextDocument(checkUnlessOff),
    vscode.workspace.onDidChangeTextDocument(({ document }) => {
      if (isEditablePcm(document) && runSetting(document) === "onType") {
        check(document, typingPause);
      }
    }),
    vscode.workspace.onDidSaveTextDocument((document) => {
      if (isEditablePcm(document) && runSetting(document) === "onSave") {
        check(document);
      }
    }),
    // Also fires when the user picks another language for the document.
    vscode.workspace.onDidCloseTextDocument(clear),
    vscode.workspace.onDidChangeConfiguration((change) => {
      if (change.affectsConfiguration("pcm.lint")) {
        vscode.workspace.textDocuments.forEach(checkAgain);
      }
    }),
  );
  vscode.workspace.textDocuments.forEach(checkUnlessOff);
}

/**
 * Whether the document is PCM that someone may edit, saved or not. Read-only sources, such
 * as the older version in a Git comparison, are not.
 */
function isEditablePcm(document: vscode.TextDocument): boolean {
  const { scheme } = document.uri;
  return (
    document.languageId === "pcm" &&
    (scheme === "file" || scheme === "untitled" || vscode.workspace.fs.isWritableFileSystem(scheme) === true)
  );
}

function settings(document: vscode.TextDocument): vscode.WorkspaceConfiguration {
  return vscode.workspace.getConfiguration("pcm.lint", document);
}

function runSetting(document: vscode.TextDocument): string | undefined {
  return settings(document).get<string>("run");
}

const systemNames: Partial<Record<NodeJS.Platform, string>> = { darwin: "macOS", linux: "Linux", win32: "Windows" };

async function lintDocument(
  document: vscode.TextDocument,
  extensionPath: string,
  signal: AbortSignal,
): Promise<Outcome> {
  const configured = settings(document).get<string>("path");
  // A bare name would make the system search PATH.
  if (configured && !path.isAbsolute(configured)) {
    return { failure: { reason: `The setting pcm.lint.path needs a full path, not "${configured}".` } };
  }
  const program = configured || includedProgram(extensionPath, process.platform, process.arch);
  if (!program) {
    const system = systemNames[process.platform] ?? process.platform;
    return {
      failure: {
        reason:
          `The extension includes no pcm-lint for ${system} (${process.arch}). ` +
          "To check scripts, set pcm.lint.path to the full path of one.",
      },
    };
  }
  const flags: string[] = [];
  if (settings(document).get<boolean>("externalParams")) {
    flags.push("--external-params");
  }
  if (settings(document).get<boolean>("extraWarnings")) {
    flags.push("--extra-warnings");
  }
  // VS Code makes mixed line ends the same when it opens a file, so until the
  // first edit only the file itself shows a bare line feed. A deleted file
  // stays open, and then only the editor has the text.
  const onDisk = document.uri.scheme === "file" && !document.isDirty && existsSync(document.uri.fsPath);
  return lint(program, flags, onDisk ? { file: document.uri.fsPath } : { text: document.getText() }, signal);
}

/** The linter guide at the extension's release tag, or on master for an unstamped build. */
function guideAddress(version: string): string {
  const ref = version === "0.0.0" ? "master" : `v${version}`;
  return `https://github.com/youdoof/pcm-lang/blob/${ref}/docs/lint.md`;
}

const severities = { error: "Error", warning: "Warning", advisory: "Information" } as const;

function diagnostic(document: vscode.TextDocument, finding: Finding, guide: string): vscode.Diagnostic {
  const result = new vscode.Diagnostic(
    codeRange(document, finding.line - 1),
    finding.message,
    vscode.DiagnosticSeverity[severities[finding.kind]],
  );
  const anchor = guideAnchors[finding.check];
  result.source = "pcm-lint";
  result.code = { value: finding.check, target: vscode.Uri.parse(anchor ? `${guide}#${anchor}` : guide) };
  return result;
}

/**
 * The code on a line, without its indentation and its comment, or the whole
 * text of a line that holds no code.
 */
function codeRange(document: vscode.TextDocument, reported: number): vscode.Range {
  // With onSave, an edit during the run may have removed the line.
  const line = Math.min(reported, document.lineCount - 1);
  const { text } = document.lineAt(line);
  const beforeComment = text.split("//")[0]!;
  const code = beforeComment.trim() ? beforeComment : text;
  const end = code.trimEnd().length;
  return new vscode.Range(line, Math.min(code.length - code.trimStart().length, end), line, end);
}
