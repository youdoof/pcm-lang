import * as vscode from "vscode";
import { fileName } from "./filename";
import { format, type Outcome } from "./formatter";
import { sharedLog } from "./log";
import { findProgram } from "./program";
import { type PresumedSave, watchSaves } from "./saves";
import { logFailure, warn } from "./warning";

/**
 * Formats whole PCM files with pcm-fmt, for "Format Document" and for VS
 * Code's own format on save. When that fails, the text stays as it is, a save
 * goes ahead, and a message says why: every time after "Format Document", once
 * per session on save. When the two cannot be told apart, the message shows.
 */
export function formatScripts(context: vscode.ExtensionContext): void {
  const log = sharedLog(context);
  const saves = watchSaves(context);
  let warnedOnSave = false;

  const formatScript = async (
    document: vscode.TextDocument,
    { tabSize }: vscode.FormattingOptions,
    token: vscode.CancellationToken,
    save: PresumedSave | undefined,
  ): Promise<vscode.TextEdit[]> => {
    const script = document.getText();
    const whole = new vscode.Range(document.positionAt(0), document.positionAt(script.length));
    const controller = new AbortController();
    const listener = token.onCancellationRequested(() => controller.abort());
    const outcome = await formatDocument(document, script, tabSize, context.extensionPath, controller.signal);
    listener.dispose();
    if (controller.signal.aborted) {
      return [];
    }

    const name = fileName(document.uri);
    if ("failure" in outcome) {
      const message = logFailure(log, `${name} was not formatted.`, outcome.failure);
      const show = () => void warn(message, "pcm.format", log); // a save must not wait for the answer
      if (save && warnedOnSave) {
        save.unlessCompleted(show);
      } else {
        warnedOnSave ||= save !== undefined;
        show();
      }
      return [];
    }
    if (outcome.notes) {
      log.info(outcome.notes.trimEnd().replace(/^-(?=:\d+: note: )/gm, () => name));
    }
    return outcome.formatted === script ? [] : [vscode.TextEdit.replace(whole, outcome.formatted)];
  };

  context.subscriptions.push(
    vscode.languages.registerDocumentFormattingEditProvider("pcm", {
      provideDocumentFormattingEdits: (document, options, token) =>
        saves.during(document, (save) => formatScript(document, options, token, save)),
    }),
  );
}

async function formatDocument(
  document: vscode.TextDocument,
  script: string,
  tabSize: number,
  extensionPath: string,
  signal: AbortSignal,
): Promise<Outcome> {
  const configured = vscode.workspace.getConfiguration("pcm.format", document).get("path");
  const found = findProgram("pcm-fmt", configured, extensionPath);
  return "failure" in found ? found : format(found.program, script, tabSize, signal);
}
