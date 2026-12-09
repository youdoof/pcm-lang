package lint

import (
	"fmt"
	"slices"
	"strings"
)

const andOrGroupingMessage = "and and or have the same precedence, so PCM groups this condition from left to right. Add inner parentheses to make the grouping explicit."

const powerGroupingMessage = "PCM groups chained ** from left to right: 2**3**2 is (2**3)**2. Add parentheses to make the grouping explicit."

// extraExpressionFindings reports the extra-warning line-level expression
// checks. Like the default expression checks, lines whose quoting is
// unreliable stay silent, and a line whose parentheses do not close cleanly
// in either direction is skipped: the missing-closer line carries the
// unbalanced-parentheses error instead of an unreliable grouping warning,
// and a line with a surplus `)` is not reliable input for grouping either.
func extraExpressionFindings(lines []sourceLine) []Finding {
	var findings []Finding
	for _, line := range lines {
		if !line.wellQuoted {
			continue
		}
		scan := scanShape(line.maskedCode)
		if !scan.balanced {
			continue
		}
		if mixesLogicalOperators(scan.tokens) {
			findings = append(findings, Finding{line.number, Warning, andOrGroupingMessage})
		}
		if chainsPower(scan.tokens) {
			findings = append(findings, Finding{line.number, Warning, powerGroupingMessage})
		}
	}
	return findings
}

// caseTwinFindings reports a name that differs only in case from an earlier
// one: PCM names are case-sensitive, so the two spellings define separate
// parameters. The scan reuses the advisory's exact-case name notion —
// operand names and assignment targets, not call names or jump labels —
// reporting each new spelling once, at the later occurrence's line, against
// the first spelling of that name. Boolean literals stay out like the
// advisory's read exemptions. The message is deliberately neutral:
// case-distinct twins are legal, so it neither says error nor demands a fix.
func caseTwinFindings(lines []sourceLine) []Finding {
	var findings []Finding
	spellings := make(map[string][]string) // folded name -> distinct spellings in order
	for _, line := range lines {
		if !line.wellQuoted || isJumpLabel(line.text) {
			continue
		}
		scan := scanShape(line.maskedCode)
		for i, token := range scan.tokens {
			if token.kind != shapeName || isPCMKeyword(token.text) {
				continue
			}
			switch strings.ToLower(token.text) {
			case "true", "false", "pi":
				continue
			}
			if i == 1 && scan.tokens[0].kind == shapeName && strings.EqualFold(scan.tokens[0].text, "goto") {
				continue // a goto target is a label, not a parameter
			}
			if i+1 < len(scan.tokens) && scan.tokens[i+1].kind == shapeOpen {
				continue // a call name, which the advisory does not count as a read
			}
			folded := strings.ToLower(token.text)
			seen := spellings[folded]
			if len(seen) > 0 && seen[0] != token.text && !slices.Contains(seen, token.text) {
				findings = append(findings, Finding{
					Line:    line.number,
					Kind:    Warning,
					Message: fmt.Sprintf(caseTwinMessage, token.text, seen[0]),
				})
			}
			if !slices.Contains(seen, token.text) {
				spellings[folded] = append(seen, token.text)
			}
		}
	}
	return findings
}

const caseTwinMessage = "%s defines a separate parameter from %s; PCM names are case-sensitive."
