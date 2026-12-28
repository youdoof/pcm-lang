import { commands, type LogOutputChannel, window } from "vscode";
import type { Failure } from "./run";

/**
 * Writes to the log that something was not done, with all that is known about
 * why, and returns the message for the user.
 */
export function logFailure(log: LogOutputChannel, what: string, { reason, details }: Failure): string {
  const message = `${what} ${reason}`;
  log.error(details ? `${message}\n${details}` : message);
  return message;
}

/**
 * Shows a warning that offers the settings which match a search, and the log.
 * It resolves once the user answers or closes the warning, which can take
 * for ever, so nothing should wait for it.
 */
export async function warn(message: string, search: string, log: LogOutputChannel): Promise<void> {
  const settings = "Open settings";
  const details = "Show log";
  const pressed = await window.showWarningMessage(message, settings, details);
  if (pressed === settings) {
    await commands.executeCommand("workbench.action.openSettings", search);
  } else if (pressed === details) {
    log.show();
  }
}
