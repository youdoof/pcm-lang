// The how-to guides and the full examples, below /guides/. "draft: true" in the
// front matter of one takes it off the site.
import * as assert from "node:assert/strict";
import * as path from "node:path";
import { after, test } from "node:test";
import { guideFiles, liveGuides } from "./support/guides.js";
import { readLinks } from "./support/links.js";
import { pageAddresses, readPage, textOf } from "./support/site.js";
import { buildVariant } from "./support/variant.js";

const linksIn = (page, part) => [...page.querySelectorAll(`${part} a`)].map((link) => link.getAttribute("href"));
const headings = (page) => [...page.querySelectorAll("main h2")].map(textOf);
const plan = {
  "pattern-order.md": "Change the order a pattern is measured in",
  "choose-what-to-run.md": "Let the operator choose what to run",
  "ask-for-a-value.md": "Ask for a value and check it",
  "results-to-a-file.md": "Add a row of results to a file",
  "script-did-nothing.md": "My script did nothing: what to check",
};

test("the site plan's five guides have their files, in its order", () => {
  const guides = guideFiles.filter((guide) => !guide.full);
  assert.deepEqual(
    guides.map(({ file, title }) => [file, title]),
    Object.entries(plan),
  );
});

test("the guides page opens with the line about CALYPSO's own settings, and lists each guide", () => {
  const page = readPage("guides/");
  assert.match(textOf(page.querySelector("main h1 + p")), /^Check first whether CALYPSO already has a setting/);
  assert.deepEqual(
    linksIn(page, "main"),
    liveGuides.map((guide) => guide.address),
  );
  const examples = liveGuides.some((guide) => guide.full);
  assert.deepEqual(headings(page), examples ? ["Guides", "Full examples"] : ["Guides"]);
  for (const line of page.querySelectorAll("main li")) {
    assert.match(textOf(line), /: .+\.$/, "each guide has a line that says what it is for");
  }
});

// Two builds of the site without any mark or real full example: one as it is, the
// other with a full example, one guide taken off, and a link to that guide left
// on About.
const folder = "site/content/guides/";
const unmarked = Object.fromEntries(
  guideFiles.map(({ file, full }) => [
    folder + file,
    (text) => (full ? undefined : text.replace(/^draft: true\r?\n/m, "")),
  ]),
);
const all = Object.keys(plan).map((file) => `/pcm-lang/guides/${path.basename(file, ".md")}/`);
const example = "/pcm-lang/guides/try-out/";
const plain = buildVariant({ after }, unmarked);
const changed = buildVariant(
  { after },
  {
    ...unmarked,
    [`${folder}pattern-order.md`]: (text) =>
      unmarked[`${folder}pattern-order.md`](text).replace(/^---\r?\n/, "---\ndraft: true\n"),
    "site/content/about.md": (text) => `${text}\nSee [the guide](/site/content/guides/pattern-order.md).\n`,
    [`${folder}try-out.md`]: () =>
      "---\ndescription: Shows a whole script.\nweight: 1000\nfull_example: true\n---\n\n# A whole script\n\nText.\n",
  },
);

test("a guide with the mark has no page, and the menu, the guides page and Home leave it out", () => {
  const guidesIn = (site, address, part) =>
    linksIn(site.read(address), part).filter((link) => /\/guides\/./.test(link));
  for (const { site, guides, examples } of [
    { site: plain, guides: all, examples: [] },
    { site: changed, guides: all.slice(1), examples: [example] },
  ]) {
    assert.equal(pageAddresses(site.publicDir).includes("guides/pattern-order/"), guides.includes(all[0]));
    assert.deepEqual(guidesIn(site, "guides/", "main"), [...guides, ...examples]);
    assert.deepEqual(guidesIn(site, "", "main"), guides);
    assert.deepEqual(guidesIn(site, "why/", "nav.menu"), [...guides, ...examples]);
  }
});

test("the link check names every link that still points to a guide with the mark", () => {
  const named = (site) => readLinks(site.publicDir).broken.filter((line) => line.includes("pattern-order"));
  const file = "https://github.com/youdoof/pcm-lang/blob/master/site/content/guides/pattern-order.md";
  assert.deepEqual(named(plain), []);
  // Real pages may link to the guide too.
  assert.ok(named(changed).includes(`/about/ links to ${file}: that page is taken off the site`));
});

test("the section Full examples stands on the guides page only when there is one without the mark", () => {
  assert.deepEqual(headings(plain.read("guides/")), ["Guides"]);
  const page = changed.read("guides/");
  assert.deepEqual(headings(page), ["Guides", "Full examples"]);
  assert.deepEqual([...page.querySelectorAll("#full-examples + ul li")].map(textOf), [
    "A whole script: Shows a whole script.",
  ]);
});
