# Formatter corpus

Before-and-after pairs that pin what `pcm-fmt` writes, one pair per behavior.
`NAME.before.pcm` must format to exactly the bytes of `NAME.after.pcm`.

- The first line of a "before" is always
  `// lint-only fragment: pcm-fmt fixture, not a runnable PCM script.`
- Git leaves the files' bytes alone (`.gitattributes`), so line ends, a byte
  order mark and Windows-1252 text stay as written. Edit them with a tool that
  keeps CR LF.
- Pairs are synthetic. Real scripts never enter this tree.

`make corpus` runs `cmd/fmtcheck` over the pairs. It makes two more checks on
every "before" and on every fragment in [`tools/corpus/`](../corpus/):
formatting the output again changes nothing, and `pcm-lint` with both opt-in
analyses reports the same lines, kinds and check names before and after.
