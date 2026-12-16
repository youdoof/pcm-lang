// Command docscheck asserts the document shape of the linter guide: every
// rule section names a finding kind from the fixed set and declares exactly
// one evidence statement, and the guide's check-name lines match the linter's
// check table one-to-one. Whether a label is adequate stays a review
// judgement; the checker asserts shape only. With --exe it also runs every
// guide example pair against that pcm-lint binary and fails on any pair whose
// output differs from the build's stdout.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"pcm-lang/internal/lint"
)

const unverifiedClause = "(not verified on an installed 2021 build)"

var (
	headingRe  = regexp.MustCompile(`^### (.+)$`)
	trailingRe = regexp.MustCompile(`\(([^()]*)\)\s*$`)
	kindRe     = regexp.MustCompile(`^[a-z]+$`)
	evidenceRe = regexp.MustCompile(`\*\*(?:Documented|Observed in CALYPSO|Linter-only):\*\*`)
)

// checkDocs parses a Markdown document and returns one failure per rule
// section that violates the shape contract. A "###" heading is a rule
// section when its trailing parenthetical is a bare kind word; the section
// body runs to the next heading. CRLF line endings read like LF.
func checkDocs(filename, doc string) []string {
	var failures []string
	lines := strings.Split(strings.ReplaceAll(doc, "\r\n", "\n"), "\n")
	for i := 0; i < len(lines); i++ {
		match := headingRe.FindStringSubmatch(lines[i])
		if match == nil {
			continue
		}
		title := match[1]
		paren := trailingRe.FindStringSubmatch(title)
		if paren == nil || !kindRe.MatchString(paren[1]) {
			continue
		}
		kind := paren[1]
		sectionLine := i + 1
		i++
		start := i
		for i < len(lines) && !strings.HasPrefix(lines[i], "##") {
			i++
		}
		body := strings.Join(lines[start:i], "\n")
		failures = append(failures, checkSection(filename, sectionLine, title, kind, body)...)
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
	case len(labels) == 0 && !strings.Contains(body, unverifiedClause):
		return []string{fmt.Sprintf("%s:%d: rule section %q declares no evidence (expected a **Documented:**, **Observed in CALYPSO:**, or **Linter-only:** label, or, without any such label, the clause %q)",
			filename, line, title, unverifiedClause)}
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
	exe := flag.String("exe", "", "pcm-lint binary to run the guide's example pairs against")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: docscheck [--exe PCM-LINT] GUIDE.md")
	}
	flag.Parse()
	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(2)
	}
	guide := flag.Arg(0)
	data, err := os.ReadFile(guide)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	doc := string(data)
	failures := checkDocs(guide, doc)
	failures = append(failures, checkNames(guide, doc, checkTable())...)
	if *exe != "" {
		abs, err := filepath.Abs(*exe)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		pairs, problems := examplePairs(doc)
		for _, problem := range problems {
			failures = append(failures, fmt.Sprintf("%s:%d: %s", guide, problem.Line, problem.Msg))
		}
		failures = append(failures, checkExamples(guide, pairs, runExe(abs))...)
		if len(failures) == 0 {
			fmt.Printf("%s: %d example pairs match the build\n", guide, len(pairs))
		}
	}
	for _, failure := range failures {
		fmt.Fprintln(os.Stderr, failure)
	}
	if len(failures) > 0 {
		os.Exit(1)
	}
}
