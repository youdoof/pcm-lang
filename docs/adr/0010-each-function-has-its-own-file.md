# Each function's facts live in its own file

The linter, the editors, the lexer and the docs site all take what they know
about the built-in functions from the same source. It used to be one large
table, which had no room for argument types and return values. Each function
that has a page on the docs site now has one Markdown file,
`docs/reference/functions/<name>.md`, with a YAML block for the facts and the
example, a common mistake and notes below it. `cmd/catalogen` generates from these files what
each of the others needs.

## Considered Options

- **One table for all functions.** Rejected. A cell cannot hold a list of
  arguments, and long rows are hard to edit.
- **A data file beside each page.** Rejected. It means two files per function
  that can drift apart.
- **A YAML library.** Rejected. `make verify` needs only Go and Bash, and a
  library would have to be downloaded.

## Consequences

- Our own reader takes only the few YAML shapes these files use, and refuses the
  rest.
- Names without a page are in `docs/reference/other-names.md`.
