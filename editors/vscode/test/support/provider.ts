import * as assert from "node:assert/strict";
import type * as vscode from "vscode";
import { extensionContext, useVscode } from "./vscode";

/**
 * Starts a feature that registers one language provider, and returns what it
 * registers: for which files, the provider, and the characters that ask it.
 */
export function registeredProvider<Provider>(
  method: "registerCompletionItemProvider" | "registerSignatureHelpProvider",
  start: (context: vscode.ExtensionContext) => void,
): { selector: unknown; provider: Provider; triggers: unknown[] } {
  const registered: { selector: unknown; provider: Provider; triggers: unknown[] }[] = [];
  const registration = { dispose() {} };
  useVscode({
    languages: {
      [method]: (selector: unknown, provider: Provider, ...triggers: unknown[]) => {
        registered.push({ selector, provider, triggers });
        return registration;
      },
    },
  });
  const context = extensionContext();
  start(context);
  assert.deepEqual(context.subscriptions, [registration]);
  assert.equal(registered.length, 1);
  return registered[0]!;
}
