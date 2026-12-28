import * as vscode from "vscode";

/**
 * How closely the steps of one save follow each other, in milliseconds. VS
 * Code gives the listeners of the event before a save 1.75 seconds.
 */
const stepLimit = 2000;

/** The save that seems to have asked for a formatting. */
export interface PresumedSave {
  /**
   * Calls back unless this save completes soon. If it does not, "Format
   * Document" may have asked for the formatting after the save had stopped.
   */
  unlessCompleted(callback: () => void): void;
}

/** A presumed save that has not completed yet. */
interface Unfinished {
  /** Whether its time is up, or another save began, whose end would look the same. */
  stopped: boolean;
  callback?: () => void;
  timer?: NodeJS.Timeout;
}

/**
 * Tells a formatting that a save asked for from "Format Document", which VS
 * Code itself does not. The event before a save normally comes right before
 * its formatting, but it can also come right after, and a save can stop at any
 * step. Whatever is not clearly part of a save counts as asked for by hand.
 */
export function watchSaves(context: vscode.ExtensionContext) {
  /** When a save began that has not formatted its document yet. */
  const begun = new WeakMap<vscode.TextDocument, number>();
  /** When a formatting ended that no event before a save had announced. */
  const unannouncedEnd = new WeakMap<vscode.TextDocument, number>();
  const isRecent = (time: number | undefined) => time !== undefined && Date.now() - time <= stepLimit;

  const unfinished = new Map<vscode.TextDocument, Unfinished>();
  const stop = (document: vscode.TextDocument) => {
    const save = unfinished.get(document);
    if (save) {
      unfinished.delete(document);
      clearTimeout(save.timer);
      save.stopped = true;
      save.callback?.();
    }
  };
  const complete = (document: vscode.TextDocument) => {
    const save = unfinished.get(document);
    // A save does not complete before its formatting: until then, this is another one.
    if (save?.callback) {
      unfinished.delete(document);
      clearTimeout(save.timer);
    }
  };

  context.subscriptions.push(
    vscode.workspace.onWillSaveTextDocument(({ document, reason }) => {
      stop(document); // the end of this save must not pass for the end of an earlier one
      // VS Code does not format when it saves after a delay. And right after a
      // formatting this may be the late event of the same save: taking it for
      // the start of one would hide the next failure by hand.
      if (reason !== vscode.TextDocumentSaveReason.AfterDelay && !isRecent(unannouncedEnd.get(document))) {
        begun.set(document, Date.now());
      }
    }),
    vscode.workspace.onDidSaveTextDocument((document) => {
      begun.delete(document);
      complete(document);
    }),
    { dispose: () => unfinished.forEach(({ timer }) => clearTimeout(timer)) },
  );

  return {
    /** Runs a formatting of the document, and gives it the save that seems to have asked for it, if any. */
    async during<T>(
      document: vscode.TextDocument,
      formatting: (save: PresumedSave | undefined) => Promise<T>,
    ): Promise<T> {
      const announced = isRecent(begun.get(document));
      begun.delete(document);
      if (!announced) {
        try {
          return await formatting(undefined);
        } finally {
          unannouncedEnd.set(document, Date.now());
        }
      }

      const save: Unfinished = { stopped: false };
      unfinished.set(document, save);
      try {
        return await formatting({
          unlessCompleted(callback) {
            if (save.stopped) {
              callback();
              return;
            }
            save.callback = callback;
            save.timer = setTimeout(() => stop(document), stepLimit);
          },
        });
      } finally {
        if (!save.callback && !save.stopped) {
          unfinished.delete(document); // nothing asks how it ends
        }
      }
    },
  };
}
