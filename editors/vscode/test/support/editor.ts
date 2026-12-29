import * as assert from "node:assert/strict";
import * as timers from "node:timers/promises";
import * as vscode from "vscode";
import { manifest } from "./manifest";
import { extensionContext, textDocument, useVscode } from "./vscode";

/** Waits in real time, also while a test holds the timers. */
export const delay = timers.setTimeout;

/** Repeats a check until it passes; after 20 seconds its error counts. */
export async function eventually(check: () => void): Promise<void> {
  const deadline = Date.now() + 20_000;
  for (;;) {
    try {
      return check();
    } catch (error) {
      if (Date.now() > deadline) {
        throw error;
      }
    }
    await delay(5);
  }
}

/** Settings that make Node stand in for pcm-lint: given "-" it runs the document's text as a program. */
export const node = { "pcm.lint.path": process.execPath };

/** The address of a new file that has never been saved. */
export const untitled = (name: string) => vscode.Uri.parse(`untitled:${name}`);

/** An event a test fires itself. */
function eventSource<T>() {
  const listeners = new Set<(event: T) => unknown>();
  const event = (listener: (event: T) => unknown) => {
    listeners.add(listener);
    return { dispose: () => listeners.delete(listener) } as unknown as vscode.Disposable;
  };
  return { event, fire: (value: T) => [...listeners].forEach((listener) => listener(value)) };
}

/** A request that the test can cancel. */
export function cancellation(): { token: vscode.CancellationToken; cancel(): void } {
  const requested = eventSource<unknown>();
  const token = { isCancellationRequested: false, onCancellationRequested: requested.event };
  return {
    token,
    cancel() {
      token.isCancellationRequested = true;
      requested.fire(undefined);
    },
  };
}

