package lint

const andOrGroupingMessage = "and and or have the same precedence, so PCM groups this condition from left to right. Add inner parentheses to make the grouping explicit."

const powerGroupingMessage = "PCM groups chained ** from left to right: 2**3**2 is (2**3)**2. Add parentheses to make the grouping explicit."

// extraExpressionFindings reports the extra-warning line-level expression
// checks. Like the default expression checks, lines whose quoting is
// unreliable stay silent, and an unbalanced line carries the A4 error
// instead of an unreliable grouping warning.
func extraExpressionFindings(lines []sourceLine) []Finding {
	var findings []Finding
	for _, line := range lines {
		if !line.wellQuoted {
			continue
		}
		tokens, balanced := scanShape(line.maskedCode)
		if !balanced {
			continue
		}
		if mixesLogicalOperators(tokens) {
			findings = append(findings, Finding{line.number, Warning, andOrGroupingMessage})
		}
		if chainsPower(tokens) {
			findings = append(findings, Finding{line.number, Warning, powerGroupingMessage})
		}
	}
	return findings
}
