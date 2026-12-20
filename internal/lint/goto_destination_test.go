package lint

import "testing"

// TestGotoDestinationIsText pins that a goto line is never read as an
// expression: its destination is label text the reference never evaluates,
// any one blank-free token after the keyword. A destination no label spells
// draws the no-label error (quirk 69) alone, and more than one token draws
// the one-destination warning (quirk 21) alone, with -x on.
func TestGotoDestinationIsText(t *testing.T) {
	const oneDestination = "A goto needs exactly one destination: a label name or a number. Write the destination after goto."
	noLabel := func(destination string) string {
		return "This goto names " + destination + ", but no label in the script has that text. Add the label at the top level, or correct the destination."
	}
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{"an unclosed group in a destination", "goto list(1\n",
			[]Finding{{1, Error, noLabel(`list(1`), CheckUnknownLabel}}},
		{"a surplus closer in a destination", "goto done)\ndone:\n",
			[]Finding{{1, Error, noLabel(`done)`), CheckUnknownLabel}}},
		{"a quoted index in a destination", "goto list[\"x\"]\n",
			[]Finding{{1, Error, noLabel(`list["x"]`), CheckUnknownLabel}}},
		{"chained power in a destination", "goto 2**3**2\n",
			[]Finding{{1, Error, noLabel(`2**3**2`), CheckUnknownLabel}}},
		{"a fractional index in a destination", "goto list[1.5]\n",
			[]Finding{{1, Error, noLabel(`list[1.5]`), CheckUnknownLabel}}},
		{"merged operator characters in a destination", "goto a+-b\n",
			[]Finding{{1, Error, noLabel(`a+-b`), CheckUnknownLabel}}},
		{"a decimal comma in a destination", "goto 1,5\n",
			[]Finding{{1, Error, noLabel(`1,5`), CheckUnknownLabel}}},
		{"a quoted bracket in a destination", "goto f(\"a)\")\n",
			[]Finding{{1, Error, noLabel(`f("a)")`), CheckUnknownLabel}}},
		{"a call in a destination", "goto Message(1)\n",
			[]Finding{{1, Error, noLabel(`Message(1)`), CheckUnknownLabel}}},
		{"two tokens in a destination", "goto done now\ndone:\n",
			[]Finding{{1, Warning, oneDestination, CheckMalformedGoto}}},
		{"a blank inside a destination's group", "goto list (1\n",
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
