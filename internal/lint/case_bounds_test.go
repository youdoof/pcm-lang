package lint

import "testing"

// caseRangeBoundAt, caseIsTailAt and caseBoundSignAt spell quirk 77's three
// messages out in full, so the table pins the wording the guide documents
// rather than the production constants.
func caseRangeBoundAt(line int) Finding {
	return Finding{line, Error, "The upper bound of this case range is not parenthesized, so the case compares the test with the start of the bound and then applies the rest to that result. Put the bound in parentheses, as in case 1 to (n - 1).", CheckCaseBoundOperator}
}

func caseIsTailAt(line int) Finding {
	return Finding{line, Error, "The is comparison in this case has an unparenthesized operator after its bound, so the case compares the test with the start of the bound and then applies the rest to that result. Put the bound in parentheses, as in case is > (n - 1).", CheckCaseBoundOperator}
}

func caseBoundSignAt(line int) Finding {
	return Finding{line, Error, "The minus that starts this case range's upper bound follows the comparison the case builds, so it has no operand before it. Put the bound in parentheses, as in case -10 to (-5).", CheckCaseBoundOperator}
}

// TestCaseBoundFindings runs the whole analysis over a selection's case lines
// (caseLines puts the first case on line 4), so each case pins the line's
// complete output: quirk 77 and whatever else the line draws.
func TestCaseBoundFindings(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{"a range upper bound with a minus", caseLines("case 1 to n - 1"), []Finding{caseRangeBoundAt(4)}},
		{"a range upper bound with a comparison", caseLines("case 1 to n < 3"), []Finding{caseRangeBoundAt(4)}},
		{"a range upper bound with and", caseLines("case 1 to a and b"), []Finding{caseRangeBoundAt(4)}},
		{"a range upper bound with a flat tier after a power", caseLines("case 2 to n*2 - 1"), []Finding{caseRangeBoundAt(4)}},
		{"a range upper bound starting with a minus", caseLines("case -10 to -5"), []Finding{caseBoundSignAt(4)}},
		{"a range upper bound with a flat tier and a sign", caseLines("case 1 to -n - 1"), []Finding{caseRangeBoundAt(4)}},
		{"a range upper bound with a comparison after a sign", caseLines("case 1 to -5 < n"), []Finding{caseRangeBoundAt(4)}},
		{"the upper bound of a later range", caseLines("case 1 to 2, 3 to n - 1"), []Finding{caseRangeBoundAt(4)}},
		{"an is tail with a minus", caseLines("case is > n - 1"), []Finding{caseIsTailAt(4)}},
		{"an is tail with an additive", caseLines("case is > 1 + 2"), []Finding{caseIsTailAt(4)}},
		{"an is tail with a second comparison", caseLines("case is > 1 + 2 < 3"), []Finding{caseIsTailAt(4)}},
		{"an is tail with the manual's and", caseLines("case is >8 and number < 11"), []Finding{caseIsTailAt(4)}},
		{"an is tail with a leading minus", caseLines("case is < -5"), []Finding{{4, Error, "The minus after the operator < is not a sign here: it has no operand before it. Put the signed operand in parentheses, as in a < (-1).", CheckSignAfterOperator}}},
		{"a parenthesized range upper bound", caseLines("case 1 to (n - 1)"), nil},
		{"a parenthesized minus in a range upper bound", caseLines("case -10 to (-5)"), nil},
		{"a power in a range upper bound", caseLines("case 1 to 2*n"), nil},
		{"a call in a range upper bound", caseLines("case 1 to sqrt(n - 1)"), nil},
		{"a lower bound with a minus", caseLines("case n - 1 to 9"), nil},
		{"a lower bound with a leading minus", caseLines("case -10 to 5"), nil},
		{"a parenthesized is tail", caseLines("case is > (n - 1)"), nil},
		{"a power in an is tail", caseLines("case is > 2*n"), nil},
		{"an exact value with a minus", caseLines("case n - 1"), nil},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, _ := Analyze(test.source, Options{})
			checkFindings(t, got, test.want)
		})
	}
}

// TestCaseBoundYieldsQuirk31 pins that quirk 31's warning gives way to quirk
// 77 on a case line the new rule reports, with -x on, and that the warning
// stays for the exact-value part of the same kind.
func TestCaseBoundYieldsQuirk31(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{"an is tail with a minus loses the warning", caseLines("case is > n - 1"), []Finding{caseIsTailAt(4)}},
		{"a range bound with a minus is quirk 77 alone", caseLines("case 1 to n - 1"), []Finding{caseRangeBoundAt(4)}},
		{"an exact value keeps the warning", caseLines("case 1 < 2 + 3"), []Finding{{4, Warning, comparisonAdditiveMessage, CheckArithmeticInComparison}}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, _ := Analyze(test.source, Options{ExtraWarnings: true})
			checkFindings(t, got, test.want)
		})
	}
}
