# Shared highlighting samples and palette

What every PCM highlighter in this repository must agree on: which token gets
which class, and which colour a class has. Each highlighter's own test reads
these files.

```
tools/highlight/
├── classes.go             the token classes, the one list of them in Go
├── functions.go           the class of each row of the built-in functions page
├── words.go               the class of each word and symbol of the keywords page
├── samples.go             the Go reader of the samples, strict about their form
├── palette.json           a light and a dark colour for each class
└── samples/
    ├── <name>.pcm         a sample
    └── <name>.tokens      the tokens every highlighter must find in it
```

## Samples

The samples are synthetic, written for this folder. They show shapes a
highlighter must get right, broken ones included, so never run one in CALYPSO.
Each starts with the line `// highlighting sample: not a runnable PCM script.`

| Sample | Shows |
| --- | --- |
| `comments` | a comment starts at the first `//`, even inside quotes |
| `strings` | doubled quotes, an unclosed string, a letter outside ASCII |
| `numbers` | decimals, a leading sign, `1e-5`, names that start with a digit |
| `operators` | every operator symbol, the longest match first |
| `words` | word operators and built-in values, alone and inside longer names |
| `loops` | loop keywords, also outside their usual place |
| `conditions` | condition keywords |
| `casing` | only the documented spelling has a class |
| `functions` | a function name counts only directly before `(` |
| `undocumented-functions` | undocumented functions, and the names that look like them |
| `attributes` | names after a dot, listed or not |
| `labels` | jump labels, which are optional, and lines that are none |
| `plain` | brackets, commas, a misspelt word, an empty line |

A sample is UTF-8 without a byte order mark. Its lines end in CR LF on every
machine (`.gitattributes`), because that is the line end CALYPSO reads. A line
end belongs to no token.

## Token lists

A `.tokens` file is UTF-8 with LF line ends on every machine. Skip empty lines
and lines that start with `#`. Every other line is one token, its fields
separated by one tab:

```
line    column    text    class    [optional]
```

- **line** counts from 1. Empty lines count.
- **column** counts from 1, in characters: Unicode code points, not bytes. A
  tab is one character. No sample holds a character above U+FFFF, so UTF-16
  units, which JavaScript counts, give the same number. In Go, convert the line
  to `[]rune` first. For a zero-based position, subtract 1.
- **text** is exactly what the sample holds there. It never holds a tab, and
  nothing in it is quoted or escaped: split the line at the tabs and do not use
  a CSV reader.
- **class** is a class name from `palette.json`.
- **optional** is the word `optional` or absent.

Tokens stand in the order of the sample. The list is complete: **anything it
does not name must be plain**, white space apart. No token is listed as `plain`.

An optional token is a jump label. A highlighter without that class gives it
the class `parameter`, and that passes.

A highlighter may cut a token into smaller pieces of the same class, such as
the quote marks of a string. So compare the class of each character, not the
pieces. Where a highlighter cannot follow the list, its test names that
shortfall, and any other difference fails.

## Changing a sample

Write the expected tokens by hand from the rule, before any highlighter runs.
When a test disagrees with a list, decide by the rule, not by the output of the
highlighter.

`make verify` compares every list with the linter's lexer and the vocabulary
pages in [`docs/reference/`](../../docs/reference/). That test,
[`highlight_test.go`](../../internal/syntax/highlight_test.go), also names the
places where highlighting differs from the linter on purpose.

## Palette

`palette.json` holds one light and one dark colour for each class, and the two
backgrounds they are meant for. `underline` marks a class that is also
underlined where the surface allows it. Every colour reaches a contrast of
4.5:1 on its background; a Go test checks that. The colours are based on those
of the CALYPSO PCM editor. This is not an official ZEISS product.
