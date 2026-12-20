package lint

import (
	"fmt"
	"strings"
)

// Quirk 93 (docs/grammar.md): a jump label whose text holds an = reads
// like an assignment but assigns nothing, in either label form.

const namedAssignmentLabelMessage = "This line is the jump label %s, so it assigns nothing. To assign, drop the colon."

const numberedAssignmentLabelMessage = "This line is the jump label %s, so it assigns nothing: a parameter name cannot start with a digit. To assign, use a target name that starts with a letter."

// assignmentShapedLabelFindings reports every label, at any depth, whose
// text holds an =, unless a goto anywhere in the script spells it exactly:
// that jump shows the label is meant.
func assignmentShapedLabelFindings(f *flow) []Finding {
	spelled := map[string]bool{}
	for _, g := range f.gotos {
		spelled[g.stmt.Label] = true
	}
	var findings []Finding
	for _, l := range f.labels {
		if !strings.Contains(l.stmt.Label, "=") || spelled[l.stmt.Label] {
			continue
		}
		message := namedAssignmentLabelMessage
		if l.stmt.Label == strings.TrimSpace(l.stmt.Text) {
			// A numbered label is the whole line; a named one drops its colon.
			message = numberedAssignmentLabelMessage
		}
		findings = append(findings, Finding{l.stmt.Line, Error, fmt.Sprintf(message, l.stmt.Label), CheckAssignmentShapedLabel})
	}
	return findings
}
