import * as vscode from "vscode";
import { parameterNames, scanLine } from "./scan";
import { type Attribute, type BuiltInFunction, describeValue, vocabulary, type Word } from "./vocabulary";

/**
 * Offers the vocabulary and the parameter names of the open file.
 * No item sets a sortText: its label sorts it above VS Code's entry for a
 * snippet of the same name, which sorts as "z-" and the prefix.
 */
export function completeNames(context: vscode.ExtensionContext): void {
  context.subscriptions.push(vscode.languages.registerCompletionItemProvider("pcm", { provideCompletionItems }, "."));
}

function provideCompletionItems(document: vscode.TextDocument, position: vscode.Position): vscode.CompletionItem[] {
  const line = document.lineAt(position.line).text;
  const tokens = scanLine(line);
  const touched = tokens.findIndex((token) => token.start < position.character && position.character <= token.end);
  const token = tokens[touched];
  if (token?.kind === "comment" || token?.kind === "string" || token?.kind === "number") {
    return [];
  }

  // The dot right before the cursor, or right before the name it touches.
  const dot = token?.kind === "name" ? touched - 1 : touched;
  if (tokens[dot]?.text === "." && (dot === touched || tokens[dot]?.end === token?.start)) {
    const owner = tokens[dot - 1];
    const hasAttributes = owner?.kind === "name" || owner?.text === ")" || owner?.text === "]";
    return hasAttributes ? vocabulary.attributes.map(attributeItem) : [];
  }

  const wordEnd = token?.kind === "name" ? token.end : position.character;
  const hasBrackets = line[wordEnd] === "(";
  const lines = document.getText().split(/\r\n|\n/);
  return [
    ...vocabulary.words.map((word) => wordItem(word, vscode.CompletionItemKind.Keyword)),
    ...vocabulary.values.map((value) => wordItem(value, vscode.CompletionItemKind.Value)),
    ...vocabulary.functions.map((builtIn) => functionItem(builtIn, hasBrackets)),
    ...parameterNames(lines, position).map(
      (name) => new vscode.CompletionItem(name, vscode.CompletionItemKind.Variable),
    ),
  ];
}

function wordItem(word: Word, kind: vscode.CompletionItemKind): vscode.CompletionItem {
  const item = new vscode.CompletionItem(word.name, kind);
  item.documentation = new vscode.MarkdownString(word.descriptions.join("\n\n"));
  return item;
}

export function functionItem(builtIn: BuiltInFunction, hasBrackets: boolean): vscode.CompletionItem {
  const { name, calls, description, warning, returns } = builtIn;
  const item = new vscode.CompletionItem(name, vscode.CompletionItemKind.Function);
  item.detail = calls.join(" or ");
  const facts = [description];
  if (warning) {
    facts.push(`**Warning:** ${warning}`);
  }
  if (returns) {
    facts.push(`**Returns:** ${describeValue(returns)}`);
  }
  item.documentation = new vscode.MarkdownString(facts.join("\n\n"));
  if (!hasBrackets) {
    const takesNone = calls.every((call) => call.startsWith(`${name}()`));
    item.insertText = takesNone ? `${name}()` : new vscode.SnippetString(`${name}($0)`);
    if (!takesNone) {
      // An inserted bracket asks for nothing by itself, unlike a typed one.
      item.command = { command: "editor.action.triggerParameterHints", title: "Show the call hint" };
    }
  }
  return item;
}

export function attributeItem({ name, uses }: Attribute): vscode.CompletionItem {
  const owners = [...new Set(uses.flatMap((use) => use.values ?? use.functions))];
  const item = new vscode.CompletionItem(
    { label: name, description: owners.join(", ") },
    vscode.CompletionItemKind.Property,
  );
  const meanings = uses.map(({ functions, values, description }) => {
    const owner = values ? `Not in the manual. ${values}` : functions.map((name) => `\`${name}\``).join(", ");
    return `${owner}: ${description}`;
  });
  item.documentation = new vscode.MarkdownString(meanings.join("\n\n"));
  return item;
}
