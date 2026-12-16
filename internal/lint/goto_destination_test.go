package lint

import "testing"

// TestGotoDestinationIsText pins that a goto line is never read as an
// expression: its destination is label text the reference never evaluates,
// so a malformed destination draws the one-destination warning (quirk 21)
// alone, with -x on.
func TestGotoDestinationIsText(t *testing.T) {
	const oneDestination = "A goto needs exactly one destination: a label name or a number. Write the destination after goto."
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{"an unclosed group in a destination", "goto list(1\n",
			[]Finding{{1, Warning, oneDestination, CheckMalformedGoto}}},
		{"a surplus closer in a destination", "goto done)\ndone:\n",
			[]Finding{{1, Warning, oneDestination, CheckMalformedGoto}}},
		{"a quoted index in a destination", "goto list[\"x\"]\n",
			[]Finding{{1, Warning, oneDestination, CheckMalformedGoto}}},
		{"chained power in a destination", "goto 2**3**2\n",
			[]Finding{{1, Warning, oneDestination, CheckMalformedGoto}}},
		{"a fractional index in a destination", "goto list[1.5]\n",
			[]Finding{{1, Warning, oneDestination, CheckMalformedGoto}}},
		{"merged operator characters in a destination", "goto a+-b\n",
			[]Finding{{1, Warning, oneDestination, CheckMalformedGoto}}},
		{"a decimal comma in a destination", "goto 1,5\n",
			[]Finding{{1, Warning, oneDestination, CheckMalformedGoto}}},
		{"a quoted bracket in a destination", "goto f(\"a)\")\n",
			[]Finding{{1, Warning, oneDestination, CheckMalformedGoto}}},
		{"a call in a destination", "goto Message(1)\n",
			[]Finding{{1, Warning, oneDestination, CheckMalformedGoto}}},
		{"a sound goto", "goto done\ndone:\n", nil},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			findings, _ := Analyze(test.source, Options{ExtraWarnings: true})
			checkFindings(t, findings, test.want)
		})
	}
}
