// The colours of the page itself. The Go tests check those of PCM code.
import * as assert from "node:assert/strict";
import { readdirSync, readFileSync } from "node:fs";
import * as path from "node:path";
import { test } from "node:test";
import { publicDir } from "./support/site.js";

const css = readFileSync(
  path.join(
    publicDir,
    readdirSync(publicDir).find((file) => /^site\..*\.css$/.test(file)),
  ),
  "utf8",
);

/** Returns the light and the dark value of a colour variable. */
function colour(name) {
  const [, light, dark] = css.match(new RegExp(`--${name}: light-dark\\((#[0-9a-f]{6}), (#[0-9a-f]{6})\\)`));
  return [light, dark];
}

/** Returns the contrast of two colours as WCAG defines it. */
function contrast(a, b) {
  const luminance = (hex) => {
    const [r, g, bl] = [1, 3, 5]
      .map((at) => parseInt(hex.slice(at, at + 2), 16) / 255)
      .map((v) => (v <= 0.04045 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4));
    return 0.2126 * r + 0.7152 * g + 0.0722 * bl;
  };
  const [high, low] = [luminance(a), luminance(b)].sort((x, y) => y - x);
  return (high + 0.05) / (low + 0.05);
}

test("text and links reach 4.5:1 on the page and on a panel, light and dark", () => {
  assert.equal(Math.round(contrast("#ffffff", "#000000")), 21);
  for (const text of ["text", "quiet", "link", "danger"]) {
    for (const ground of ["page", "panel"]) {
      colour(text).forEach((value, mode) => {
        const reached = contrast(value, colour(ground)[mode]);
        assert.ok(reached >= 4.5, `--${text} on --${ground}, ${mode ? "dark" : "light"}: ${reached.toFixed(2)}`);
      });
    }
  }
});

test("text in the colour of the page stands on the colour of the links alone", () => {
  const rules = [...css.matchAll(/\{([^{}]*)\}/g)].map(([, rule]) => rule);
  const turned = rules.filter((rule) => /(?<![-\w])color:\s*var\(--page\)/.test(rule));
  assert.ok(turned.length > 0);
  for (const rule of turned) {
    assert.match(rule, /background:\s*var\(--link\)/);
  }
});

test("no other text colour is set outside the variables", () => {
  const other = [...css.matchAll(/(?<![-\w])color:\s*([^;}]+)/g)]
    .map(([, value]) => value.trim())
    .filter((value) => !/^var\(--(text|quiet|link|danger|page)\)$|^inherit$|--shiki/.test(value));
  assert.deepEqual(other, []);
});
