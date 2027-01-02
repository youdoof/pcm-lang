// Every setting of the search. The build (steps/90-search-index.js) reads
// "pages" and "index", the search box (box.js), that of the offline copy
// (offline/search.js) and the tests read "ranking" and "shown". What is not set here is Pagefind's default.
//
// The options are those of Pagefind 1.6: https://pagefind.app/docs/ranking/
// and https://pagefind.app/docs/config-options/.

/** The pages to search: all but the front page, which only leads to others. */
export const pages = "*/**/*.html";

/** What of a page is searched. */
export const index = {
  // Its text alone: no header, menu, contents list or footer.
  rootSelector: "main",
  // Lines that say the same on many pages. The explanation of a badge has
  // data-pagefind-ignore in badge.html; its label is part of the text. A
  // selector with + or ~ matches nothing here.
  excludeSelectors: [
    ".describes", // "Describes CALYPSO 2021"
    ".development-version", // on the tool guides
    ".notation", // how to read a call form, on the function pages
    ".read-more", // on the function pages: headings of the pages they link to
  ],
};

/** The order of the results. */
export const ranking = {
  // The extra weight for words as long as the query (default 1). Pagefind also
  // finds words that begin with the query and the parts of names such as
  // getMaxActual, and by default "max" finds getMaxActual before max. No setting
  // puts every function first for its own name: "search" in box.js does that.
  termSimilarity: 5,
  // How much a long page loses against a short one (default 0.75). With the
  // default, the short card of a function with a loop index comes before Control
  // flow for "for loop".
  pageLength: 0.35,
};

/** How much the search box shows. */
export const shown = {
  pages: 10,
  sections: 3, // of each page
  delay: 150, // milliseconds after the last key
};
