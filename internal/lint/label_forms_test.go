package lint

import "testing"

// TestLabelForms pins the parser's label reading, the reference's two
// forms: a numbered label is one blank-free token starting with a digit,
// whatever follows; a named label is one word before the line's only colon,
// its last character, with no ( before it. A goto reaches either by its
// exact text, and no check reads a label line as an operand or a command.
func TestLabelForms(t *testing.T) {
	const commandLineMessage = `This command line does not form one expression. Write one expression, such as a call like message("ready").`
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{"a digit-led token with letters is a numbered label",
			"goto 5KM\ncount = 1\n5KM\n", nil},
		{"one word holding = before a final colon is a named label",
			"goto i=5\ncount = 1\ni=5:\n", nil},
		{"a blank before the colon is dropped from the label text",
			"goto i=5\ncount = 1\ni=5 :\n", nil},
		{"a bracket or operator in the word keeps the named label",
			"a[1]:\na+b:\nx.y:\n", nil},
		{"a named label is never scanned for grouping",
			"a[1:\ndone):\n", nil},
		{"a numbered label in a for body is no index reassignment (row 66)",
			"for i = 1 to 3\n5i=2\nnext i\n", []Finding{{2, Error, "This line is the jump label 5i=2, so it assigns nothing: a parameter name cannot start with a digit. To assign, use a target name that starts with a letter.", CheckAssignmentShapedLabel}}},
		{"a ( before the colon keeps the command-line reading",
			"f(a):\n", []Finding{{1, Error, commandLineMessage, CheckMalformedValue}}},
		{"a colon that is not last keeps the command-line reading",
			"goto a:b\na:b\n", []Finding{{1, Error, "This goto names a:b, but no label in the script has that text. Add the label at the top level, or correct the destination.", CheckUnknownLabel}}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			findings, _ := Analyze(test.source, Options{ExtraWarnings: true})
			checkFindings(t, findings, test.want)
		})
	}
}
