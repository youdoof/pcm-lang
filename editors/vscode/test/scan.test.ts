import * as assert from "node:assert/strict";
import { test } from "node:test";
import { parameterNames, scanLine } from "../src/scan";
import { readSamples } from "./support/samples";

/** Returns the kind and text of each token of a line. */
function scanned(line: string): string[] {
  return scanLine(line).map((token) => `${token.kind} ${token.text}`);
}

const lines: [name: string, line: string, want: string[]][] = [
  [
    "commas and brackets in a string are the string's",
    'f("a,(b", c)',
    ["name f", "symbol (", 'string "a,(b"', "symbol ,", "name c", "symbol )"],
  ],
  ["a doubled quote stays in the string", '"a""b" c', ['string "a""b"', "name c"]],
  ["a string left open runs to the line end", 'f("a, 1)', ["name f", "symbol (", 'string "a, 1)']],
  ["a comment starts even inside a string", '"a//b" + 1', ['string "a', 'comment //b" + 1']],
  ["a number keeps its dot, also at the end", "2.5+3.", ["number 2.5", "symbol +", "number 3."]],
  ["a name that starts with a digit is no name", "5KM.x", ["number 5KM.x"]],
  ["a letter outside ASCII belongs to the name", "fürØ.x", ["name fürØ", "symbol .", "name x"]],
];

for (const [name, line, want] of lines) {
  test(`the scan: ${name}`, () => {
    assert.deepEqual(scanned(line), want);
  });
}

test("a token knows its place", () => {
  assert.deepEqual(scanLine(" ab(")[0], { kind: "name", text: "ab", start: 1, end: 3 });
});

for (const sample of readSamples()) {
  test(`the scan finds the strings and comments of the sample ${sample.name}`, () => {
    const got = sample.lines.flatMap((line, i) =>
      scanLine(line)
        .filter(({ kind }) => kind === "string" || kind === "comment")
        .map((token) => `${i + 1}:${token.start + 1} ${token.kind} ${token.text}`),
    );
    const want = sample.tokens
      .filter((token) => token.class === "string" || token.class === "comment")
      .map((token) => `${token.line}:${token.column} ${token.class} ${token.text}`);
    assert.deepEqual(got, want);
  });
}

const names: [name: string, lines: string[], want: string[]][] = [
  ["each name once, in the order of the file", ["b = a", "a = b + c"], ["b", "a", "c"]],
  ["none from comments and strings", ['a = "b" // c', "// d"], ["a"]],
  ["no words, no attributes", ["if a.b and true then", "endif"], ["a"]],
  ["no calls", ["a = sin(b) + own(c) + abs (d)"], ["a", "b", "c", "d"]],
  ["a function's name used as a parameter", ["sin = 1"], ["sin"]],
  ["no jump labels", ["goto done", "done: // here", "a = 1"], ["a"]],
  ["a line that only looks like a label", ["i=5:", "a: b"], ["i", "a", "b"]],
  ["array names and their indexes", ["bore[i, j] = 1"], ["bore", "i", "j"]],
];

for (const [name, text, want] of names) {
  test(`parameter names: ${name}`, () => {
    assert.deepEqual(parameterNames(text), want);
  });
}
