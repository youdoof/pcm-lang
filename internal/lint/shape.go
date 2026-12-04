package lint

import "strings"

// Line-level shape checks on expressions. A shape check recognizes the literal
// form of a line — tokens, signs, and grouping structure — without evaluating
// values (see GLOSSARY.md, "shape check").

// expressionShapeFindings reports the unbalanced-parenthesis check on each
// well-quoted line. As everywhere in the shipped machinery, lines whose
// quoting is unreliable stay silent.
func expressionShapeFindings(lines []sourceLine) []Finding {
	var findings []Finding
	for _, line := range lines {
		if !line.wellQuoted {
			continue
		}
		if strings.Count(line.maskedCode, "(") != strings.Count(line.maskedCode, ")") {
			findings = append(findings, Finding{
				Line:    line.number,
				Kind:    Error,
				Message: "The parentheses on this line do not balance, so the expression is not evaluated. Close the parentheses.",
			})
		}
	}
	return findings
}
