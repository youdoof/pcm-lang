import * as vscode from "vscode";

/**
 * How closely the steps of one save follow each other, in milliseconds. VS
 * Code gives the listeners of the event before a save 1.75 seconds.
 */
const stepLimit = 2000;

/**
 * Tells a formatting that a save asked for from "Format Document", which VS
 * Code itself does not. The event before a save normally comes right before
 * its formatting, but it can also come right after, and a save can stop at any
 * step. Whatever is not clearly part of a save counts as asked for by hand.
 */
export function watchSaves(context: vscode.ExtensionContext) {
  /** When a save began that has not formatted its document yet. */
  const begun = new WeakMap<vscode.TextDocument, number>();
  /** When a formatting ended that did not look like part of a save. */
  const formatted = new WeakMap<vscode.TextDocument, number>();
  const isRecent = (time: number | undefined) => time !== undefined && Date.now() - time <= stepLimit;

  context.subscriptions.push(
    vscode.workspace.onWillSaveTextDocument(({ document, reason }) => {
      // VS Code does not format when it saves after a delay. And right after a
      // formatting this may be the late event of the same save: taking it for
      // the start of one would hide the next failure by hand.
      if (reason !== vscode.TextDocumentSaveReason.AfterDelay && !isRecent(formatted.get(document))) {
        begun.set(document, Date.now());
      }
    }),
    vscode.workspace.onDidSaveTextDocument((document) => begun.delete(document)),
  );

  return {
    /** Runs a formatting of the document, and tells it whether a save asked for it. */
    async during<T>(document: vscode.TextDocument, formatting: (onSave: boolean) => Promise<T>): Promise<T> {
      const onSave = isRecent(begun.get(document));
      begun.delete(document);
      try {
        return await formatting(onSave);
      } finally {
        if (!onSave) {
          formatted.set(document, Date.now());
        }
      }
    },
  };
}
