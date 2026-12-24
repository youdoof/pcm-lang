import * as vscode from "vscode";
import { fileName } from "./filename";
import type { Failure } from "./linter";

const showLog = "pcm.lint.showLog";

/**
 * Tells the user which open files pcm-lint could not check, so that a file
 * without findings is not taken for a clean one: one message per session, a
 * warning in the status bar while such a file is open, and a log.
 */
export function reportFailures(context: vscode.ExtensionContext) {
  const log = vscode.window.createOutputChannel("PCM", { log: true });
  const status = vscode.window.createStatusBarItem("pcm.lint", vscode.StatusBarAlignment.Right);
  status.name = "pcm-lint";
  status.text = "$(warning) pcm-lint";
  status.backgroundColor = new vscode.ThemeColor("statusBarItem.warningBackground");
  status.command = showLog;
  context.subscriptions.push(
    log,
    status,
    vscode.commands.registerCommand(showLog, () => log.show()),
  );

  /** The message of each open file whose last run failed, the newest failure last. */
  const failed = new Map<vscode.TextDocument, string>();
  let warned = false;

  const updateStatus = () => {
    const newest = [...failed.values()].at(-1);
    status.tooltip = newest;
    if (newest) {
      status.show();
    } else {
      status.hide();
    }
  };
  const warnOnce = async (message: string) => {
    if (warned) {
      return;
    }
    warned = true;
    const settings = "Open settings";
    const details = "Show log";
    const pressed = await vscode.window.showWarningMessage(message, settings, details);
    if (pressed === settings) {
      await vscode.commands.executeCommand("workbench.action.openSettings", "pcm.lint");
    } else if (pressed === details) {
      log.show();
    }
  };

  return {
    add(document: vscode.TextDocument, { reason, details }: Failure): void {
      const message = `${fileName(document.uri)} was not checked. ${reason}`;
      log.error(details ? `${message}\n${details}` : message);
      failed.delete(document);
      failed.set(document, message);
      updateStatus();
      void warnOnce(message);
    },

    /** Returns whether the document's last run had failed. */
    remove(document: vscode.TextDocument): boolean {
      const hadFailed = failed.delete(document);
      updateStatus();
      return hadFailed;
    },

    /** The open files whose last run failed. */
    documents: (): vscode.TextDocument[] => [...failed.keys()],
  };
}
