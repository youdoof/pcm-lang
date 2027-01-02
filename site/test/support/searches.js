// What the tests of the search type. The tests of the offline copy search for the
// same.
import { readFileSync } from "node:fs";

/**
 * What a reader types, and the address of the page that must come first. When a
 * search disappoints, add it here as one line, then change
 * assets/search/settings.js until the test passes again. When no setting helps,
 * give the words to the page in data/search.toml.
 */
export const searches = [
  ["for loop", "reference/control-flow/"],
  ["repeat", "reference/control-flow/"],
  ["if", "reference/control-flow/"],
  ["If Else", "reference/control-flow/"],
  ["switch case", "reference/control-flow/"],
  ["comment", "reference/core-syntax/"],
  ["operators", "reference/core-syntax/"],
  ["boolean", "reference/core-syntax/"],
  ["parameter", "reference/parameters/"],
  ["variable", "reference/parameters/"],
  ["attributes", "reference/attributes/"],
  ["pre settings", "reference/where-code-goes/"],
  ["ask the operator", "guides/ask-for-a-value/"],
  ["choose what to run", "guides/choose-what-to-run/"],
  ["pattern", "guides/pattern-order/"],
  ["script did nothing", "guides/script-did-nothing/"],
  ["missing endif", "tools/pcm-lint/"],
  ["install", "tools/install/"],
  ["write to a file", "reference/functions/addtofile/"],
  ["append to a file", "reference/functions/addtofile/"],
  ["delete a file", "reference/functions/deletefile/"],
  ["show a message", "reference/functions/message/"],
  ["square root", "reference/functions/sqrt/"],
  ["round a number", "reference/functions/round/"],
  ["length of a string", "reference/functions/len/"],
  ["actual value", "reference/functions/getactual/"],
  ["nominal value", "reference/functions/getnominal/"],
  ["date and time", "reference/functions/dateandtime/"],
];

/** The words of data/search.toml, in the form of "searches". */
export const givenWords = [
  ...readFileSync(new URL("../../data/search.toml", import.meta.url), "utf8").matchAll(/^"(.+)" = (\[.*\])$/gm),
].flatMap(([, address, words]) => JSON.parse(String(words)).map((word) => [word, address]));
