import { vocabulary } from "./vocabulary";

/**
 * A piece of a line. A "number" is every run that starts with a digit, so also
 * 5KM or 1.2.3. A "symbol" is one character.
 */
export interface Token {
  kind: "comment" | "string" | "name" | "number" | "symbol";
  text: string;
  /** Where it starts in the line, and where the next character after it is. */
  start: number;
  end: number;
}

// The same rules as the grammar and the linter's lexer: a comment starts even
// inside quotes, a string left open runs to the line end, and every character
// outside ASCII belongs to a name.
const tokenPattern = new RegExp(
  [
    String.raw`(?<comment>//.*)`,
    String.raw`(?<string>"(?:[^"/]|""|/(?!/))*"?)`,
    String.raw`(?<name>[A-Za-z_\u0080-\uFFFF][0-9A-Za-z_\u0080-\uFFFF]*)`,
    String.raw`(?<number>[0-9][.0-9A-Za-z_\u0080-\uFFFF]*)`,
    String.raw`(?<symbol>[^ \t])`,
  ].join("|"),
  "g",
);

/** Cuts a line into its tokens, white space left out. No token crosses a line end. */
export function scanLine(line: string): Token[] {
  return Array.from(line.matchAll(tokenPattern), (match) => {
    const [kind] = Object.entries(match.groups!).find(([, text]) => text !== undefined)!;
    return { kind: kind as Token["kind"], text: match[0], start: match.index, end: match.index + match[0].length };
  });
}

/** The words that never name a parameter. */
export const reserved = new Set([...vocabulary.words, ...vocabulary.values].map((word) => word.name));

/**
 * Returns the parameter names of a script, each once. Statement words, called
 * functions, attributes and jump labels are none. The name that `except`
 * touches, the one being typed, counts only where it stands elsewhere too.
 */
export function parameterNames(lines: string[], except?: { line: number; character: number }): string[] {
  const names = new Set<string>();
  lines.forEach((line, number) => {
    const tokens = scanLine(line);
    tokens.forEach((token, i) => {
      const before = tokens[i - 1];
      const after = tokens[i + 1];
      const typed = number === except?.line && token.start <= except.character && except.character <= token.end;
      const attribute = before?.text === "." && before.end === token.start;
      const called = after?.text === "(";
      const label =
        before?.text === "goto" ||
        (i === 0 && after?.text === ":" && after.start === token.end && (tokens[2]?.kind ?? "comment") === "comment");
      if (token.kind === "name" && !reserved.has(token.text) && !typed && !attribute && !called && !label) {
        names.add(token.text);
      }
    });
  });
  return [...names];
}
