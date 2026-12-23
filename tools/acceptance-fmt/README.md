# pcm-fmt CLI acceptance suite

Cases that pin the command line of `pcm-fmt`: standard output, standard error,
exit status, and which files a run changes. The runner, the manifest format and
the placeholders are those of [`tools/acceptance/`](../acceptance/README.md).
`stdin` feeds a case standard input, and `expect_files` names the files a run
changes and what they hold afterwards; any other change to the run directory
fails the case.

```sh
make release-smoke
go run ./cmd/acceptcheck --exe /path/to/pcm-fmt --manifest tools/acceptance-fmt/manifest.json
```
