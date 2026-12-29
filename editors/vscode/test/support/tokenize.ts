import { readFileSync } from "node:fs";
import * as path from "node:path";
import * as oniguruma from "vscode-oniguruma";
import * as textmate from "vscode-textmate";
import { manifest } from "./manifest";
import { extensionDir } from "./paths";

/** The scopes the grammar gives each token class, below the root scope. */
const classOfScopes = new Map([
  ["", "plain"],
  ["comment.line.double-slash.pcm", "comment"],
  ["string.quoted.double.pcm", "string"],
  ["constant.numeric.pcm", "number"],
  ["keyword.control.loop.pcm", "loop-keyword"],
  ["keyword.control.conditional.pcm", "condition-keyword"],
  ["keyword.operator.wordlike.pcm", "word-operator"],
  ["keyword.operator.pcm", "operator"],
  ["constant.language.pcm", "built-in-value"],
  ["support.function.pcm", "built-in-function"],
  // A theme that styles deprecated names marks these; any other gives them
  // its function colour.
  ["support.function.undocumented.pcm invalid.deprecated.pcm", "undocumented-function"],
  ["variable.other.property.pcm", "attribute"],
  ["variable.other.readwrite.pcm", "parameter"],
  ["entity.name.label.pcm", "jump-label"],
]);

/** Loads the grammar the manifest gives the PCM language, on VS Code's own tokenizer. */
async function loadGrammar(): Promise<textmate.IGrammar> {
  const wasm = readFileSync(require.resolve("vscode-oniguruma/release/onig.wasm"));
  await oniguruma.loadWASM(wasm);
  const { path: file, scopeName } = manifest.contributes.grammars[0];
  const registry = new textmate.Registry({
    onigLib: Promise.resolve({
      createOnigScanner: (patterns) => new oniguruma.OnigScanner(patterns),
      createOnigString: (text) => new oniguruma.OnigString(text),
    }),
    loadGrammar: async () => textmate.parseRawGrammar(readFileSync(path.join(extensionDir, file), "utf8"), file),
  });
  const grammar = await registry.loadGrammar(scopeName);
  if (!grammar) {
    throw new Error(`no grammar ${scopeName}`);
  }
  return grammar;
}

let grammar: Promise<textmate.IGrammar> | undefined;

/** Returns the token class the grammar gives each character of each line. */
export async function classesOf(lines: string[]): Promise<string[][]> {
  grammar ??= loadGrammar();
  const pcm = await grammar;
  let state = textmate.INITIAL;
  return lines.map((line) => {
    const result = pcm.tokenizeLine(line, state);
    state = result.ruleStack;
    const classes: string[] = [];
    for (const token of result.tokens) {
      const scopes = token.scopes.slice(1).join(" ");
      const name = classOfScopes.get(scopes) ?? `unknown scopes "${scopes}"`;
      classes.push(
        ...line
          .slice(token.startIndex, token.endIndex)
          .split("")
          .map(() => name),
      );
    }
    return classes;
  });
}
