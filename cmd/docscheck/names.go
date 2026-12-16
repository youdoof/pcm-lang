package main

import (
	"fmt"
	"regexp"
	"strings"
)

// nameLineRe is the one form a guide check-name line takes (ADR 0003): its
// own paragraph, first under the heading of the section it names.
var nameLineRe = regexp.MustCompile("^Check name: `([^`]*)`$")

// namedSection is a heading that carries a check-name line.
type namedSection struct {
	line    int // the name line's line number
	heading string
	name    string
}

// checkNames returns one failure per broken check-name contract: every rule
// section carries exactly one name line, first under its heading; the guide's
// names and the code's table match one-to-one; and a named section with
// example pairs shows its own name in at least one output block, so a name
// cannot sit under the wrong section. CRLF line endings read like LF.
func checkNames(filename, doc string, table []string) []string {
	doc = strings.ReplaceAll(doc, "\r\n", "\n")
	lines := strings.Split(doc, "\n")
	var failures []string
	fail := func(line int, format string, args ...any) {
		failures = append(failures, fmt.Sprintf("%s:%d: ", filename, line)+fmt.Sprintf(format, args...))
	}

	var named []namedSection
	heading, headingLine, isRule := "", 0, false
	sawName, firstParagraph := false, false
	closeSection := func() {
		if isRule && !sawName {
			fail(headingLine, "rule section %q has no check name line (expected \"Check name: `name`\" first under the heading)", heading)
		}
	}
	for i, line := range lines {
		if strings.HasPrefix(line, "#") {
			closeSection()
			heading, headingLine = strings.TrimLeft(line, "# "), i+1
			isRule = false
			if strings.HasPrefix(line, "### ") {
				paren := trailingRe.FindStringSubmatch(heading)
				isRule = paren != nil && kindRe.MatchString(paren[1])
			}
			sawName, firstParagraph = false, true
			continue
		}
		if strings.TrimSpace(line) == "" {
			continue
		}
		if match := nameLineRe.FindStringSubmatch(line); match != nil {
			if !firstParagraph || sawName {
				fail(i+1, "check name line must come first under its heading, once: %q", line)
			} else {
				named = append(named, namedSection{i + 1, heading, match[1]})
				sawName = true
			}
		}
		firstParagraph = false
	}
	closeSection()

	inTable := make(map[string]bool, len(table))
	for _, name := range table {
		inTable[name] = true
	}
	inGuide := make(map[string]bool, len(named))
	for _, section := range named {
		if inGuide[section.name] {
			fail(section.line, "check name `%s` names more than one section", section.name)
			continue
		}
		inGuide[section.name] = true
		if !inTable[section.name] {
			fail(section.line, "check name `%s` is not in the check table", section.name)
		}
	}
	for _, name := range table {
		if !inGuide[name] {
			failures = append(failures, fmt.Sprintf("%s: check name `%s` has no guide section", filename, name))
		}
	}

	pairs, _ := examplePairs(doc)
	for _, section := range named {
		shown, any := false, false
		for _, pair := range pairs {
			if strings.TrimLeft(pair.Section, "# ") != section.heading {
				continue
			}
			any = true
			for _, out := range strings.Split(pair.Output, "\n") {
				if strings.HasSuffix(out, " ["+section.name+"]") {
					shown = true
				}
			}
		}
		if any && !shown {
			fail(section.line, "no example in this section prints [%s]; a check's own examples show its name", section.name)
		}
	}
	return failures
}
