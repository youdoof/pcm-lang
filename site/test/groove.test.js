// The drawing of the guide on pattern order: the two orders in a groove, side by
// side, and the button that plays them. A page of its own shows it here, so that
// a guide taken off the site stops no test.
import * as assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import * as path from "node:path";
import { after, test } from "node:test";
import { liveGuides } from "./support/guides.js";
import { readPage, textOf } from "./support/site.js";
import { buildVariant } from "./support/variant.js";

const site = buildVariant(
  { after },
  {
    "site/content/guides/try-out.md": () =>
      "---\ndescription: Shows the drawing.\nweight: 1000\n---\n\n# A drawing\n\nBefore.\n\n{{< groove >}}\n\nAfter.\n",
  },
);
const readDrawing = () => site.read("guides/try-out/");

/** The orders as the guide explains them: the side and the position of each point. */
const orders = {
  "Without the script": "left 1, left 2, left 3, bottom 1, bottom 2, bottom 3, right 1, right 2, right 3",
  "With the script": "left 1, bottom 1, right 1, left 2, bottom 2, right 2, left 3, bottom 3, right 3",
};

const at = (element, x = "x", y = "y") => [Number(element.getAttribute(x)), Number(element.getAttribute(y))];

/** Reads one half of the drawing: its heading, and its points by the number that stands nearest to each. */
function readHalf(half) {
  const points = [...half.querySelectorAll("circle")].map((point) => at(point, "cx", "cy"));
  const texts = [...half.querySelectorAll("text")];
  const numbers = texts.filter((text) => /^\d+$/.test(textOf(text)));
  const byNumber = {};
  for (const [x, y] of points) {
    const far = (number) => Math.hypot(at(number)[0] - x, at(number)[1] - y);
    const [nearest] = numbers.toSorted((a, b) => far(a) - far(b));
    byNumber[textOf(nearest)] = [x, y];
  }
  return { heading: textOf(texts[0]), count: numbers.length, byNumber };
}

/** Names each point of a half, in the order of the numbers: its side is its column, its position the place in that column. */
function orderOf({ byNumber }) {
  const points = Object.keys(byNumber)
    .sort()
    .map((number) => byNumber[number]);
  const columns = [...new Set(points.map(([x]) => x))].sort((a, b) => a - b);
  return points
    .map(([x, y]) => {
      const column = points.filter((point) => point[0] === x).map((point) => point[1]);
      return `${["left", "bottom", "right"][columns.indexOf(x)]} ${column.sort((a, b) => a - b).indexOf(y) + 1}`;
    })
    .join(", ");
}

test("the still drawing shows both orders side by side, with nine numbered points each", () => {
  const halves = [...readDrawing().querySelectorAll(".groove .half")].map(readHalf);
  assert.deepEqual(Object.fromEntries(halves.map((half) => [half.heading, orderOf(half)])), orders);
  assert.deepEqual(
    halves.map((half) => half.count),
    [9, 9],
  );
});

test("the drawing says in words what it shows, and has no button without JavaScript", () => {
  const page = readDrawing();
  const drawing = page.querySelector(".groove svg");
  assert.equal(drawing.getAttribute("role"), "img");
  assert.equal(drawing.getAttribute("aria-label"), "The order of nine points in a groove, without and with the script");
  const description = page.getElementById(drawing.getAttribute("aria-describedby"));
  assert.match(textOf(description), /^A groove seen from above, .+ Without the script .+ With the script /);
  assert.ok(page.querySelector(".groove figcaption"));
  assert.equal(page.querySelector(".groove button"), null);
});

test("the guide on pattern order shows the drawing once", () => {
  const guide = liveGuides.find(({ file }) => file === "pattern-order.md");
  if (guide) {
    assert.equal(readPage("guides/pattern-order/").querySelectorAll("main .groove").length, 1);
  }
});

/**
 * Opens the drawing and runs its script, with stand-ins for the frames of a
 * browser. "frame" draws the next one, at a time in milliseconds, and says
 * whether the script had asked for it.
 */
