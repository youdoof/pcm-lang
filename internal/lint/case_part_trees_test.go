package lint

import (
	"fmt"
	"testing"
)

// caseLines wraps match lines in a selection on a, each case with a body.
func caseLines(cases ...string) string {
	source := "a = 1\nn = 2\nselectCase a\n"
	for _, c := range cases {
		source += c + "\nx = 1\n"
	}
	return source + "endSelect\n"
}

// TestCasePartTreesKeepFindings pins the case-line findings the masked line
// scan gave before the match parts were parsed into trees: moving the
// expression checks onto the part trees keeps every one, with -x on. Case
// lines start on line 4.
func TestCasePartTreesKeepFindings(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{"an is tail mixing a comparison with -", caseLines("case is > n - 1"),
			[]Finding{{4, Warning, comparisonAdditiveMessage}}},
		{"an is tail with a second comparison", caseLines("case is > 1 + 2 < 3"),
			[]Finding{{4, Warning, comparisonAdditiveMessage}}},
		{"a range upper bound with - is silent here", caseLines("case 1 to n - 1"), nil},
		{"and with or in an is tail", caseLines("case is > a and b or c"),
			[]Finding{{4, Warning, andOrGroupingMessage}}},
		{"chained power in a value", caseLines("case 2**3**2"),
			[]Finding{{4, Warning, powerGroupingMessage}}},
		{"a quoted index in a value", caseLines(`case a["k"]`),
			[]Finding{{4, Error, "The index is a string literal, not a number; this access reports an internal evaluation error. Use the number without quotes."}}},
		{"a quoted index in a range bound", caseLines(`case 1 to a["k"]`),
			[]Finding{{4, Error, "The index is a string literal, not a number; this access reports an internal evaluation error. Use the number without quotes."}}},
		{"a fractional index in a value", caseLines("case a[1.5]"),
			[]Finding{{4, Warning, "The index is the fractional number 1.5; use an integer literal or a parameter with an integer value for the index."}}},
		{"a comparison mixed with + in a value", caseLines("case 1 < 2 + 3"),
			[]Finding{{4, Warning, comparisonAdditiveMessage}}},
		{"a comparison in the second part", caseLines("case 1 to 2, a < b + 1"),
			[]Finding{{4, Warning, comparisonAdditiveMessage}}},
		{"an unclosed group", caseLines("case (1 + 2"),
			[]Finding{{4, Error, unbalancedParenthesesMessage}}},
		{"a surplus closer", caseLines("case 1)"),
			[]Finding{{4, Warning, surplusCloserMessage}}},
		{"a case twin", caseLines("case A"),
			[]Finding{{4, Warning, fmt.Sprintf(caseTwinMessage, "A", "a")}}},
		{"a twin in a range bound", caseLines("case 1 to N"),
			[]Finding{{4, Warning, fmt.Sprintf(caseTwinMessage, "N", "n")}}},
		{"to inside quotes", caseLines(`case "a to b"`), nil},
		{"is with no comparison after it", caseLines("case is 5"), nil},
		{"a name starting with to", caseLines("case Toto"), nil},
		{"a name holding is", caseLines("case list"), nil},
		// An is the part does not lead, or a second is, leaves the part
		// unparsed, so the line keeps the scan.
		{"is after other text", caseLines("case a is > 1 + 2"),
			[]Finding{{4, Warning, comparisonAdditiveMessage}}},
		{"two is words", caseLines("case is > 1 is 2 - 1 < 3"),
			[]Finding{{4, Warning, comparisonAdditiveMessage}}},
		{"a sound list", caseLines(`case is >= 5, 1 to 2, "x", n`), nil},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			findings, _ := Analyze(test.source, Options{ExtraWarnings: true})
			checkFindings(t, findings, test.want)
		})
	}
}

// TestCasePartCalls pins that the call-name checks (quirks 52 and 53) read
// every case match part that parses: an exact value, both range bounds,
// and the comparison after is, in written order. A part that does not
// parse leaves its line's calls unread, as a rejected condition slot does.
func TestCasePartCalls(t *testing.T) {
	const unknown = "nosuch is not a PCM function name. Call a function from the documented catalog, spelled exactly as documented."
	miscased := func(written, want string) string {
		return written + " is not a PCM function name, and PCM names are case-sensitive. Write the function as " + want + "."
	}
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{"an unknown call in a value", caseLines("case nosuch(1)"),
			[]Finding{{4, Error, unknown}}},
		{"miscased calls in both range bounds", caseLines("case SIN(0) to Sqrt(16)"),
			[]Finding{{4, Error, miscased("SIN", "sin")}, {4, Error, miscased("Sqrt", "sqrt")}}},
		{"a miscased call after is", caseLines(`case is > Len("abc")`),
			[]Finding{{4, Error, miscased("Len", "len")}}},
		{"calls across parts in written order", caseLines("case 1 to Sqrt(4), nosuch(1)"),
			[]Finding{{4, Error, miscased("Sqrt", "sqrt")}, {4, Error, unknown}}},
		{"a catalog call", caseLines("case sqrt(4)"), nil},
		{"a part that does not parse", caseLines("case nosuch(1) +"), nil},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			findings, _ := Analyze(test.source, Options{})
			checkFindings(t, findings, test.want)
		})
	}
}