/** An editor with open documents, settings and a Problems panel. */
export function fakeEditor(initialSettings: Record<string, unknown> = {}) {
  const settings = { ...initialSettings };
  const documents: vscode.TextDocument[] = [];
  const contents = new Map<vscode.TextDocument, vscode.TextDocument>();
  const problems = new Map<string, readonly vscode.Diagnostic[]>();
  const opened = eventSource<vscode.TextDocument>();
  const changed = eventSource<vscode.TextDocumentChangeEvent>();
  const saving = eventSource<vscode.TextDocumentWillSaveEvent>();
  const saved = eventSource<vscode.TextDocument>();
  const closed = eventSource<vscode.TextDocument>();
  const configured = eventSource<vscode.ConfigurationChangeEvent>();

  const warnings: { message: string; buttons: string[] }[] = [];
  let answer: Promise<string | undefined> = Promise.resolve(undefined);
  const log = { lines: [] as string[], shown: false };
  let status: { item: Partial<vscode.StatusBarItem>; visible: boolean } | undefined;
  const commands = new Map<string, () => unknown>();
  const executed: unknown[][] = [];
  let completions: vscode.CompletionItemProvider | undefined;
  let formatter: { selector: vscode.DocumentSelector; provider: vscode.DocumentFormattingEditProvider } | undefined;

  // A setting the manifest does not declare has no value, as in VS Code.
  // One that is null in settings.json is null, not its default.
  const setting = (name: string) =>
    settings[name] === undefined ? manifest.contributes.configuration.properties[name]?.default : settings[name];

  useVscode({
    workspace: {
      textDocuments: documents,
      onDidOpenTextDocument: opened.event,
      onDidChangeTextDocument: changed.event,
      onWillSaveTextDocument: saving.event,
      onDidSaveTextDocument: saved.event,
      onDidCloseTextDocument: closed.event,
      onDidChangeConfiguration: configured.event,
      getConfiguration: ((section: string) => ({
        get: (name: string) => setting(`${section}.${name}`),
      })) as unknown as typeof vscode.workspace.getConfiguration,
      fs: {
        isWritableFileSystem: (scheme: string) => ({ file: true, "vscode-vfs": true, git: false })[scheme],
      } as vscode.FileSystem,
    },
    languages: {
      registerCompletionItemProvider: (_, provider) => {
        completions = provider;
        return { dispose() {} };
      },
      registerDocumentFormattingEditProvider: (selector, provider) => {
        formatter = { selector, provider };
        return { dispose() {} };
      },
      registerSignatureHelpProvider: () => ({ dispose() {} }),
      createDiagnosticCollection: (() => ({
        set: (uri: vscode.Uri, list: readonly vscode.Diagnostic[]) => problems.set(uri.toString(), list),
        delete: (uri: vscode.Uri) => problems.delete(uri.toString()),
        dispose: () => problems.clear(),
      })) as unknown as typeof vscode.languages.createDiagnosticCollection,
    },
    window: {
      showWarningMessage: (async (message: string, ...buttons: string[]) => {
        warnings.push({ message, buttons });
        return answer;
      }) as unknown as typeof vscode.window.showWarningMessage,
      createOutputChannel: ((name: string) => ({
        error: (text: string) => log.lines.push(`${name}: ${text}`),
        info: (text: string) => log.lines.push(`${name}: ${text}`),
        show: () => (log.shown = true),
        dispose: () => {},
      })) as unknown as typeof vscode.window.createOutputChannel,
      createStatusBarItem: (() => {
        const created = { item: {} as Partial<vscode.StatusBarItem>, visible: false };
        status = created;
        return Object.assign(created.item, {
          show: () => (created.visible = true),
          hide: () => (created.visible = false),
          dispose: () => (created.visible = false),
        });
      }) as unknown as typeof vscode.window.createStatusBarItem,
    },
    commands: {
      registerCommand: ((name: string, run: () => unknown) => {
        commands.set(name, run);
        return { dispose: () => commands.delete(name) };
      }) as unknown as typeof vscode.commands.registerCommand,
      executeCommand: (async (...call: unknown[]) => {
        executed.push(call);
      }) as typeof vscode.commands.executeCommand,
    },
  });

  return {
    context: (extensionPath: string, version = "0.0.0") =>
      extensionContext({
        extensionPath,
        extension: { packageJSON: { version } } as vscode.Extension<unknown>,
      }),

    open(uri: vscode.Uri, text: string, extra: Partial<vscode.TextDocument> = {}): vscode.TextDocument {
      const document = new Proxy({} as vscode.TextDocument, {
        get: (_, key) => Reflect.get(contents.get(document)!, key),
      });
      contents.set(document, textDocument(text, { uri, isDirty: uri.scheme === "untitled", ...extra }));
      documents.push(document);
      opened.fire(document);
      return document;
    },

    edit(document: vscode.TextDocument, text: string): void {
      const { uri, languageId } = document;
      contents.set(document, textDocument(text, { uri, languageId, isDirty: true }));
      changed.fire({ document, contentChanges: [], reason: undefined });
    },

    /** Fires the event before a save. The rest of the save is up to the test: formatting, then `save`. */
    beginSave(document: vscode.TextDocument, reason = vscode.TextDocumentSaveReason.Manual): void {
      saving.fire({
        document,
        reason,
        waitUntil: () => assert.fail("nothing may hold a save up"),
      });
    },

    /** Marks the document as saved. The test writes the file itself. */
    save(document: vscode.TextDocument): void {
      const { uri, languageId } = document;
      contents.set(document, textDocument(document.getText(), { uri, languageId, isDirty: false }));
      saved.fire(document);
    },

    close(document: vscode.TextDocument): void {
      documents.splice(documents.indexOf(document), 1);
      closed.fire(document);
    },

    configure(name: string, value: unknown): void {
      settings[name] = value;
      configured.fire({ affectsConfiguration: (section) => name === section || name.startsWith(`${section}.`) });
    },

    /** The document's findings now, as "line:start-end message". */
    problems: (document: vscode.TextDocument): string[] => (problems.get(document.uri.toString()) ?? []).map(describe),

    diagnostics: (document: vscode.TextDocument) => problems.get(document.uri.toString()) ?? [],

    /** Every warning message so far, with its buttons. */
    warnings,

    /** Makes the user press this button on each warning message from now on. */
    willPress(button: string): void {
      answer = Promise.resolve(button);
    },

    /** Leaves each warning message from now on open, without an answer. */
    willNotAnswer(): void {
      answer = new Promise(() => {});
    },

    /** The output log: its lines, each after the log's name, and whether it was brought to the front. */
    log,

    /** The commands the extension ran, each with its arguments. */
    executed,

    /** The tooltip of the warning in the status area, or undefined while there is none. */
    status: (): unknown => (status?.visible ? status.item.tooltip : undefined),

    /** What completion offers at the start of a document. */
    completions: (document: vscode.TextDocument) =>
      completions!.provideCompletionItems(document, document.positionAt(0), undefined!, undefined!),

    /** What the extension formats, as a language or a filter. */
    formats: () => formatter?.selector,

    /**
     * Formats a document as "Format Document" does: asks the extension for its
     * edits, applies them unless the request was cancelled, and returns them.
     */
    async format(
      document: vscode.TextDocument,
      { tabSize = 4, token = cancellation().token }: { tabSize?: number; token?: vscode.CancellationToken } = {},
    ): Promise<vscode.TextEdit[]> {
      const options = { tabSize, insertSpaces: true };
      const edits = (await formatter!.provider.provideDocumentFormattingEdits(document, options, token)) ?? [];
      if (edits.length > 0 && !token.isCancellationRequested) {
        assert.equal(edits.length, 1, "the stand-in applies only one edit");
        const { range, newText } = edits[0]!;
        const text = document.getText();
        const { uri, languageId } = document;
        const formatted =
          text.slice(0, document.offsetAt(range.start)) + newText + text.slice(document.offsetAt(range.end));
        contents.set(document, textDocument(formatted, { uri, languageId, isDirty: true }));
        changed.fire({ document, contentChanges: [], reason: undefined });
      }
      return edits;
    },

    clickStatus: () => commands.get(status!.item.command as string)!(),

    /** Waits until the document has these findings, each as "line severity check-name". */
    async shows(document: vscode.TextDocument, expected: string[]): Promise<void> {
      await eventually(() => assert.deepEqual((problems.get(document.uri.toString()) ?? []).map(brief), expected));
    },
  };
}

const severities = ["error", "warning", "information", "hint"];

function name(diagnostic: vscode.Diagnostic): unknown {
  return typeof diagnostic.code === "object" ? diagnostic.code.value : diagnostic.code;
}

function brief(diagnostic: vscode.Diagnostic): string {
  return `${diagnostic.range.start.line + 1} ${severities[diagnostic.severity]} ${name(diagnostic)}`;
}

function describe(diagnostic: vscode.Diagnostic): string {
  const { start, end } = diagnostic.range;
  return `${start.line + 1}:${start.character}-${end.character} ${diagnostic.message}`;
}
