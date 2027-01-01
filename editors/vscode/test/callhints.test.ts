import * as assert from "node:assert/strict";
import { test } from "node:test";
import type * as vscode from "vscode";
import { showCallHints } from "../src/callhints";
import { vocabulary, type BuiltInFunction } from "../src/vocabulary";
import { registeredProvider } from "./support/provider";
import { textDocument } from "./support/vscode";

// The call forms these tests are about. They are written here, because those of
// the vocabulary change whenever somebody improves the page of a function.
const calls: Record<string, string[]> = {
  addCF: ["addCF(characteristicName, ...)", "addCF(list)"],
  clearParameter: ["clearParameter([parameterName], ...)"],
  cr: ["cr()"],
  getActual: ["getActual()", "getActual(featureName, [loopIndex], [stepNumber]).attribute"],
  getActualCurvePointDev: ["getActualCurvePointDev(curveName, [loopIndex], pointNumber)"],
  getMaxActual: [
    "getMaxActual(bestFitName).deviation",
    "getMaxActual(characteristicName, [loopIndex]).actual",
    "getMaxActual(characteristicName, [loopIndex]).angleOfRadiusPoint",
  ],
  inquireList: ["inquireList(title, item, ...)"],
  max: ["max(value, ...)"],
  mod: ["mod(dividend, divisor)"],
  round: ["round(value, [places])"],
  setCF: ["setCF(characteristicName, ...)", "setCF(list)"],
  sign: ["sign([number], value)"],
  sin: ["sin(degrees)"],
  strElement: ["strElement(index, separator, text)"],
  writeActualsToFile: ["writeActualsToFile([characteristic], [surfacePoints], [alignment], fileName)"],
  writeUserAttributes: ["writeUserAttributes([fileName], [attribute], ...)"],
};
const documented: BuiltInFunction[] = Object.entries(calls).map(([name, calls]) => ({
  name,
  calls,
  description: `What ${name} does.`,
}));
// These have more than call forms.
documented.push({
  name: "askSeveral",
  calls: ["askSeveral(title)", "askSeveral(parameterName, comment, ...)"],
  description: "Asks for values.",
  arguments: [
    { name: "title", type: "String", text: "The title." },
    { name: "parameterName", type: "String or Number", text: "The name, in quotes." },
    { name: "comment", type: "unknown", text: "The comment." },
  ],
  repeats: 2,
  returns: { type: "String", text: "The answer." },
  warning: "This moves the machine.",
});
const undocumented: BuiltInFunction[] = [
  {
    name: "packFolder",
    calls: ["packFolder(folder, [target])"],
    description: "Packs a folder.",
    arguments: [
      { name: "folder", type: "String", text: "The folder." },
      { name: "target", type: "Any", text: "The file." },
    ],
  },
];
const functions = { functions: documented, undocumented };

/** Starts the feature and returns what it registers with VS Code. */
const register = (known?: typeof functions) =>
  registeredProvider<vscode.SignatureHelpProvider>("registerSignatureHelpProvider", (context) =>
    showCallHints(context, known),
  );

/** Returns the hint at the | in the text. `shown` is the hint that is already there. */
function help(text: string, shown?: vscode.SignatureHelp, known = functions): vscode.SignatureHelp | undefined {
  const document = textDocument(text.replace("|", ""));
  const context = { triggerKind: 1, triggerCharacter: undefined, isRetrigger: !!shown, activeSignatureHelp: shown };
  const { provider } = register(known);
  const position = document.positionAt(text.indexOf("|"));
  return provider.provideSignatureHelp(document, position, undefined!, context) as vscode.SignatureHelp | undefined;
}

/** Returns what the hint at the | says about the function and about the current argument. */
function described(text: string): [description: string, argument: string | undefined] {
  const { signatures, activeSignature } = help(text)!;
  const { documentation, parameters, activeParameter } = signatures[activeSignature]!;
  const argument = parameters[activeParameter!]?.documentation as vscode.MarkdownString | undefined;
  return [(documentation as vscode.MarkdownString).value, argument?.value];
}

/** Returns the form a hint shows first, with the current argument between stars. */
function shownForm(hint: vscode.SignatureHelp | undefined): string | undefined {
  if (!hint) {
    return undefined;
  }
  const { label, parameters, activeParameter } = hint.signatures[hint.activeSignature]!;
  const current = parameters[activeParameter!];
  if (!current) {
    return label;
  }
  const [start, end] = current.label as [number, number];
  return `${label.slice(0, start)}*${label.slice(start, end)}*${label.slice(end)}`;
}

function hint(text: string): string | undefined {
  return shownForm(help(text));
}

