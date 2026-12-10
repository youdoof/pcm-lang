package lint

import "strings"

const (
	missingThenMessage      = "The if statement is missing its then."
	missingTestMessage      = "The selectCase statement is missing its test expression."
	missingConditionMessage = "The until statement is missing its condition."
	noCaseMessage           = "No case precedes this caseElse, so only the default can run. Add at least one case before caseElse."
)

// caseElseFindings reports caseElse lines with no preceding case at the same
// nesting depth inside reliably paired selectCase blocks. Lines inside nested
// blocks belong to a deeper depth, so their case and caseElse lines belong to
// the nested block. Blocks the scan marks uncertain keep the shipped silence.
func caseElseFindings(lines []sourceLine, blocks []block) []Finding {
	var findings []Finding
	for _, selected := range blocks {
		if selected.kind != selectBlock || selected.closing.number == 0 {
			continue
		}
		seenCase := false
		for _, line := range lines {
			if line.number <= selected.opening.number {
				continue
			}
			if line.number >= selected.closing.number {
				break
			}
			if insideNestedBlock(blocks, selected, line.number) {
				continue
			}
			switch firstMarker(line.maskedCode) {
			case "case":
				seenCase = true
			case "caseelse":
				if !seenCase {
					findings = append(findings, Finding{line.number, Error, noCaseMessage})
				}
			}
		}
	}
	return findings
}

// firstMarker returns the folded first word of masked code, or "" when the
// line has no words. Keyword casing mirrors blockBoundary, which folds the
// select family's spellings.
func firstMarker(maskedCode string) string {
	fields := strings.Fields(maskedCode)
	if len(fields) == 0 {
		return ""
	}
	return strings.ToLower(fields[0])
}

func insideNestedBlock(blocks []block, outer block, number int) bool {
	for _, other := range blocks {
		if other.opening.number > outer.opening.number && other.closing.number != 0 &&
			other.opening.number < number && number < other.closing.number {
			return true
		}
	}
	return false
}
