// Package lint checks PCM source without executing it.
package lint

import (
	"sort"
	"strings"
)

type FindingKind string

const (
	Error    FindingKind = "error"
	Warning  FindingKind = "warning"
	Advisory FindingKind = "advisory"
)

type Finding struct {
	Line    int
	Kind    FindingKind
	Message string
}

// Analyze returns findings in physical source line order and an optional coverage note.
func Analyze(source string, externalParams bool) ([]Finding, string) {
	lines := sourceLines(source)
	blocks := findBlocks(lines)
	findings := blockFindings(blocks)
	findings = append(findings, unterminatedStringFindings(lines)...)
	findings = append(findings, assignmentFindings(lines)...)
	findings = append(findings, stringIndexFindings(lines)...)

	var note string
	if externalParams {
		if containsGoto(lines) {
			note = "External-parameter analysis was skipped because the script contains goto."
		} else {
			advisories, coverage := externalParameterFindings(lines, blocks)
			findings = append(findings, advisories...)
			note = coverage
		}
	}
	sort.SliceStable(findings, func(i, j int) bool {
		return findings[i].Line < findings[j].Line
	})
	return findings, note
}

func containsGoto(lines []sourceLine) bool {
	const prefix = "goto"
	for _, line := range lines {
		// PCM requires text after the folded prefix but no word boundary.
		if len(line.maskedCode) > len(prefix) && strings.EqualFold(line.maskedCode[:len(prefix)], prefix) {
			return true
		}
	}
	return false
}
