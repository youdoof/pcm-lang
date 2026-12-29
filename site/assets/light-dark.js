// The light/dark switch. The page follows the system until the reader chooses,
// and the choice is kept in this browser. It loads before the page is drawn, so
// that a page never shows in the wrong mode first.
{
  const key = "pcm-lang-mode"; // other sites share the storage of youdoof.github.io
  const root = document.documentElement;
  const systemDark = matchMedia("(prefers-color-scheme: dark)");
  /** @type {string | null} */
  let choice = null;

  const isDark = () => (choice ? choice === "dark" : systemDark.matches);

  function apply() {
    try {
      choice = localStorage.getItem(key) ?? choice;
    } catch {
      // The browser keeps nothing: the choice holds for this page.
    }
    if (choice === "light" || choice === "dark") {
      root.style.colorScheme = choice;
    } else {
      choice = null;
    }
    /** @type {HTMLButtonElement | null} */
    const button = document.querySelector("button.light-dark");
    if (button) {
      button.textContent = isDark() ? "Light mode" : "Dark mode";
      button.hidden = false;
    }
  }

  apply();
  document.addEventListener("DOMContentLoaded", () => {
    apply();
    document.querySelector("button.light-dark")?.addEventListener("click", () => {
      choice = isDark() ? "light" : "dark";
      try {
        localStorage.setItem(key, choice);
      } catch {
        // as above
      }
      apply();
    });
  });
  systemDark.addEventListener("change", apply);
  addEventListener("pageshow", apply); // Back shows the page as it was left
}
