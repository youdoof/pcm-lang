import { readdirSync, readFileSync } from "node:fs";
import * as path from "node:path";
import { repoDir } from "./paths";

/** One line of a .tokens file; tools/highlight/README.md describes them. */
export interface Token {
  line: number;
  column: number;
  text: string;
  class: string;
  optional: boolean;
}

export interface Sample {
  name: string;
  lines: string[];
  tokens: Token[];
}

/** A place where the grammar cannot follow a sample's list, and what it gives there. */
export interface Shortfall {
  sample: string;
  line: number;
  column: number;
  got: string;
}

/** Reads every shared highlighting sample. Go tests check the files' form. */
export function readSamples(): Sample[] {
  const folder = path.join(repoDir, "tools/highlight/samples");
  return readdirSync(folder)
    .filter((file) => file.endsWith(".pcm"))
    .map((file) => {
      const name = path.basename(file, ".pcm");
      const text = readFileSync(path.join(folder, file), "utf8");
      const list = readFileSync(path.join(folder, `${name}.tokens`), "utf8");
      return { name, lines: text.split("\r\n").slice(0, -1), tokens: parseTokens(list) };
    });
}

export function parseTokens(list: string): Token[] {
  return list
    .split("\n")
    .filter((row) => row !== "" && !row.startsWith("#"))
    .map((row) => {
      const [line, column, text, className, optional] = row.split("\t");
      return {
        line: Number(line),
        column: Number(column),
        text: text!,
        class: className!,
        optional: optional === "optional",
      };
    });
}

/**
 * Compares the class of each character with the sample's list and returns the
 * differences, one message each. `classes` holds one class per character of
 * each line. White space that no token covers may have any class. A listed
 * shortfall passes, and one that no longer happens is a difference too.
 */
export function compareClasses(sample: Sample, classes: string[][], shortfalls: Shortfall[]): string[] {
  const expected = sample.lines.map((line) => Array.from(line, () => ["plain"]));
  for (const token of sample.tokens) {
    const want = token.optional ? [token.class, "parameter"] : [token.class];
    expected[token.line - 1]!.fill(want, token.column - 1, token.column - 1 + token.text.length);
  }
  const open = shortfalls.filter((shortfall) => shortfall.sample === sample.name);
  const differences: string[] = [];
  sample.lines.forEach((text, i) => {
    Array.from(text).forEach((character, j) => {
      const want = expected[i]![j]!;
      const got = classes[i]?.[j] ?? "no class";
      if (want.includes(got) || (want[0] === "plain" && /\s/.test(character))) {
        return;
      }
      const at = open.findIndex((s) => s.line === i + 1 && s.column === j + 1 && s.got === got);
      if (at >= 0) {
        open.splice(at, 1);
        return;
      }
      differences.push(
        `${sample.name}:${i + 1}:${j + 1}: ${JSON.stringify(character)} is ${got}, want ${want.join(" or ")}`,
      );
    });
  });
  for (const s of open) {
    differences.push(`${sample.name}:${s.line}:${s.column}: the listed shortfall to ${s.got} no longer happens`);
  }
  return differences;
}
