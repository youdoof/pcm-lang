// Every setting of the search. The build (steps/90-search-index.js) reads
// "pages" and "index", the search box (box.js) and test/search.test.js read
// "ranking" and "shown". What is not set here is Pagefind's default.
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
    ".download", // on the example pages
    ".read-more", // on the function pages: headings of the pages they link to
  ],
};

/** The order of the results. */
export const ranking = {
  // The extra weight for function names. Pagefind also finds words that begin
  // with the query and the parts of names such as getMaxActual, and by default
  // "max" finds getMaxActual before max. This option favours words as long as
  // the query (default 1). With 3, two names still do not come first, and a
  // higher weight for titles or headings does not help.
  termSimilarity: 5,
};

/** How much the search box shows. */
export const shown = {
  pages: 10,
  sections: 3, // of each page
  delay: 150, // milliseconds after the last key
};
