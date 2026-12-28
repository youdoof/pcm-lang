import type { ExtensionContext } from "vscode";
import { showCallHints } from "./callhints";
import { completeNames } from "./completion";
import { showFindings } from "./diagnostics";
import { warnAboutLostLetters } from "./encoding";
import { formatScripts } from "./formatting";

/** Starts one feature. It adds what it registers to the context's subscriptions. */
type Feature = (context: ExtensionContext) => void;

/** Each feature is a module of its own in this folder, listed here. */
const features: Feature[] = [completeNames, showCallHints, showFindings, formatScripts, warnAboutLostLetters];

export function activate(context: ExtensionContext): void {
  for (const start of features) {
    start(context);
  }
}
