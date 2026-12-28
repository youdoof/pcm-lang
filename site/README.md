# The docs site

This folder builds the PCM Language Reference as a website, with Hugo and our own layouts. `make check-site` builds and tests it. `make serve-site` builds it and serves it at <http://127.0.0.1:8080/pcm-lang/>. Nothing is published yet.

The Reference, the guides and the examples stay plain GitHub Markdown in their own folders. Hugo reads them in place through the mounts in `hugo.toml`. Never copy one here, and never add Hugo syntax to one.

## Where things go

Give each page type and each concern its own files. The folders marked * are read whole, so a new file there needs no line anywhere else.

| Path | Holds |
| --- | --- |
| `hugo.toml` | settings and mounts |
| `content/` * | pages that only the site has, and `_content.gotmpl` files that make pages from data |
| `data/` * | data for the layouts. `functions.json` and `themes.json` are written by `make generate` |
| `layouts/baseof.html` | the frame of every page |
| `layouts/<type>/` | the layout of one page type, such as `function/` |
| `layouts/_partials/` | pieces that several layouts share, one file each |
| `assets/css/` * | `base.css` for the frame, `code.css` for code, then one file for each page type or concern. They are joined in name order |
| `steps/` * | what happens to Hugo's output, in name order: `10-pcm-colours.js` first. A step's default export gets the folder of the built site. A search index must come last |
| `test/` * | `<subject>.test.js`, one for each page type or concern. The tests read the built site |
| `test/support/` | helpers for the tests: `readPage` returns a built page as a document |
| `pcm-colours.js` | colours one PCM script, with the VS Code grammar and `data/themes.json` |
| `build.js`, `serve.js`, `hugo.sh` | the build, the local server, and the download of the pinned Hugo |

## Rules

- A Hugo warning fails the build.
- A layout prints PCM as `<pre><code class="language-pcm">`, and the step colours it. Hugo itself colours nothing.
- Colours for light and dark mode use `light-dark()` in the CSS and follow `color-scheme` on `:root`. The colours of PCM code come from the shared palette only.
- Write the test first: it reads the page a visitor gets, so it needs a built site. After `npm run build`, run one with `node --test test/function-page.test.js`.
