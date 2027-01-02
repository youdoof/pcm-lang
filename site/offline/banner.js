// Counts the height of the banner in --header, also when its text wraps. The
// script stands right after the banner, so that it runs before the browser jumps
// to the #section of the address.
{
  const banner = /** @type {HTMLElement} */ (document.querySelector(".offline-banner"));
  const measure = () =>
    document.documentElement.style.setProperty("--banner", `${banner.getBoundingClientRect().height}px`);
  measure();
  new ResizeObserver(measure).observe(banner);
}
