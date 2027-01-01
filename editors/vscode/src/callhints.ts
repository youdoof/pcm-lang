import * as vscode from "vscode";
import { reserved, scanLine, type Token } from "./scan";
import { describeValue, vocabulary, type BuiltInFunction } from "./vocabulary";

/** Shows the call forms of the functions while the cursor is inside the brackets of a call. */
export function showCallHints(
  context: vscode.ExtensionContext,
  { functions, undocumented }: Pick<typeof vocabulary, "functions" | "undocumented"> = vocabulary,
): void {
  const unofficial = undocumented.map((builtIn) => ({
    ...builtIn,
    description: `Not in the manual. ${builtIn.description}`,
  }));
  const byName = new Map([...functions, ...unofficial].map((builtIn) => [builtIn.name, builtIn]));
  const provideSignatureHelp: vscode.SignatureHelpProvider["provideSignatureHelp"] = (...request) =>
    hintAt(byName, ...request);
  context.subscriptions.push(vscode.languages.registerSignatureHelpProvider("pcm", { provideSignatureHelp }, "(", ","));
}

function hintAt(
  functions: ReadonlyMap<string, BuiltInFunction>,
  document: vscode.TextDocument,
  position: vscode.Position,
  _token: vscode.CancellationToken,
  context: vscode.SignatureHelpContext,
): vscode.SignatureHelp | undefined {
  const call = callAround(scanLine(document.lineAt(position.line).text), position.character);
  const builtIn = call && functions.get(call.name);
  if (!builtIn) {
    return undefined;
  }
  const forms = builtIn.calls.map((form) => readForm(form, builtIn));
  const filled = forms.map((form) => filledParameters(form, call.count));
  const { description, warning } = builtIn;
  const about = warning ? `${description}\n\n**Warning:** ${warning}` : description;

  const help = new vscode.SignatureHelp();
  help.signatures = forms.map(({ label, parameters }, i) => {
    const signature = new vscode.SignatureInformation(label, new vscode.MarkdownString(about));
    signature.parameters = parameters.map(({ name, start, end }) => {
      const argument = builtIn.arguments?.find((argument) => argument.name === name);
      return new vscode.ParameterInformation(
        [start, end],
        argument && new vscode.MarkdownString(describeValue(argument)),
      );
    });
    // An argument the form has no place for is past its last parameter, so none is bold.
    signature.activeParameter = filled[i]![call.current] ?? parameters.length;
    return signature;
  });

  // The user can pick another form with the arrow keys. It stays while it fits.
  const shown = context.activeSignatureHelp;
  const picked = shown?.signatures[shown.activeSignature]?.label;
  const fits = forms.filter((_, i) => filled[i]!.length === call.count);
  const longest = forms.reduce((a, b) => (b.parameters.length > a.parameters.length ? b : a));
  help.activeSignature = forms.indexOf(fits.find((form) => form.label === picked) ?? fits[0] ?? longest);
  return help;
}

/** A call form. */
interface Form {
  label: string;
  /** The parameters, with their places in the label. */
  parameters: { name: string; start: number; end: number; optional: boolean }[];
  /** How many of the last parameters repeat, together. */
  repeated: number;
}

/** Reads the notation that CONTRIBUTING.md explains. */
function readForm(label: string, { name, repeats = 1 }: BuiltInFunction): Form {
  const first = name.length + 1;
  const parts = Array.from(label.slice(first, label.indexOf(")")).matchAll(/[^, ]+/g), (match) => ({
    text: match[0],
    start: first + match.index,
    end: first + match.index + match[0].length,
  }));
  const parameters = parts
    .filter((part) => part.text !== "...")
    .map(({ text, start, end }) => ({
      name: text.replace(/[[\]]/g, ""),
      start,
      end,
      optional: text.startsWith("["),
    }));
  return { label, parameters, repeated: parts.at(-1)?.text === "..." ? repeats : 0 };
}

/**
 * Returns the parameter that each of `count` arguments fills, by its index.
 * It is shorter than `count` when the form has no place for them all. A left-out
 * argument leaves out its comma too, so what the required parameters do not
 * need goes to the optional ones, from the left.
 */
function filledParameters({ parameters, repeated }: Form, count: number): number[] {
  const places = parameters.map((_, i) => i);
  while (repeated > 0 && places.length < count) {
    places.push(...places.slice(-repeated));
  }
  let spare = count - places.filter((i) => !parameters[i]!.optional).length;
  return places.filter((i) => !parameters[i]!.optional || spare-- > 0).slice(0, count);
}

/** A pair of brackets in a line. */
interface Brackets {
  open: Token;
  /** The name of the function when they hold the arguments of a call. */
  name: string | undefined;
  commas: Token[];
  /** Where the closing bracket is; after everything while there is none. */
  close: number;
}

/** The call around a place in a line. */
interface Call {
  name: string;
  /** How many arguments it has, an empty one included, and which of them the place is in, from 0. */
  count: number;
  current: number;
}

/** Returns the innermost call whose brackets hold the place in the line. */
function callAround(tokens: Token[], character: number): Call | undefined {
  const all: Brackets[] = [];
  const open: Brackets[] = [];
  tokens.forEach((token, i) => {
    if (token.text === "(" || token.text === "[") {
      const before = tokens[i - 1];
      const attribute = tokens[i - 2]?.text === ".";
      const called = token.text === "(" && before?.kind === "name" && !reserved.has(before.text) && !attribute;
      const brackets = { open: token, name: called ? before.text : undefined, commas: [], close: Infinity };
      all.push(brackets);
      open.push(brackets);
    } else if (token.text === ")" || token.text === "]") {
      // A bracket left open inside the pair ends with it.
      const pair = open.findLastIndex((brackets) => brackets.open.text === (token.text === ")" ? "(" : "["));
      if (pair >= 0) {
        open.splice(pair).forEach((brackets) => (brackets.close = token.start));
      }
    } else if (token.text === ",") {
      open.at(-1)?.commas.push(token);
    }
  });
  if (tokens.some((token) => token.kind === "comment" && token.start < character)) {
    return undefined;
  }
  const call = all.findLast((b) => b.name !== undefined && b.open.start < character && character <= b.close);
  return (
    call && {
      name: call.name!,
      count: call.commas.length + 1,
      current: call.commas.filter((comma) => comma.start < character).length,
    }
  );
}
