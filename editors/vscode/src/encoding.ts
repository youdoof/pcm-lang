import { type ExtensionContext, type TextDocument, window, workspace } from "vscode";
import { fileName } from "./filename";

/** Takes the place of each byte that VS Code could not read in a file's encoding. */
const unreadable = "\uFFFD";

/**
 * Warns when a PCM file opens with letters that VS Code could not read,
 * because any save writes them to disk that way. The encoding defaults in
 * package.json prevent most of these cases; VS Code guesses from the start of
 * a file only, so a long file can still open wrongly. The extension never
 * changes the file itself.
 */
export function warnAboutLostLetters(context: ExtensionContext): void {
  const check = (document: TextDocument) => {
    // Only a file on disk has an encoding to reopen with. A new file has none,
    // and the old side of a Git comparison cannot be saved.
    const isPcmFile = document.languageId === "pcm" && document.uri.scheme === "file";
    if (isPcmFile && document.getText().includes(unreadable)) {
      void window.showWarningMessage(
        `${fileName(document.uri)} has letters that could not be read, shown as ${unreadable}. ` +
          "Reopen it with Windows-1252 before saving, or these letters are lost: " +
          'run "Change File Encoding", then "Reopen with Encoding".',
      );
    }
  };
  context.subscriptions.push(workspace.onDidOpenTextDocument(check));
  workspace.textDocuments.forEach(check);
}
