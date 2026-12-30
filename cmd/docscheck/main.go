// Command docscheck checks the two user guides and the published examples
// against the code, and the published pages against the rules of evidence.
//
// For the linter guide it asserts the document shape: every
// rule section names a finding kind from the fixed set and declares exactly
// one evidence statement, the guide's check-name lines match the linter's
// check table one-to-one, and each code block's tag says whether it is a
// script, output or a command. Whether a label is adequate stays a review
// judgement; the checker asserts shape only. With --exe it also runs every
// guide example pair against that pcm-lint binary and fails on any pair whose
// output differs from the build's stdout.
//
// For the formatter guide, chosen with --fmt, it runs every example against
// that pcm-fmt binary and fails on any difference in the formatted script or
// the notes, and on any script in the guide that is not part of an example.
//
// With both --exe and --fmt it checks the published examples in the given
// directories: pcm-fmt must leave each script as it is, with no note that no
// marker accounts for, and pcm-lint must find only what the script's markers
// name and print what a block marked as its output shows. See published.go for
// the markers.
//
// With --pages it checks every page of the docs site: run dates, build numbers,
// labels and the links to the evidence files. See pages.go for the rules.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"pcm-lang/internal/lint"
	"pcm-lang/internal/markdown"
	"pcm-lang/internal/vocabulary"
)

var (
	trailingRe = regexp.MustCompile(`\(([^()]*)\)\s*$`)
	kindRe     = regexp.MustCompile(`^[a-z]+$`)
	evidenceRe = regexp.MustCompile(`\*\*` + oneOf(ruleLabels...) + `:\*\*`)
	// notVerifiedRe finds the marker at the start of a paragraph or a bullet.
	notVerifiedRe = regexp.MustCompile(`(?m)^ *(?:- )?\*\*` + vocabulary.NotVerified + `:\*\*`)
)

// ruleLabels are the evidence labels that a rule section can carry.
var ruleLabels = []vocabulary.Label{vocabulary.Documented, vocabulary.Observed, vocabulary.KnownFromUse, vocabulary.LinterOnly}

// oneOf returns a pattern that matches each of the labels.
func oneOf(labels ...vocabulary.Label) string {
	names := make([]string, len(labels))
	for i, label := range labels {
		names[i] = regexp.QuoteMeta(string(label))
	}
	return `(?:` + strings.Join(names, "|") + `)`
}

// checkDocs parses a Markdown document and returns one failure per rule
// section that violates the shape contract. A "###" heading is a rule
// section when its trailing parenthetical is a bare kind word; the section
// body runs to the next heading that is not smaller. CRLF line endings read
// like LF.
func checkDocs(filename, doc string) []string {
	var failures []string
	for _, unit := range markdown.Units(doc) {
		title := unit[0].Heading
		paren := trailingRe.FindStringSubmatch(title)
		if unit[0].Level != 3 || paren == nil || !kindRe.MatchString(paren[1]) {
			continue
		}
		var body []string
		for _, section := range unit {
			for _, line := range section.Lines {
				body = append(body, line.Text)
			}
		}
		failures = append(failures, checkSection(filename, unit[0].Line, title, paren[1], strings.Join(body, "\n"))...)
	}
	return failures
}

func checkSection(filename string, line int, title, kind, body string) []string {
	if kind != "error" && kind != "warning" {
		return []string{fmt.Sprintf("%s:%d: rule section %q names a finding kind outside error|warning: %q",
			filename, line, title, kind)}
	}
	labels := evidenceRe.FindAllString(body, -1)
	switch {
	case len(labels) > 1:
		return []string{fmt.Sprintf("%s:%d: rule section %q declares %d evidence labels; at most one is allowed",
			filename, line, title, len(labels))}
	case len(labels) == 0 && !notVerifiedRe.MatchString(body):
		return []string{fmt.Sprintf("%s:%d: rule section %q declares no evidence (expected a **Documented:**, **Observed in CALYPSO:**, **Known from use:**, or **Linter-only:** label, or, without any such label, a statement that starts with **Not verified:**)",
			filename, line, title)}
	}
	return nil
}

// checkTable returns the linter's check names: the table the guide's name
// lines are gated against (ADR 0003).
func checkTable() []string {
	table := make([]string, len(lint.Checks))
	for i, check := range lint.Checks {
		table[i] = string(check)
	}
	return table
}

func main() {
	lintExe := flag.String("exe", "", "pcm-lint binary to run the linter guide's example pairs, or the published examples, against")
	fmtExe := flag.String("fmt", "", "pcm-fmt binary to run the formatter guide's examples, or the published examples, against")
	root := flag.String("pages", "", "the repository's root folder, to check the pages of the docs site against the rules of evidence")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: docscheck [--exe PCM-LINT] LINTER-GUIDE.md\n       docscheck --fmt PCM-FMT FORMATTER-GUIDE.md\n       docscheck --exe PCM-LINT --fmt PCM-FMT DIRECTORY...\n       docscheck --pages ROOT")
	}
	flag.Parse()
	if *root != "" && flag.NArg() == 0 && *lintExe+*fmtExe == "" {
		failures, matched, err := checkPages(*root)
		if err != nil {
			fatal(err)
		}
		report(failures, matched)
		return
	}
	published := *lintExe != "" && *fmtExe != ""
	if *root != "" || flag.NArg() == 0 || flag.NArg() > 1 && !published {
		flag.Usage()
		os.Exit(2)
	}
	if published {
		report(checkPublished(flag.Args(), publishedTools{lint: runLint(absolute(*lintExe)), format: runFormat(absolute(*fmtExe))}))
		return
	}
	guide := flag.Arg(0)
	data, err := os.ReadFile(guide)
	if err != nil {
		fatal(err)
	}
	var failures []string
	var matched string
	if *fmtExe != "" {
		failures, matched = checkFormatGuide(guide, string(data), runFormat(absolute(*fmtExe)))
	} else {
		failures, matched = checkLintGuide(guide, string(data), *lintExe)
	}
	report(failures, matched)
}

// report prints the failures and exits with 1, or prints matched if there are
// none.
func report(failures []string, matched string) {
	for _, failure := range failures {
		fmt.Fprintln(os.Stderr, failure)
	}
	if len(failures) > 0 {
		os.Exit(1)
	}
	fmt.Print(matched)
}

// checkLintGuide returns the linter guide's failures, and the line to print
// when there are none. Without a binary it runs no example.
func checkLintGuide(guide, doc, exe string) (failures []string, matched string) {
	failures = append(checkDocs(guide, doc), checkNames(guide, doc, checkTable())...)
	failures = append(failures, problemLines(guide, tagProblems(doc))...)
	if exe == "" {
		return failures, ""
	}
	pairs, problems := examplePairs(doc)
	failures = append(failures, problemLines(guide, problems)...)
	failures = append(failures, checkExamples(guide, pairs, runLint(absolute(exe)))...)
	return failures, fmt.Sprintf("%s: %d example pairs match the build\n", guide, len(pairs))
}

func problemLines(guide string, problems []blockProblem) []string {
	var lines []string
	for _, problem := range problems {
		lines = append(lines, fmt.Sprintf("%s:%d: %s", guide, problem.Line, problem.Msg))
	}
	return lines
}

func absolute(path string) string {
	abs, err := filepath.Abs(path)
	if err != nil {
		fatal(err)
	}
	return abs
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(2)
}
