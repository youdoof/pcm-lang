import { type ExtensionContext, type LogOutputChannel, window } from "vscode";

const logs = new WeakMap<ExtensionContext, LogOutputChannel>();

/** The extension's one log, "PCM", which its features share. The first call creates it. */
export function sharedLog(context: ExtensionContext): LogOutputChannel {
  let log = logs.get(context);
  if (!log) {
    log = window.createOutputChannel("PCM", { log: true });
    logs.set(context, log);
    context.subscriptions.push(log);
  }
  return log;
}
