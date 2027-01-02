# The docs site

This folder builds the PCM Language Reference as a website, with Hugo and our own layouts. `make check-site` builds and tests it. `make serve-site` builds it and serves it at <http://127.0.0.1:8080/pcm-lang/>. Every push to `master` puts it online at <https://youdoof.github.io/pcm-lang/>, through `.github/workflows/deploy-site.yml`, which runs `make build-site` and no tests.

The language pages and the tool guides stay plain GitHub Markdown in their own folders. Hugo reads them in place through the mounts in `hugo.toml`. Never copy one here, and never add Hugo syntax to one.

These are on GitHub alone, and links to them lead there: `docs/reference/README.md` with the evidence rules, `docs/reference/keywords.md`, `docs/grammar.md` and `examples/`.

## Where things go

Give each page type and each concern its own files. The folders marked * are read whole, so a new file there needs no line anywhere else.

| Path | Holds |
| --- | --- |
| `hugo.toml` | settings and mounts |
| `content/` * | pages that only the site has, and `_content.gotmpl` files that make pages from data, such as the page of each function |
| `data/` * | data for the layouts. `functions.json` and `themes.json` are written by `make generate`. `functions.json` holds the facts of each function's page, with its "Read more" links, which come from the headings and the code of the Reference pages, its task and its warning, and the groups with their text, their tasks and their names without a page. `menu.toml` holds the entries of the side list: one with `list = true` lists the pages below its own, and the one with `groups = true` the groups of functions with their tasks, `evidence.toml` the wording of the badges |
| `layouts/baseof.html` | the frame of every page |
| `layouts/all.html` | a page made from one Markdown file, when its type has no layout |
| `layouts/<type>/` | the layout of one page type, such as `function/`. For the pages below one address, use its path: `layouts/tools/page.html` |
| `layouts/_markup/` | how one kind of Markdown element is printed: a link, a quotation and a table. A quotation that starts with `**Warning:**` is a warning box. A citation of the manual that fills a cell of a table shows its page alone |
| `layouts/_shortcodes/` | pieces that a page in `content/` puts in its text. From `functions.json`, `function-groups.html` lists the groups, `functions-a-to-z.html` every function with a page, and `functions-by-task.html` makes the overview of a group. `tasks.html` lists the groups with their tasks on the front page. `guides-list.html` lists the how-to guides, `full-examples.html` prints the section of the full examples, and `groove.html` draws the two measuring orders in a groove |
| `layouts/_partials/` | pieces that several layouts share, one file each |
| `assets/css/` * | `base.css` for colours and text, `frame.css` for the header, the side list, the contents list and the end of a page, and what lies above what, `code.css` for code, then one file for each page type or concern. They are joined in name order |
| `assets/js/` * | what a page can do with JavaScript, one file each: the copy buttons, closing the note of a badge with Esc, scrolling the side list to the page and narrowing it to what stands in the search box, playing the drawing of the groove. Each is a module that runs once the page is read |
| `assets/light-dark.js` | the light/dark switch. It runs before the page is drawn |
| `assets/images/` | the icon of the tab and the image of link previews |
| `social-preview.svg` | the source of `assets/images/social-preview.png`. After a change, export it at 1280×640, for example with `firefox --headless --window-size=1280,640 --screenshot` |
| `assets/search/` | the search. `settings.js` holds every setting, for the index and for the results; `box.js` is the search box, and `main.js` starts it. `layouts/_partials/search.html` prints it, on top of the side list and in the text of the front page. `baseof.html` loads the script |
| `content/reference/functions/_index.md` | the Functions page, `/reference/functions/`. Its groups and functions come from `functions.json`. `_content.gotmpl` beside it makes the overview of each group and the page of each function. Hugo does not render `docs/reference/function-groups.md` and `other-names.md`, which `make generate` reads |
| `content/reference/_index.md` | the start page of the language, with one line for each page. It stands for `docs/reference/README.md`: a link to that file leads here, but a link to one of its headings leads to GitHub |
| `content/guides/` * | the how-to guides and the full examples, one file each. `_index.md` is their start page |
| `content/tools/_index.md` | the start page of the tools |
| `content/_index.md` | the front page: its title asks a question, and the front matter names the site for the tab. `layouts/home.html` puts the search box first, which only a narrow window shows. Its `<body>` has the class `home` |
| `steps/` * | what happens to Hugo's output, in name order: `10-pcm-colours.js` first. A step's default export gets the folder of the built site. `90-search-index.js` must stay last: Pagefind reads the finished pages and writes `pagefind/` |
| `test/` * | `<subject>.test.js`, one for each page type or concern. The tests read the built site |
| `test/support/` | helpers for the tests: `readPage` returns a built page as a document, `openIndex` the search with the built index, `vocabularyRows` a row for each name in the function files and `other-names.md`, `groupTexts` the text of each group in `function-groups.md`, `groupTasks` its tasks with their functions, `groupAddress` the address of its overview, and `groupsIntro` its text about all of them, all read without the generator. `readLinks` checks the links of a built site, `buildVariant` builds a changed copy of the site, `liveGuides` holds the guides that no mark takes off, and `usedTooEarly` finds new words that a page uses before it explains them. `searches.js` holds what the tests of the search type |
| `pcm-colours.js` | colours one PCM script, with the VS Code grammar and `data/themes.json` |
| `build.js`, `serve.js` | the build and the local server |
| `offline/` | what turns the built site into the offline copy, and its tests. See [The offline copy](#the-offline-copy) |
| `hugo.js`, `hugo.sh` | `runHugo` runs Hugo on a site folder, and `hugo.sh` downloads the pinned one |

## Add a page

1. Mount its file in `hugo.toml`, below the comment of its group. A page that only the site has goes in `content/` and needs no mount. The page's address is its place under `content/`, and its title is its first heading: it needs no front matter, except a guide.
2. The menu lists it by itself when `data/menu.toml` names its address, as it does for every page of the site plan. A new guide needs no line there. `test/menu.test.js` fails for a page that is not in the menu, except `/why/`, which must stand on the front page. The page of a function stands under its task by itself. `plan` there holds the pages of the site plan, but for the functions and guides: add a new page to it.
3. `make check-docs` runs the scripts of a page in `content/` through both tools, and compares the output it shows. Mark each block that is not a script, as the comment at the top of `cmd/docscheck/published.go` describes, and start every block at column 0.
4. Links need no work. Write them as links between files of the repository, so that they work on GitHub too. `layouts/_markup/render-link.html` leads each to the page made from that file, or to the file on GitHub when the site has no such page. So a link moves onto the site once its page is mounted. The full address of a file on this repository's `master` works the same way, for a page that is also read outside GitHub. In `content/`, start the path at the root of the repository: `/docs/reference/parameters.md`.
5. A page made from data (a content adapter) must name the file it comes from in the parameter `source`. A link to a function's own file then leads to the function's page. The Functions page names their folder in its front matter, with a slash at the end, so links to `docs/reference/functions/` lead there. The overview of a group names its heading, as in `docs/reference/function-groups.md#cad`; links to that file lead to GitHub. A page that also stands for other files names them in `also`: links to `docs/reference/README.md` lead to the start page of the language. A link to a heading of such a file leads to the file on GitHub, because the page does not hold the heading.

**The frame.** From 60rem on, the side list stands beside the text, and from 80rem on the contents list too. On a narrower window the side list is a popover, which "Search and menu" opens, and the contents list a box above the text that opens with a click. All of this works without JavaScript.

**Move a page.** The site is public, so a link from another site to the old address must still work. A page made from a file of the Reference or a guide has no front matter, so Hugo's `aliases` cannot stand in that file. Give them from `hugo.toml` instead, with the page's new path:

```toml
[[cascade]]
aliases = ["/reference/old-name/"]
[cascade.target]
path = "/reference/new-name"
```

Hugo then writes a small page at the old address that sends the reader on. Nothing here uses this yet. The tests and the search read every page in `public/`: make both leave out such pages with the first one.

**Add a guide or a full example.** Put its file in `content/guides/`. The menu, `/guides/` and the front page read its front matter, and the front page leaves out the full examples:

```yaml
---
description: Keep one text file that gains a row for each part. # the line below the link, and in search engines
weight: 40 # its place in the lists, the lowest first; full examples come after the guides
full_example: true # only for a full example: it stands in the section "Full examples" of /guides/
draft: true # takes it off the site
---
```

**Take a guide off the site** with `draft: true`. Its file stays on GitHub, and `make check-docs` still checks its scripts. The menu, `/guides/` and the front page leave it out by themselves, and the section "Full examples" shows only when it has an entry. `make check-site` fails and names every other link that still leads to the guide: remove those. To bring the guide back, delete the line.

A tool guide needs a mount only. `layouts/tools/page.html` adds the line about the development version, and an index of check names when the guide has "Check name:" lines. The Notepad++ guide has no Markdown file: `content/tools/_content.gotmpl` makes it from `editors/notepadpp/INSTALL.txt`, so keep the form of its titles, steps and lists.

A layout of your own uses these pieces in `layouts/_partials/`:

| Piece | Gives |
| --- | --- |
| `title.html` | the title as plain text. `.Title` is empty for a page without front matter |
| `article.html` | the text of the page, title included, with badges and without comments for maintainers. Use it instead of `.Content` |
| `vocabulary-text.html` | a text of `functions.json`, such as a function's warning, with its links made right for any page. |
| `reference-links.html` | Markdown from `functions.json` whose links start at the root of the repository. `vocabulary-text.html` uses it |
| `badge.html` | the badge of an evidence label |
| `below-title.html` | the text of a page with something added right below its title |
| `without-comments.html` | HTML without the comments for maintainers |
| `describes.html` | "Describes CALYPSO 2021", for every page below `/reference/`. `all.html` adds it there, and `function-card.html` on the page of a function |
| `source.html` | the repo path of the page's source, for a link to GitHub |
| `repo-link.html` | the address for a repo path, with a heading if need be: a page of the site, or GitHub |
| `guides-list.html` | the guides or the full examples, as a Markdown list |
| `header.html`, `menu.html`, `contents.html`, `footer.html` | the frame. `baseof.html` prints them. `contents.html` gives nothing on the page of a function, or on a page with fewer than two headings |
| `menu-link.html`, `menu-group.html` | a link of the side list, marked on its own page, and a group of functions with its tasks |
| `function-card.html` | the card of a function: call forms, arguments, return value and evidence |
| `place.html` | where a page stands: its section in the menu, and its group of functions |
| `group-address.html` | the address of a group's overview |
| `function-link.html` | the name of a function as a link to its page |
| `functions-by-name.html` | the functions of `functions.json` by name. Use `partialCached` |
| `meta.html`, `description.html` | the title, description and image for link previews and search engines. The description is the front matter's `description`, a function's own, or the start of the first paragraph |

The tests check every page the site holds, so a new page is covered at once: links and anchors, those to files of this repository on GitHub included; heading anchors against GitHub's; menu, contents list, badges, and the case of the address.

## Search

Each page has a search box on top of the side list, and the key `/` leads to it. The front page has a second one in its text, for a narrow window, where the list is closed. Typing in the first does two things. `assets/js/menu.js` narrows the side list to the names that hold every word of the text; below the name of a group or a task that does, everything stays. Pagefind searches the pages in the reader's browser, and `assets/search/box.js` shows what it finds beside the list. Only the text in `<main>` is searched. A line that says the same on many pages goes into `excludeSelectors` in `assets/search/settings.js`. `baseof.html` marks the page of each undocumented function for the index, and the results say "(undocumented)" after its title.

`test/search.test.js` searches the built site as a browser does, and expects the page of each function first for its exact name. That does not depend on the texts of the pages or on a setting: `baseof.html` gives the index the name of each function, and `box.js` puts the page with that name before the other results. When another search disappoints, add it to `searches` in `test/support/searches.js` as one line: what the reader types, and the address that must come first. Then change the settings until all of them pass. When no setting helps, `data/search.toml` gives the words to the page.

## The offline copy

`make offline-copy TAG=vX.Y.Z` packs the site as `dist/pcm-lang-docs-offline-X.Y.Z.zip`, for a reader without an internet connection. They extract it and open `index.html`. `offline/build.js` makes the copy from `public/` and leaves `public/` as it is, so a new page needs no work there. A browser blocks modules, `fetch` and workers on `file://`, and an address there must name a file. So the copy differs from the live site in this:

- Each page starts with a banner, `offline/banner.css` and `banner.js`, which takes the place of the line about the development version on the tool guides. Its height counts in `--header`: a style that keeps clear of the header must use that variable.
- Links are relative and name a file, such as `../parameters/index.html#set-a-parameter`. `offline/address.js` makes both the links and the addresses that the search finds.
- Links to a file or folder of this repository on `master` lead to the release's tag. "Report a mistake" also sends the version.
- The modules are ordinary scripts. A new file in `assets/js/` becomes one by itself, but must not load anything with `fetch` or `import()`.
- `offline/search.js` takes the place of `assets/search/main.js`. It uses the live search box and settings and Pagefind's own code, unchanged. `offline/files.js` gives Pagefind its files from `pagefind/data.js`, which holds them as text.

The tests in `offline/test/` read the extracted copy: `files.test.js` without a browser, the others in Chrome or Chromium with no network. A new script or a new part of the frame that a reader uses gets a test in `use.test.js`. `make check-site` checks the types of all this, and runs none of it.

## Rules

- A Hugo warning fails the build.
- The files are plain JavaScript, and TypeScript checks their types: give a new function's parameters a JSDoc type. `npm run types` runs that check alone.
- A page can be read without JavaScript. A script adds what it needs itself, or shows an element that is `hidden` until then.
- The text of a page is at most 52rem wide. A page type that needs more sets `--main-width` on `main`.
- The header, the side list and the results of the search stay above the text: nothing in `main` gets a `z-index` over 1.
- Nothing loads from another site, and nothing sets a cookie. `test/frame.test.js` checks the pages, styles and scripts.
- Text takes its colour from `--text`, `--quiet`, `--link` or, for a warning, `--danger`, on `--page` or `--panel`. The marked entry of the side list turns this round: `--page` on `--link`. `test/contrast.test.js` checks that each pair reaches 4.5:1 in both modes.
- "Report a mistake" fills in the field `page` of `.github/ISSUE_TEMPLATE/mistake.yml`. Keep the file name and the id.
- A layout prints PCM as `<pre><code class="language-pcm">`, and the step colours it. Hugo itself colours nothing.
- Colours for light and dark mode use `light-dark()` in the CSS and follow `color-scheme` on `:root`. The colours of PCM code come from the shared palette only.
- Write the test first: it reads the page a visitor gets, so it needs a built site. After `npm run build`, run one with `node --test test/function-page.test.js`.
