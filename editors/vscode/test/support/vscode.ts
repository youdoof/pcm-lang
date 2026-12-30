// A stand-in for the VS Code API, so the tests run in plain Node. It holds the
// value types and a document. Everything else comes from the test, through
// useVscode, and reading a part no test gave throws. The types of the real API
// check the code under test, not this file: take what a fake does from the
// comments in @types/vscode.
import { fileURLToPath, pathToFileURL } from "node:url";
import type * as vscode from "vscode";

type Api = typeof vscode;

/** The parts of the API a test gives: a namespace may be partial. */
export type Parts = { [Name in keyof Api]?: Partial<Api[Name]> };

class Position {
  constructor(
    readonly line: number,
    readonly character: number,
  ) {}
}

class Range {
  readonly start: Position;
  readonly end: Position;

  constructor(
    startLine: number | Position,
    startCharacter: number | Position,
    endLine?: number,
    endCharacter?: number,
  ) {
    this.start = startLine instanceof Position ? startLine : new Position(startLine, startCharacter as number);
    this.end = startCharacter instanceof Position ? startCharacter : new Position(endLine!, endCharacter!);
  }
}

class TextEdit {
  constructor(
    readonly range: Range,
    readonly newText: string,
  ) {}

  static replace(range: Range, newText: string): TextEdit {
    return new TextEdit(range, newText);
  }
}

/** Holds the address as text, which is enough for files and web links. */
class Uri {
  readonly scheme: string;

  private constructor(private readonly address: string) {
    this.scheme = address.slice(0, address.indexOf(":"));
  }

  static parse(address: string): Uri {
    return new Uri(address);
  }

  static file(path: string): Uri {
    return new Uri(pathToFileURL(path).href);
  }

  get fsPath(): string {
    return fileURLToPath(this.address);
  }

  get path(): string {
    return decodeURIComponent(new URL(this.address).pathname);
  }

  toString(): string {
    return this.address;
  }
}

enum DiagnosticSeverity {
  Error,
  Warning,
  Information,
  Hint,
}

class Diagnostic {
  source?: string;
  code?: vscode.Diagnostic["code"];

  constructor(
    readonly range: Range,
    readonly message: string,
    readonly severity: DiagnosticSeverity = DiagnosticSeverity.Error,
  ) {}
}

class MarkdownString {
  constructor(readonly value = "") {}
}

class SnippetString {
  constructor(readonly value = "") {}
}

class CompletionItem {
  constructor(
    readonly label: string | vscode.CompletionItemLabel,
    readonly kind?: vscode.CompletionItemKind,
  ) {}
}

class ParameterInformation {
  constructor(
    readonly label: string | [number, number],
    readonly documentation?: string | MarkdownString,
  ) {}
}

class SignatureInformation {
  parameters: ParameterInformation[] = [];
  constructor(
    readonly label: string,
    readonly documentation?: string | MarkdownString,
  ) {}
}

class SignatureHelp {
  signatures: SignatureInformation[] = [];
  activeSignature = 0;
  activeParameter = 0;
}

// The numbers of the real enum; only the kinds the extension uses.
const CompletionItemKind = { Function: 2, Variable: 5, Property: 9, Value: 11, Keyword: 13 };

enum StatusBarAlignment {
  Left = 1,
  Right,
}

enum TextDocumentSaveReason {
  Manual = 1,
  AfterDelay,
  FocusOut,
}

class ThemeColor {
  constructor(readonly id: string) {}
}

const valueTypes: Record<string, unknown> = {
  Position,
  Range,
  TextEdit,
  Uri,
  DiagnosticSeverity,
  Diagnostic,
  MarkdownString,
  SnippetString,
  CompletionItem,
  CompletionItemKind,
  ParameterInformation,
  SignatureInformation,
  SignatureHelp,
  StatusBarAlignment,
  TextDocumentSaveReason,
  ThemeColor,
};

let given: Record<string, unknown> = {};

/** Sets the parts of the API the code under test sees, replacing the last ones. */
export function useVscode(parts: Parts): void {
  given = {};
  for (const [name, part] of Object.entries(parts)) {
    given[name] = typeof part === "object" && part !== null ? strict(part, `vscode.${name}`) : part;
  }
}

/** Wraps an object so that reading a member it lacks throws an error that names it. */
function strict(target: object, name: string): object {
  return new Proxy(target, {
    get(object, key, receiver) {
      if (typeof key === "string" && !(key in object)) {
        throw new Error(`the stand-in has no ${name}.${key}: give it to useVscode`);
      }
      return Reflect.get(object, key, receiver);
    },
  });
}

/** The module itself. It looks each part up when it is read, so useVscode also works after an import. */
export const api: object = new Proxy(
  {},
  {
    get(_, key) {
      if (key === "__esModule") {
        return true; // so that a compiled `import * as` uses this object, not a copy
      }
      if (typeof key === "symbol") {
        return undefined;
      }
      if (key in given) {
        return given[key];
      }
      if (key in valueTypes) {
        return valueTypes[key];
      }
      throw new Error(`the stand-in has no vscode.${key}: give it to useVscode`);
    },
  },
);

/** A context for activate and for features: its subscriptions and what `extra` adds. */
export function extensionContext(extra: Partial<vscode.ExtensionContext> = {}): vscode.ExtensionContext {
  return strict({ subscriptions: [], ...extra }, "ExtensionContext") as vscode.ExtensionContext;
}

/** An open document with the given text. `extra` replaces or adds members, such as `uri`. */
export function textDocument(text: string, extra: Partial<vscode.TextDocument> = {}): vscode.TextDocument {
  const lines = text.split(/\r\n|\n/);
  const starts: number[] = [0];
  for (const end of text.matchAll(/\n/g)) {
    starts.push(end.index + 1);
  }
  const offsetAt = (position: vscode.Position) => starts[position.line]! + position.character;
  const document = {
    languageId: "pcm",
    lineCount: lines.length,
    lineAt: (line: number | vscode.Position) => {
      const number = typeof line === "number" ? line : line.line;
      return strict({ lineNumber: number, text: lines[number]! }, "TextLine") as vscode.TextLine;
    },
    getText: (range?: vscode.Range) => (range ? text.slice(offsetAt(range.start), offsetAt(range.end)) : text),
    offsetAt,
    positionAt: (offset: number) => {
      const line = starts.findLastIndex((start) => start <= offset);
      return new Position(line, offset - starts[line]!) as vscode.Position;
    },
    ...extra,
  };
  return strict(document, "TextDocument") as vscode.TextDocument;
}
