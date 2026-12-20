// Package lint checks PCM source without executing it.
package lint

import (
	"sort"

	"pcm-lang/internal/syntax"
)

type FindingKind string

const (
	Error    FindingKind = "error"
	Warning  FindingKind = "warning"
	Advisory FindingKind = "advisory"
)

// Finding is one reported defect. Check names the guide section that
// explains it, and every finding carries one (ADR 0003).
type Finding struct {
	Line    int
	Kind    FindingKind
	Message string
	Check   Check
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
	parsed, _ := syntax.Parse(source)
	fl := newFlow(parsed)
	treeBlocks, malformedClosers, dropped := scanTreeBlocks(parsed)
	findings := blockFindings(treeBlocks)
	findings = append(findings, unterminatedStringFindings(parsed)...)
	findings = append(findings, malformedHeaderFindings(parsed)...)
	findings = append(findings, malformedClosers...)
	findings = append(findings, quirkFindings(parsed, fl)...)
	findings = append(findings, forHeaderSplitFindings(parsed)...)
	findings = append(findings, caseElseFindings(fl)...)
	findings = append(findings, loopFindings(parsed, fl)...)
	findings = append(findings, reversedForRangeFindings(parsed)...)
	findings = append(findings, assignmentFindings(parsed)...)
	findings = append(findings, statementSplitFindings(parsed)...)
	findings = append(findings, mergedOperatorFindings(parsed)...)
	findings = append(findings, decimalCommaFindings(parsed)...)
	findings = append(findings, stringIndexFindings(parsed)...)
	findings = append(findings, quotedBracketFindings(parsed)...)
	findings = append(findings, functionDefinitionFindings(parsed)...)
	findings = append(findings, fractionalIndexFindings(parsed)...)
	findings = append(findings, expressionShapeFindings(parsed)...)
	findings = append(findings, signAfterOperatorFindings(parsed)...)
	findings = append(findings, misplacedNotFindings(parsed)...)
	findings = append(findings, gluedLogicalWordFindings(parsed)...)
	findings = append(findings, indexShapeFindings(parsed)...)
	findings = append(findings, textOperandFindings(parsed)...)
	findings = append(findings, numberSpellingFindings(parsed)...)
	findings = append(findings, digitLedOperandFindings(parsed)...)
	findings = append(findings, conditionShapeFindings(parsed)...)
	findings = append(findings, callNameFindings(parsed)...)
	findings = append(findings, miscasedIfWordFindings(parsed)...)
	findings = append(findings, labelReachabilityFindings(parsed, fl)...)
	findings = append(findings, assignmentShapedLabelFindings(fl)...)
	if options.ExtraWarnings {
		findings = append(findings, caseTwinFindings(parsed)...)
		findings = append(findings, extraExpressionFindings(parsed)...)
		findings = append(findings, extraQuirkFindings(parsed)...)
	}

	var notes []string
	if options.ExternalParams {
		advisories, coverage := externalParameterFindings(parsed, fl)
		findings = append(findings, advisories...)
		notes = coverage
	}
	sort.SliceStable(findings, func(i, j int) bool {
		return findings[i].Line < findings[j].Line
	})
	if options.Verbose {
		notes = append(notes, coverageNotes(parsed, treeBlocks, dropped)...)
	}
	return findings, notes
}
