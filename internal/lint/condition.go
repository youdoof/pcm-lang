package lint

import "strings"

// conditionEqualsMessage states the defect and the fix. The runtime outcome
// of the shape is not supported by the manual or an observed build, so the
// message makes no runtime claim; the guide carries the unverified prose
// instead (docs/lint.md, "Single = in a condition").
const conditionEqualsMessage = "This condition uses a single = where PCM compares with ==. Replace = with ==."

// conditionShapeFindings reports conditions written with a single = where the
// comparison operators require ==: the condition of an if header, running
// from its leading if keyword to its then keyword, and the condition of an
// until closer or of an inline repeat header's until, running to the end of
// the line. As everywhere in the shipped machinery, lines whose quoting is
// unreliable stay silent.
func conditionShapeFindings(lines []sourceLine) []Finding {
	var findings []Finding
	for _, line := range lines {
		if !line.wellQuoted {
			continue
		}
		scan := scanShape(line.maskedCode)
		for _, start := range conditionStarts(scan.tokens) {
			if hasBareEquals(scan.tokens[start:]) {
				findings = append(findings, Finding{
					Line:    line.number,
					Kind:    Error,
					Message: conditionEqualsMessage,
				})
				break // one report per line, like the other line-level checks
			}
		}
	}
	return findings
}

// conditionStarts reports the token indexes where a condition begins: after
// the leading keyword when the line leads with if (whose condition the then
// keyword must close), until, or repeat (whose condition the until keyword
// must open).
func conditionStarts(tokens []shapeToken) []int {
	if len(tokens) == 0 || tokens[0].kind != shapeName {
		return nil
	}
	var starts []int
	switch strings.ToLower(tokens[0].text) {
	case "if":
		for i := 1; i < len(tokens); i++ {
			if tokens[i].kind == shapeName && strings.EqualFold(tokens[i].text, "then") {
				starts = append(starts, 1)
				break
			}
		}
	case "until":
		starts = append(starts, 1)
	case "repeat":
		for i := 1; i < len(tokens); i++ {
			if tokens[i].kind == shapeName && strings.EqualFold(tokens[i].text, "until") {
				starts = append(starts, i+1)
				break
			}
		}
	}
	return starts
}

// hasBareEquals reports whether the tokens hold a lone = operator with an
// operand before it. The tokenizer merges == into one token, so a lone = is
// exactly the shape the comparison operators do not include. A lone = that
// starts the condition has no left operand at all; the malformed-header
// checks own that shape, so the scan starts after the first token.
func hasBareEquals(tokens []shapeToken) bool {
	for i := 1; i < len(tokens); i++ {
		token := tokens[i]
		if token.kind == shapeOperator && token.text == "=" {
			return true
		}
	}
	return false
}
