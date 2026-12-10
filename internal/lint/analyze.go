// Package lint checks PCM source without executing it.
package lint

import (
	"sort"
	"strings"

	"pcm-lang/internal/syntax"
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

// Options selects which optional analyses Analyze runs. The default checks
// always run; the flags only switch optional analyses on, never off.
type Options struct {
	ExternalParams bool // run the opt-in external-parameter advisory
	ExtraWarnings  bool // run the extra warning checks: case-twin names, and/or mixing, chained **
	Verbose        bool // append coverage notes: lines read and skipped, blocks paired by kind, blocks dropped as uncertain
}

// Analyze returns findings in physical source line order and coverage notes in
// line order. Notes name each statement an optional analysis could not check;
// they never affect the exit status.
func Analyze(source string, options Options) ([]Finding, []string) {
	lines := sourceLines(source)
	parsed, _ := syntax.Parse(source)
	flowPass := newFlow(parsed)
	blocks, dropped := scanBlocks(lines)
	treeBlocks, malformedClosers := scanTreeBlocks(parsed, flowPass)
	findings := blockFindings(treeBlocks)
	findings = append(findings, unterminatedStringFindings(parsed)...)
	findings = append(findings, malformedHeaderFindings(parsed)...)
	findings = append(findings, malformedClosers...)
	findings = append(findings, caseElseFindings(lines, blocks)...)
	findings = append(findings, loopFindings(lines, blocks)...)
	findings = append(findings, assignmentFindings(parsed)...)
	findings = append(findings, stringIndexFindings(parsed)...)
	findings = append(findings, expressionShapeFindings(lines)...)
	findings = append(findings, conditionShapeFindings(lines)...)
	if options.ExtraWarnings {
		findings = append(findings, caseTwinFindings(lines)...)
		findings = append(findings, extraExpressionFindings(lines)...)
	}

	var notes []string
	if options.ExternalParams {
		if containsGoto(lines) {
			notes = []string{"External-parameter analysis was skipped because the script contains goto."}
		} else {
			advisories, coverage := externalParameterFindings(lines, blocks, parsed)
			findings = append(findings, advisories...)
			notes = coverage
		}
	}
	sort.SliceStable(findings, func(i, j int) bool {
		return findings[i].Line < findings[j].Line
	})
	if options.Verbose {
		notes = append(notes, coverageNotes(lines, blocks, dropped)...)
	}
	return findings, notes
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
