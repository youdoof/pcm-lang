// Every page of the offline copy, in a real browser over file://, with no network
// and no server.
import * as assert from "node:assert/strict";
import { cpSync, mkdtempSync, readdirSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import * as path from "node:path";
import { test } from "node:test";
import { pageAddresses } from "../../test/support/site.js";
import { fileAt, inParts, narrow, openBrowser, openCopy, openTab, wide } from "./support/browser.js";
import { copyDir } from "./support/copy.js";

const browser = await openBrowser();

test("the folder's path holds a space, as on a reader's computer", () => {
  assert.match(copyDir, / /);
});

test("a fault planted in the copy is found", async (t) => {
  const folder = mkdtempSync(path.join(tmpdir(), "a broken copy "));
  t.after(() => rmSync(folder, { recursive: true }));
  cpSync(copyDir, folder, { recursive: true });
  const script = (start) => {
    const name = readdirSync(path.join(folder, path.dirname(start))).find((file) =>
      file.startsWith(path.basename(start)),
    );
    return path.join(folder, path.dirname(start), String(name));
  };
  const tab = await openTab(browser, folder);
  await tab.visit("about/index.html");
  assert.deepEqual(tab.faults, []);
  for (const [fault, plant] of /** @type {[RegExp, () => void][]} */ ([
    [/planted/, () => writeFileSync(script("js/menu."), 'throw new Error("planted");')],
    [/did not get .*banner\.css/, () => rmSync(path.join(folder, "banner.css"))],
    [/asks for https:/, () => writeFileSync(script("js/copy."), 'new Image().src = "https://example.com/";')],
  ])) {
    plant();
    tab.faults.length = 0;
    await tab.visit("about/index.html");
    for (const end = Date.now() + 5_000; !fault.test(tab.faults.join("\n")) && Date.now() < end; ) {
      await new Promise((resolve) => setTimeout(resolve, 10));
    }
    assert.match(tab.faults.join("\n"), fault);
  }
});

for (const [name, size] of Object.entries({ wide, narrow })) {
  test(`on a ${name} window every page opens, and the banner and the header cover no section`, async (t) => {
    const wrong = [];
    let sections = 0;
    const visitAll = async (addresses) => {
      const tab = await openCopy(t, browser, size);
      for (const address of addresses) {
        await tab.visit(fileAt(address));
        const seen = await tab.page.evaluate(() => {
          const edge = (selector, side) => document.querySelector(selector).getBoundingClientRect()[side];
          const targets = [...document.querySelectorAll("main [id]")].filter((element) => element.checkVisibility());
          const covered = targets.filter((target) => {
            location.hash = `#${target.id}`;
            return target.getBoundingClientRect().top < edge(".site-header", "bottom") - 1;
          });
          return {
            covered: covered.map((target) => target.id),
            targets: targets.length,
            frame: [edge(".offline-banner", "top"), edge(".site-header", "top") - edge(".offline-banner", "bottom")],
            tooWide: document.documentElement.scrollWidth > innerWidth,
          };
        });
        sections += seen.targets;
        if (seen.covered.length || seen.tooWide || seen.frame.some((gap) => Math.abs(gap) > 1)) {
          wrong.push({ address, ...seen });
        }
      }
    };
    await Promise.all(inParts(pageAddresses(copyDir), 3).map(visitAll));
    assert.deepEqual(wrong, []);
    assert.ok(sections > 500, `${sections} sections`);
  });

  test(`on a ${name} window a page that opens at a section shows its heading below the banner`, async (t) => {
    const tab = await openCopy(t, browser, size);
    await tab.visit("reference/control-flow/index.html");
    const ids = await tab.page.$$eval("main h2[id]", (headings) => headings.map((heading) => heading.id));
    assert.ok(ids.length > 3);
    for (const id of ids) {
      await tab.visit(`reference/control-flow/index.html#${id}`);
      const [gap, lines] = await tab.page.evaluate((heading) => {
        const box = (element) => element.getBoundingClientRect();
        const text = document.createRange();
        text.selectNodeContents(document.querySelector(".offline-banner"));
        return [
          box(document.getElementById(heading)).top - box(document.querySelector(".site-header")).bottom,
          new Set([...text.getClientRects()].map((part) => Math.round(part.top))).size,
        ];
      }, id);
      assert.ok(gap >= -1, `#${id}: ${gap}`);
      assert.equal(lines > 1, size === narrow, `the banner has ${lines} lines`);
    }
  });
}
