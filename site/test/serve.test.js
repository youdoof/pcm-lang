// The local server, which stands in for GitHub Pages.
import * as assert from "node:assert/strict";
import { after, test } from "node:test";
import { serve } from "../serve.js";
import { publicDir } from "./support/site.js";

const { url, close } = await serve(publicDir);
after(close);

test("the site is served below /pcm-lang/, as it will be published", async () => {
  assert.equal(new URL(url).pathname, "/pcm-lang/");
  const page = await fetch(new URL("reference/functions/instr/", url));
  assert.equal(page.status, 200);
  assert.equal(page.headers.get("content-type"), "text/html; charset=utf-8");
  const html = await page.text();
  const css = await fetch(new URL(html.match(/<link rel="stylesheet" href="([^"]+)"/)[1], url));
  assert.equal(css.status, 200);
  assert.equal(css.headers.get("content-type"), "text/css; charset=utf-8");
});

test("a folder's address without its slash leads to the page", async () => {
  const page = await fetch(new URL("reference/functions/instr", url));
  assert.equal(page.url, new URL("reference/functions/instr/", url).href);
});

test("everything else is not found", async () => {
  for (const address of [
    "/",
    "/pcm-lang/none/",
    "/pcm-lang/%2e%2e/package.json",
    "/pcm-lang/..%2fpackage.json",
    "/pcm-lang/%",
  ]) {
    assert.equal((await fetch(new URL(address, url))).status, 404, address);
  }
});
