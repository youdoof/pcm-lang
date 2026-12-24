import * as assert from "node:assert/strict";
import { test } from "node:test";
import type * as vscode from "vscode";
import { completeNames } from "../src/completion";
import { extensionContext, textDocument, useVscode } from "./support/vscode";

/** Starts the feature and returns what it registers with VS Code. */
function register(): { selector: unknown; provider: vscode.CompletionItemProvider; triggers: string[] } {
  const registered: ReturnType<typeof register>[] = [];
  const registration = { dispose() {} };
  useVscode({
    languages: {
      registerCompletionItemProvider: (selector, provider, ...triggers) => {
        registered.push({ selector, provider, triggers });
        return registration;
      },
    },
  });
  const context = extensionContext();
  completeNames(context);
  assert.deepEqual(context.subscriptions, [registration]);
  assert.equal(registered.length, 1);
  return registered[0]!;
}

/** Returns what is offered at the | in the text. */
function offered(text: string): vscode.CompletionItem[] {
  const offset = text.indexOf("|");
  const document = textDocument(text.replace("|", ""));
  const { provider } = register();
  const items = provider.provideCompletionItems(document, document.positionAt(offset), undefined!, undefined!);
  return items as vscode.CompletionItem[];
}

function labelOf(item: vscode.CompletionItem): string {
  return typeof item.label === "string" ? item.label : item.label.label;
}

function labels(text: string): string[] {
  return offered(text).map(labelOf);
}

function item(text: string, label: string): vscode.CompletionItem {
  const found = offered(text).filter((item) => labelOf(item) === label);
  assert.equal(found.length, 1, `${label} is offered ${found.length} times`);
  return found[0]!;
}

function documentation(item: vscode.CompletionItem): string {
  return (item.documentation as vscode.MarkdownString).value;
}

test("completion is for PCM files, and a dot asks for it", () => {
  const { selector, triggers } = register();
  assert.equal(selector, "pcm");
  assert.deepEqual(triggers, ["."]);
});

test("the documented vocabulary is offered", () => {
  const got = labels("|");
  const words = "if then else endif for to step next repeat until selectCase case is caseElse endSelect goto";
  for (const name of [...words.split(" "), "and", "or", "not", "true", "false", "pi", "sin", "getActual", "getActualCurvePoint"]) {
    assert.equal(got.filter((label) => label === name).length, 1, name);
  }
});

test("internal functions, block names and attributes are not offered", () => {
  const got = labels("|");
  for (const name of ["rotateCADModel", "defineFunction", "changeStylusSystem", "for_next", "diameter"]) {
    assert.ok(!got.includes(name), name);
  }
});

test("a word shows what it means in each block", () => {
  const to = item("|", "to");
  assert.match(documentation(to), /Stands before the end value\.\n\nJoins the lower and upper end/);
});

test("a function shows its call forms and its description", () => {
  const measure = item("|", "measure");
  assert.equal(measure.detail, "measure() or measure(featureName, [loopIndex]).attribute");
  assert.match(documentation(measure), /\.$/);
  assert.equal(item("|", "getActualCurvePoint").detail, undefined);
});

test("the names in the file are offered as plain words", () => {
  const bore = item('bore = 1 // note\nplate = "steel"\n|', "bore");
  assert.equal(bore.insertText, undefined);
  assert.equal(bore.detail, undefined);
  assert.equal(bore.documentation, undefined);
  const got = labels('bore = 1 // note\nplate = "steel"\n|');
  assert.ok(got.includes("plate"));
  assert.ok(!got.includes("note"));
  assert.ok(!got.includes("steel"));
});

test("the name being typed is offered only when it is elsewhere too", () => {
  assert.ok(!labels("bor|").includes("bor"));
  assert.ok(labels("bor = 1\nbor|").includes("bor"));
});

for (const text of ['getActual("Bore").|', "corner.|", "corner.di|", "corners[2].|", "a = f(corner.|"]) {
  test(`after the dot in ${text} there are attributes and nothing else`, () => {
    const got = offered(`corner = 1\n${text}`);
    const names = got.map(labelOf);
    for (const name of ["x", "y", "z", "diameter", "Deviation", "actual", "valueA"]) {
      assert.equal(names.filter((label) => label === name).length, 1, name);
    }
    for (const name of ["corner", "if", "sin", "pi"]) {
      assert.ok(!names.includes(name), name);
    }
  });
}

test("an attribute shows the functions the manual lists it for", () => {
  const diameter = item("a.|", "diameter");
  assert.match((diameter.label as vscode.CompletionItemLabel).description!, /^getActual, getNominal, measure\b/);
  assert.match(documentation(diameter), /^`getActual`, `getNominal`, `measure`: Diameter\./);
});

for (const text of ["2.|", "2.5|", "a = 12|", "5KM.x|", "= .|", '"a".|', "a..|", "a = 1 // b.|", "// b|", 'a = "b.|', 'a = "b|"']) {
  test(`nothing is offered at ${text}`, () => {
    assert.deepEqual(labels(text), []);
  });
}

/** Returns the text after accepting, with | at the cursor. */
function accepted(text: string, label: string): string {
  const insert = item(text, label).insertText ?? label;
  const inserted = typeof insert === "string" ? `${insert}|` : insert.value.replace("$0", "|");
  return text.replace(/[A-Za-z]*\|/, () => inserted);
}

const accepts: [name: string, text: string, label: string, want: string][] = [
  ["a function that takes arguments", "a = si|", "sin", "a = sin(|)"],
  ["a function with a form without arguments", "a = mea|", "measure", "a = measure(|)"],
  ["a function without arguments", "a = baseS|", "baseSystem", "a = baseSystem()|"],
  ["a function without a documented call form", "getAct|", "getActualCurvePoint", "getActualCurvePoint(|)"],
  ["a function whose brackets are there", "a = si|(30)", "sin", "a = sin|(30)"],
  ["a word", "i|", "if", "if|"],
  ["an attribute", "a.dia|", "diameter", "a.diameter|"],
];

for (const [name, text, label, want] of accepts) {
  test(`accepting ${name}`, () => {
    assert.equal(accepted(text, label), want);
  });
}

test("accepting a function asks for the call hint when the cursor lands in its brackets", () => {
  assert.equal(item("a = si|", "sin").command?.command, "editor.action.triggerParameterHints");
  assert.equal(item("a = baseS|", "baseSystem").command, undefined);
  assert.equal(item("a = si|(30)", "sin").command, undefined);
  assert.equal(item("getAct|", "getActualCurvePoint").command, undefined);
  assert.equal(item("i|", "if").command, undefined);
});

// VS Code sorts an extension's snippet by "z-" and its prefix, in lower case
// (read in the source of 1.151.0). Equally good matches keep that order.
test("a word sorts above the snippet of the same name", () => {
  for (const name of ["if", "for", "repeat", "selectCase"]) {
    const word = item("|", name);
    assert.ok((word.sortText ?? labelOf(word)).toLowerCase() < `z-${name}`.toLowerCase(), name);
  }
});
