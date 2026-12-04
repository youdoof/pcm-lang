package lint

import "strings"

const (
	missingThenMessage      = "The if statement is missing its then."
	missingTestMessage      = "The selectCase statement is missing its test expression."
	missingConditionMessage = "The until statement is missing its condition."
	noCaseMessage           = "No case precedes this caseElse, so only the default can run. Add at least one case before caseElse."
)

// malformedHeaderFindings reports the three documented malformed header forms:
// an if header without then, a bare selectCase, and a bare until. Every other
// way a header line can fail blockBoundary's validity check stays ambiguous
// and silent: unterminated quoting, keyword casing, and a condition that
// begins with the assignment sign.
func malformedHeaderFindings(lines []sourceLine) []Finding {
	var findings []Finding
	for _, line := range lines {
		fields := strings.Fields(line.maskedCode)
		if len(fields) == 0 {
			continue
		}
		word, tail := fields[0], fields[1:]
		switch {
		case word == ifBlock.opening && line.wellQuoted && missingThen(tail, line.maskedCode):
			findings = append(findings, Finding{line.number, Error, missingThenMessage})
		case strings.EqualFold(word, selectBlock.opening) && len(tail) == 0:
			findings = append(findings, Finding{line.number, Error, missingTestMessage})
		case strings.EqualFold(word, repeatBlock.closing) && len(tail) == 0:
			findings = append(findings, Finding{line.number, Error, missingConditionMessage})
		}
	}
	return findings
}

// missingThen mirrors blockBoundary's then shape: the header must end with
// then, allowing the compact )then form. A then in other casing keeps the
// header's validity ambiguous, so it does not count as missing.
func missingThen(tail []string, maskedCode string) bool {
	if len(tail) >= 2 && tail[len(tail)-1] == "then" {
		return false
	}
	if strings.HasSuffix(maskedCode, ")then") {
		return false
	}
	if len(tail) >= 1 && strings.EqualFold(tail[len(tail)-1], "then") {
		return false
	}
	return !strings.HasSuffix(strings.ToLower(maskedCode), ")then")
}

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
