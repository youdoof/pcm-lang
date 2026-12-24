import * as assert from "node:assert/strict";
import { test } from "node:test";
import { manifest, readJson } from "./support/manifest";

test("the extension is youdoof.pcm-lang, with a placeholder version", () => {
  assert.equal(`${manifest.publisher}.${manifest.name}`, "youdoof.pcm-lang");
  assert.equal(manifest.version, "0.0.0");
});

test("PCM files are .para files and names that end in _pcm.txt", () => {
  const [language, ...others] = manifest.contributes.languages;
  assert.deepEqual(others, []);
  assert.equal(language.id, "pcm");
  assert.deepEqual(language.aliases, ["PCM"]);
  assert.deepEqual(language.extensions, [".para"]);
  assert.deepEqual(language.filenamePatterns, ["*_pcm.txt"]);
});

test("the comment is //, and blocks fold by indentation", () => {
  const configuration = readJson(manifest.contributes.languages[0].configuration);
  assert.equal(configuration.comments.lineComment, "//");
  // VS Code folds by indentation unless a language sets folding rules or an
  // extension registers a folding provider.
  assert.equal(configuration.folding, undefined);
});

test("the user's theme decides the colours", () => {
  assert.equal(manifest.contributes.themes, undefined);
  assert.equal(manifest.contributes.colors, undefined);
  const defaults = JSON.stringify(manifest.contributes.configurationDefaults ?? {});
  assert.doesNotMatch(defaults, /ColorCustomizations/i);
});

// Without this, VS Code turns the whole extension off in Restricted Mode,
// highlighting included, because it runs code.
test("the extension works in Restricted Mode", () => {
  assert.equal(manifest.capabilities.untrustedWorkspaces.supported, true);
});

test("in PCM files only, Enter accepts a suggestion that changes something", () => {
  const defaults = manifest.contributes.configurationDefaults;
  assert.equal(defaults["[pcm]"]["editor.acceptSuggestionOnEnter"], "smart");
  assert.equal(defaults["editor.acceptSuggestionOnEnter"], undefined);
});
