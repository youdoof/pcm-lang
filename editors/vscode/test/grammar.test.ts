import * as assert from "node:assert/strict";
import { test } from "node:test";
import { compareClasses, readSamples, type Shortfall } from "./support/samples";
import { classesOf } from "./support/tokenize";

/** The places where the grammar cannot follow the shared samples. */
const shortfalls: Shortfall[] = [];

for (const sample of readSamples()) {
  test(`the grammar follows the sample ${sample.name}`, async () => {
    assert.deepEqual(compareClasses(sample, await classesOf(sample.lines), shortfalls), []);
  });
}

/** Returns the text and class of each stretch of one class in a line, plain text left out. */
async function coloured(line: string): Promise<string[]> {
  const [classes] = await classesOf([line]);
  const runs: { text: string; class: string }[] = [];
  classes!.forEach((name, i) => {
    const last = runs.at(-1);
    if (last?.class === name) {
      last.text += line[i];
    } else {
      runs.push({ text: line[i]!, class: name });
    }
  });
  return runs.filter((run) => run.class !== "plain").map((run) => `${run.text} ${run.class}`);
}

// Rules the shared samples leave to each highlighter.
const lines: [name: string, line: string, want: string[]][] = [
  ["a letter outside ASCII belongs to the name", "fürØ = forØ", ["fürØ parameter", "= operator", "forØ parameter"]],
  ["an indented label with a comment", "  packDone: // ok", ["packDone jump-label", "// ok comment"]],
  ["a keyword is no label", "else:", ["else condition-keyword"]],
  ["a keyword after goto is no label", "goto next", ["goto condition-keyword", "next loop-keyword"]],
  ["goto inside a longer name", "gotoEnd = 1", ["gotoEnd parameter", "= operator", "1 number"]],
  ["a number with two dots is plain", "a = 1.2.3", ["a parameter", "= operator"]],
  ["an unclosed string that ends in a doubled quote", 'a = "b""', ["a parameter", "= operator", '"b"" string']],
];

for (const [name, line, want] of lines) {
  test(`the grammar: ${name}`, async () => {
    assert.deepEqual(await coloured(line), want);
  });
}

test("a string left open does not reach the next line", async () => {
  const classes = await classesOf(['a = "open', "b"]);
  assert.deepEqual(classes[1], ["parameter"]);
});
