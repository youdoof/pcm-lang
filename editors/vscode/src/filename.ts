import type { Uri } from "vscode";

/** The last part of a document's address, which messages call it by. */
export function fileName(uri: Uri): string {
  return uri.path.split("/").at(-1)!;
}