function open({ reduced = false } = {}) {
  const document = readDrawing();
  const file = [...document.querySelectorAll("script[src]")]
    .map((script) => script.getAttribute("src"))
    .find((src) => /\/groove\./.test(src));
  const motion = { matches: reduced };
  const asked = new Map();
  let last = 0;
  const globals = {
    document,
    matchMedia: (query) => (query === "(prefers-reduced-motion: reduce)" ? motion : { matches: false }),
    requestAnimationFrame: (draw) => {
      asked.set(++last, draw);
      return last;
    },
    cancelAnimationFrame: (id) => asked.delete(id),
    performance: { now: () => assert.fail("the clock can be ahead of the first frame") },
  };
  const code = readFileSync(path.join(site.publicDir, file.slice("/pcm-lang/".length)), "utf8");
  new Function(...Object.keys(globals), code)(...Object.values(globals));
  /** @type {HTMLButtonElement} */
  const button = document.querySelector(".groove button");
  const halves = [...document.querySelectorAll(".groove .half")];
  const points = halves.map((half) => readHalf(half).byNumber);
  /** Where the dot of each half is. */
  const dots = () => halves.map((half) => [...half.querySelectorAll(".dot")].map((dot) => at(dot, "cx", "cy")));
  return {
    button,
    motion,
    dots,
    /** The number of the point each dot is on: undefined for a dot on its way, "none" for a half without one. */
    numbers: () =>
      dots().map(([dot, ...more], half) => {
        assert.equal(more.length, 0);
        return dot ? Object.keys(points[half]).find((number) => String(points[half][number]) === String(dot)) : "none";
      }),
    frame(time) {
      const draws = [...asked.values()];
      asked.clear();
      draws.forEach((draw) => draw(time));
      return draws.length > 0;
    },
  };
}

/** Plays the drawing to its end, from a first frame at "start", and returns what "look" sees after each frame. */
function playAll(page, start, look) {
  const seen = [];
  page.button.click();
  for (let time = start; page.frame(time); time += 16) {
    assert.ok(time < start + 60_000, "the play comes to an end");
    seen.push(look());
  }
  return seen;
}

test("the button plays both orders: the dots reach the same number together, from 1 to 9", () => {
  const page = open();
  assert.equal(textOf(page.button), "Play the measuring order");
  assert.deepEqual(page.numbers(), ["none", "none"], "nothing moves before the reader asks");
  const seen = playAll(page, 5000, page.numbers);
  const reached = [];
  for (const [without, withScript] of seen.slice(0, -1)) {
    assert.equal(without, withScript);
    if (without && without !== reached.at(-1)) {
      reached.push(without);
    }
  }
  assert.deepEqual(reached, ["1", "2", "3", "4", "5", "6", "7", "8", "9"]);
  assert.ok(
    seen.some(([without]) => without === undefined),
    "the dots glide",
  );
  assert.deepEqual(page.numbers(), ["none", "none"]);
  assert.equal(textOf(page.button), "Play the measuring order");
});

test("while it plays, the button stops it, and the next play starts at 1 again", () => {
  const page = open();
  page.button.click();
  page.frame(100);
  page.frame(2500);
  assert.equal(textOf(page.button), "Stop");
  assert.notDeepEqual(page.numbers(), ["none", "none"]);
  page.button.click();
  assert.equal(textOf(page.button), "Play the measuring order");
  assert.deepEqual(page.numbers(), ["none", "none"]);
  assert.equal(page.frame(2516), false);
  page.button.click();
  page.frame(9000);
  assert.deepEqual(page.numbers(), ["1", "1"]);
});

test("a stop before the first frame holds too", () => {
  const page = open();
  page.button.click();
  page.button.click();
  assert.equal(textOf(page.button), "Play the measuring order");
  assert.equal(page.frame(100), false);
});

test("with reduced motion the dots jump from point to point, also when the reader sets it during a play", () => {
  const page = open({ reduced: true });
  const seen = playAll(page, 0, page.numbers).slice(0, -1);
  assert.ok(seen.every(([without, withScript]) => without && without === withScript));
  assert.equal(new Set(seen.map(String)).size, 9);

  const changed = open();
  changed.button.click();
  changed.frame(0);
  changed.frame(800);
  assert.deepEqual(changed.numbers(), [undefined, undefined]);
  changed.motion.matches = true;
  changed.frame(816);
  assert.deepEqual(changed.numbers(), ["1", "1"]);
});
