import * as assert from "node:assert/strict";
import { test } from "node:test";
import { compareClasses, parseTokens, readSamples, type Sample } from "./support/samples";

const sample: Sample = {
  name: "s",
  lines: ["ab: c"],
  tokens: parseTokens("# a comment\n1\t1\tab\tjump-label\toptional\n1\t5\tc\tnumber\n"),
};

const label = ["jump-label", "jump-label", "plain", "plain", "number"];

test("the shared samples are read", () => {
  assert.ok(readSamples().length >= 13);
});

test("the classes of the list pass", () => {
  assert.deepEqual(compareClasses(sample, [label], []), []);
});

test("an optional label passes as a parameter", () => {
  assert.deepEqual(compareClasses(sample, [["parameter", "parameter", "plain", "plain", "number"]], []), []);
});

test("white space may have any class", () => {
  assert.deepEqual(compareClasses(sample, [["jump-label", "jump-label", "plain", "number", "number"]], []), []);
});

const wrong = [["jump-label", "jump-label", "operator", "plain", "plain"]];
const colon = 's:1:3: ":" is operator, want plain';
const c = 's:1:5: "c" is plain, want number';

test("every other difference fails", () => {
  assert.deepEqual(compareClasses(sample, wrong, []), [colon, c]);
});

test("a listed shortfall passes, and only that one", () => {
  assert.deepEqual(compareClasses(sample, wrong, [{ sample: "s", line: 1, column: 3, got: "operator" }]), [c]);
});

test("a listed shortfall that no longer happens fails", () => {
  const shortfall = { sample: "s", line: 1, column: 3, got: "operator" };
  assert.deepEqual(compareClasses(sample, [label], [shortfall]), [
    "s:1:3: the listed shortfall to operator no longer happens",
  ]);
});
