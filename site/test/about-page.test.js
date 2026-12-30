// The page /about/.
import * as assert from "node:assert/strict";
import { test } from "node:test";
import { readPage, textOf } from "./support/site.js";

const page = readPage("about/");
const text = textOf(page.querySelector("main"));
const links = [...page.querySelectorAll("main a")].map((link) => link.getAttribute("href"));

test("the tab names the page", () => {
  assert.equal(page.title, "About - PCM Language Reference");
});

test("the disclaimer stands in its fixed words", () => {
  assert.ok(text.includes("This is not an official ZEISS product."));
  assert.ok(
    text.includes(
      "This is an independent project. It is not made, endorsed or supported by ZEISS. ZEISS and CALYPSO are trademarks of their respective owners.",
    ),
  );
});

test("a mistake can be reported with the GitHub form, or without an account on the ZEISS Quality Forum", () => {
  assert.ok(links.includes("https://github.com/youdoof/pcm-lang/issues/new?template=mistake.yml"));
  assert.ok(links.includes("https://qualityforum.zeiss.com/"));
  assert.match(text, /private message to Andrew Brogan/);
  assert.match(text, /English or German/);
});