test("hints are for PCM files, and ( and , ask for them", () => {
  const { selector, triggers } = register();
  assert.equal(selector, "pcm");
  assert.deepEqual(triggers, ["(", ","]);
});

test("a hint shows the call form, the current argument and the description", () => {
  assert.equal(hint("a = mod(|"), "mod(*dividend*, divisor)");
  assert.equal(hint("a = mod(7, |)"), "mod(dividend, *divisor*)");
  const { documentation } = help("a = sin(|)")!.signatures[0]!;
  assert.equal((documentation as vscode.MarkdownString).value, "What sin does.");
});

test("a hint gives the type and the text of the current argument", () => {
  assert.deepEqual(described('askSeveral("a", "b"|)')[1], "*Type not known*. The comment.");
  assert.deepEqual(described('askSeveral("a", "b", "c"|, "d")')[1], "*String or Number*. The name, in quotes.");
});

test("a hint shows the warning of a risky function after the description", () => {
  const [description] = described('askSeveral("a"|)');
  assert.equal(description, "Asks for values.\n\n**Warning:** This moves the machine.");
});

test("the hint of a function that the manual lacks says so first", () => {
  assert.equal(hint('packFolder("a"|)'), "packFolder(*folder*, [target])");
  assert.deepEqual(described('packFolder("a", |)'), ["Not in the manual. Packs a folder.", "*Any*. The file."]);
});

test("every function of the vocabulary has a hint with its call forms and its description", () => {
  assert.ok(vocabulary.functions.length >= 208);
  for (const { name, calls, description, warning } of vocabulary.functions) {
    const want = warning ? `${description}\n\n**Warning:** ${warning}` : description;
    const { signatures } = help(`${name}(|`, undefined, vocabulary)!;
    assert.deepEqual(
      signatures.map((form) => [form.label, (form.documentation as vscode.MarkdownString).value]),
      calls.map((form) => [form, want]),
    );
  }
});

const places: [name: string, text: string, want: string | undefined][] = [
  ["the inner of two calls", "a = mod(max(1, 2|), 3)", "max(*value*, ...)"],
  ["the outer call after the inner one", "a = mod(max(1, 2), 3|)", "mod(dividend, *divisor*)"],
  ["the outer call before the inner one", "a = mod(|max(1, 2), 3)", "mod(*dividend*, divisor)"],
  ["a second call in the line", "a = sin(1) + mod(2, |", "mod(dividend, *divisor*)"],
  ["an open call before a complete one", "a = mod(1, | + max(2, 3, 4)", "mod(dividend, *divisor*)"],
  ["a comma and brackets in a string", 'a = strElement(1, "),(", |)', "strElement(index, separator, *text*)"],
  ["the inside of a string", 'a = strElement(1, "a, |b", c)', "strElement(index, *separator*, text)"],
  ["a string left open", 'a = strElement(1, "a, |', "strElement(index, *separator*, text)"],
  ["index brackets with a comma", "a = mod(b[1, 2], |)", "mod(dividend, *divisor*)"],
  ["the inside of index brackets", "a = mod(1, b[2, |3])", "mod(dividend, *divisor*)"],
  ["a call inside index brackets", "a = mod(b[max(1, |)], 3)", "max(*value*, ...)"],
  ["an index bracket left open", "a = mod(b[1, 2) + mod(3, |)", "mod(dividend, *divisor*)"],
  ["brackets that only group", "a = mod((1 + 2|), 3)", "mod(*dividend*, divisor)"],
  ["a word before brackets that group", "a = mod(1, not (b|))", "mod(dividend, *divisor*)"],
  ["a space before the bracket", "a = mod (1, |)", "mod(dividend, *divisor*)"],
  ["a comment after an open call", "a = mod(1, | // max(2, 3), 4", "mod(dividend, *divisor*)"],
  ["the inside of a comment", "a = mod(1, 2 // sin(|", undefined],
  ["a call in a comment", "// mod(1, |)", undefined],
  ["the name", "a = mo|d(1, 2)", undefined],
  ["right before the bracket", "a = mod|(1, 2)", undefined],
  ["right after the brackets", "a = mod(1, 2)|", undefined],
  ["brackets without a function", "a = (1 + |2)", undefined],
  ["another line", "a = mod(1,\n|", undefined],
];

for (const [name, text, want] of places) {
  test(`the hint at ${name}`, () => {
    assert.equal(hint(text), want);
  });
}

