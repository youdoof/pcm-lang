package lint

// unterminatedStringFindings reports lines whose quoting does not close. After
// the comment cut at the first //, a string containing // loses its closing
// quote along with the rest of the line, so masking produces the same
// odd-quote state for that trap.
func unterminatedStringFindings(lines []sourceLine) []Finding {
	var findings []Finding
	for _, line := range lines {
		if line.wellQuoted {
			continue
		}
		findings = append(findings, Finding{
			Line:    line.number,
			Kind:    Error,
			Message: "This string literal has no closing quote.",
		})
	}
	return findings
}
