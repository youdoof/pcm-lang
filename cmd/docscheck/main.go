// Command docscheck asserts the document shape of the linter guide: every
// rule section names a finding kind from the fixed set and declares exactly
// one evidence statement. Whether a label is adequate stays a review
// judgement; the checker asserts shape only.
package main

import (
	"fmt"
	"os"
	"regexp"
	"strings"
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
// body runs to the next heading.
func checkDocs(filename, doc string) []string {
	var failures []string
	lines := strings.Split(doc, "\n")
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

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "Usage: docscheck GUIDE.md")
		os.Exit(2)
	}
	doc, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	failures := checkDocs(os.Args[1], string(doc))
	for _, failure := range failures {
		fmt.Fprintln(os.Stderr, failure)
	}
	if len(failures) > 0 {
		os.Exit(1)
	}
}
