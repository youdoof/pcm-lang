// The button on the drawing of a groove that plays both measuring orders: one dot
// in each half goes from point to point.
const rest = 350; // milliseconds on a point
const move = 550; // milliseconds to the next
const play = "Play the measuring order";
const still = matchMedia("(prefers-reduced-motion: reduce)");

for (const drawing of document.querySelectorAll(".groove svg")) {
  // layouts/_shortcodes/groove.html draws the points of a half in their order.
  const halves = [...drawing.querySelectorAll(".half")].map((half) => ({
    half,
    points: [...half.querySelectorAll("circle")].map((point) => ({
      x: Number(point.getAttribute("cx")),
      y: Number(point.getAttribute("cy")),
    })),
    dot: document.createElementNS("http://www.w3.org/2000/svg", "circle"),
  }));
  for (const { dot } of halves) {
    dot.setAttribute("class", "dot");
    dot.setAttribute("r", "9");
  }

  const button = document.createElement("button");
  button.type = "button";
  button.textContent = play;
  drawing.after(button);

  /** @type {number | undefined} */
  let frame; // the one asked for, while it plays
  /** @type {number | undefined} */
  let start;

  /** @param {number} now */
  function draw(now) {
    start ??= now; // not performance.now(), which can be ahead of the first frame
    const step = Math.floor((now - start) / (rest + move));
    // With reduced motion a dot stays on its point, then jumps.
    const moved = still.matches ? 0 : Math.max(0, (now - start - step * (rest + move) - rest) / move);
    for (const { half, points, dot } of halves) {
      const from = points[step];
      if (!from) {
        stop();
        return;
      }
      const to = points[step + 1] ?? from;
      dot.setAttribute("cx", String(from.x + (to.x - from.x) * moved));
      dot.setAttribute("cy", String(from.y + (to.y - from.y) * moved));
      half.append(dot);
    }
    frame = requestAnimationFrame(draw);
  }

  function stop() {
    if (frame !== undefined) {
      cancelAnimationFrame(frame);
    }
    halves.forEach(({ dot }) => dot.remove());
    button.textContent = play;
    frame = undefined;
    start = undefined;
  }

  button.addEventListener("click", () => {
    if (frame !== undefined) {
      stop();
      return;
    }
    button.textContent = "Stop";
    frame = requestAnimationFrame(draw);
  });
}
