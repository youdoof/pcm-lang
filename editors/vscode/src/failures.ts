import * as vscode from "vscode";
import { fileName } from "./filename";
import { sharedLog } from "./log";
import type { Failure } from "./run";
import { logFailure, warn } from "./warning";

const showLog = "pcm.lint.showLog";

/**
 * Tells the user which open files pcm-lint could not check, so that a file
 * without findings is not taken for a clean one: one message per session, a
 * warning in the status bar while such a file is open, and a log.
 */
export function reportFailures(context: vscode.ExtensionContext) {
  const log = sharedLog(context);
  const status = vscode.window.createStatusBarItem("pcm.lint", vscode.StatusBarAlignment.Right);
  status.name = "pcm-lint";
  status.text = "$(warning) pcm-lint";
  status.backgroundColor = new vscode.ThemeColor("statusBarItem.warningBackground");
  status.command = showLog;
  context.subscriptions.push(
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

  return {
    add(document: vscode.TextDocument, failure: Failure): void {
      const message = logFailure(log, `${fileName(document.uri)} was not checked.`, failure);
      failed.delete(document);
      failed.set(document, message);
      updateStatus();
      if (!warned) {
        warned = true;
        void warn(message, "pcm.lint", log);
      }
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