const optional: [text: string, want: string][] = [
  ["round(1, |)", "round(value, *[places]*)"],
  // Leaving out an argument leaves out its comma, so the number of arguments says which ones are there.
  ["sign(a|)", "sign([number], *value*)"],
  ["sign(a|, b)", "sign(*[number]*, value)"],
  ["sign(a, b|)", "sign([number], *value*)"],
  ['getActualCurvePointDev("c", 1|)', "getActualCurvePointDev(curveName, [loopIndex], *pointNumber*)"],
  ['getActualCurvePointDev("c", 1|, 2)', "getActualCurvePointDev(curveName, *[loopIndex]*, pointNumber)"],
  ['writeActualsToFile("c", "f"|)', "writeActualsToFile([characteristic], [surfacePoints], [alignment], *fileName*)"],
  [
    'writeActualsToFile("c", true|, "f")',
    "writeActualsToFile([characteristic], *[surfacePoints]*, [alignment], fileName)",
  ],
  // The empty place of an argument that is left out counts.
  ['getActual("c",,4|).diameter', "getActual(featureName, [loopIndex], *[stepNumber]*).attribute"],
  // More arguments than the form has.
  ["sin(1, |)", "sin(degrees)"],
  ["cr(|)", "cr()"],
];

const repeated: [text: string, want: string][] = [
  ["max(1|, 2, 3)", "max(*value*, ...)"],
  ["max(1, 2, 3|)", "max(*value*, ...)"],
  ['inquireList("t"|, "a", "b")', "inquireList(*title*, item, ...)"],
  ['inquireList("t", "a", "b"|)', "inquireList(title, *item*, ...)"],
  ["clearParameter(|)", "clearParameter(*[parameterName]*, ...)"],
  ["clearParameter(a, b|)", "clearParameter(*[parameterName]*, ...)"],
  ['writeUserAttributes("f"|)', "writeUserAttributes(*[fileName]*, [attribute], ...)"],
  ['writeUserAttributes("f", "a", "b"|)', "writeUserAttributes([fileName], *[attribute]*, ...)"],
  // The vocabulary says that the name and the comment repeat together.
  ['askSeveral("a", "b"|, "c", "d")', "askSeveral(parameterName, *comment*, ...)"],
  ['askSeveral("a", "b", "c"|, "d")', "askSeveral(*parameterName*, comment, ...)"],
  ['askSeveral("a", "b", "c", "d"|)', "askSeveral(parameterName, *comment*, ...)"],
];

for (const [text, want] of [...optional, ...repeated]) {
  test(`the current argument in ${text}`, () => {
    assert.equal(hint(text), want);
  });
}

const severalForms: [text: string, want: string][] = [
  ["getActual(|)", "getActual(*featureName*, [loopIndex], [stepNumber]).attribute"],
  ['getMaxActual("c"|)', "getMaxActual(*bestFitName*).deviation"],
  ['getMaxActual("c"|, 2)', "getMaxActual(*characteristicName*, [loopIndex]).actual"],
  ['getMaxActual("c", 2, |)', "getMaxActual(characteristicName, [loopIndex]).actual"],
  ['setCF("a", "b"|)', "setCF(*characteristicName*, ...)"],
];

for (const [text, want] of severalForms) {
  test(`of several call forms, the first that fits ${text}`, () => {
    assert.equal(hint(text), want);
  });
}

test("a hint has every call form, each with its own current argument", () => {
  const { signatures } = help('getMaxActual("c", 2|)')!;
  assert.deepEqual(
    signatures.map((form) => form.label),
    [
      "getMaxActual(bestFitName).deviation",
      "getMaxActual(characteristicName, [loopIndex]).actual",
      "getMaxActual(characteristicName, [loopIndex]).angleOfRadiusPoint",
    ],
  );
});

test("the call form the user picked stays while it fits", () => {
  const shown = help('setCF("a"|)')!;
  shown.activeSignature = 1;
  assert.equal(shownForm(help("setCF(list|)", shown)), "setCF(*list*)");
  assert.equal(shownForm(help("setCF(list, |)", shown)), "setCF(*characteristicName*, ...)");
  assert.equal(shownForm(help("setCF(addCF(|))", shown)), "addCF(*characteristicName*, ...)");
});

for (const name of ["getActualCurvePoint", "rotateCADModel", "defineFunction", "myFunction"]) {
  test(`${name}, which the manual does not document, shows no hint`, () => {
    assert.equal(help(`a = ${name}(|)`, undefined, vocabulary), undefined);
    assert.equal(help(`a = sin(${name}(|))`, undefined, vocabulary), undefined);
  });
}

test("an attribute with the name of a function shows no hint", () => {
  assert.equal(help("a = b.angle(|)"), undefined);
});
