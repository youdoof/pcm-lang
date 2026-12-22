package lint

import "testing"

// signedExponentAt spells quirk 85's exponent message out in full, so the
// table pins the wording the guide documents.
func signedExponentAt(line int, spelling, sign, mantissa, power, decimal string) Finding {
	return Finding{line, Error, "The number " + spelling + " is written with an exponent, but a PCM number is digits with at most one decimal point, so the " + sign + " splits it into " + mantissa + " and " + power + ". Write the plain decimal " + decimal + ".", CheckNumberSpelling}
}

// leadingDotAt spells quirk 85's leading-dot message out in full.
func leadingDotAt(line int, spelling, fix string) Finding {
	return Finding{line, Error, "The number " + spelling + " starts with its decimal point, but a PCM number starts with a digit. Write " + fix + ".", CheckNumberSpelling}
}

// valueSlotAt is quirk 37's value-slot error, which a dot that starts no
// number keeps.
func valueSlotAt(line int) Finding {
	return Finding{line, Error, "The value after the = is not a well-formed PCM expression, so nothing is assigned. Write the value as one expression.", CheckMalformedValue}
}

// TestNumberSpellingFindings runs the whole default analysis, so each case
// pins the line's complete output, including the quirks that share it.
func TestNumberSpellingFindings(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		// A signed exponent inside a longer expression is split at its sign.
		{"an exponent before a +", `r = 1e-5 + 1`, []Finding{signedExponentAt(1, "1e-5", "-", "1e", "5", "0.00001")}},
		{"an exponent after a *", `r = 2 * 1e-5`, []Finding{signedExponentAt(1, "1e-5", "-", "1e", "5", "0.00001")}},
		{"a capital E and a plus sign", `r = 1E+3 - x`, []Finding{signedExponentAt(1, "1E+3", "+", "1E", "3", "1000")}},
		{"a d exponent with a fraction", `r = 1.5d-3 * 2`, []Finding{signedExponentAt(1, "1.5d-3", "-", "1.5d", "3", "0.0015")}},
		{"the first of two on a line", `r = 1e-2 + 2e-3`, []Finding{signedExponentAt(1, "1e-2", "-", "1e", "2", "0.01")}},
		{"in a call argument with more", `r = max(1e-5 + 1, 2)`, []Finding{signedExponentAt(1, "1e-5", "-", "1e", "5", "0.00001")}},
		{"in a for field", "for i = 1 to 1e-3 + n\nnext i", []Finding{signedExponentAt(1, "1e-3", "-", "1e", "3", "0.001")}},
		// The exponent's sign is no comparison grouping: the other
		// grouping errors yield to it.
		{"after a comparison it keeps the exponent finding alone", "if x > 1e-5 then\nendif", []Finding{signedExponentAt(1, "1e-5", "-", "1e", "5", "0.00001")}},
		{"in an is tail it keeps the exponent finding alone", "selectCase x\ncase is < 1e-3\ny = 1\nendSelect", []Finding{signedExponentAt(2, "1e-3", "-", "1e", "3", "0.001")}},
		// A minus exponent that fills its slot, a group, an argument, an
		// index, or a case value is read as one number.
		{"a whole value is silent", `x = 1e-5`, nil},
		{"a whole signed value is silent", `x = -1e-5`, nil},
		{"a whole argument is silent", `r = max(1e-5, 2)`, nil},
		{"a whole group is silent", `r = (1e-5) + 1`, nil},
		{"a whole index is silent", `r = y[1e-5]`, nil},
		{"a whole condition is silent", "if 1e-5 then\nendif", nil},
		{"a whole case value is silent", "selectCase x\ncase 1e-5\ny = 1\nendSelect", nil},
		// A plus exponent is never read as one number, even alone.
		{"a whole value with a plus sign", `x = 1e+5`, []Finding{signedExponentAt(1, "1e+5", "+", "1e", "5", "100000")}},
		{"a whole signed value with a plus sign", `x = -1e+5`, []Finding{signedExponentAt(1, "1e+5", "+", "1e", "5", "100000")}},
		{"a whole d value with a plus sign", `x = 1d+5`, []Finding{signedExponentAt(1, "1d+5", "+", "1d", "5", "100000")}},
		{"a whole fraction with a plus sign", `x = 1.5e+3`, []Finding{signedExponentAt(1, "1.5e+3", "+", "1.5e", "3", "1500")}},
		{"a whole group with a plus sign", `r = (1e+5)`, []Finding{signedExponentAt(1, "1e+5", "+", "1e", "5", "100000")}},
		{"a whole argument with a plus sign", `r = max(1e+5, 2)`, []Finding{signedExponentAt(1, "1e+5", "+", "1e", "5", "100000")}},
		{"a whole index with a plus sign", `r = y[1e+5]`, []Finding{signedExponentAt(1, "1e+5", "+", "1e", "5", "100000")}},
		{"a whole case value with a plus sign", "selectCase x\ncase 1e+5\ny = 1\nendSelect", []Finding{signedExponentAt(2, "1e+5", "+", "1e", "5", "100000")}},
		// No glued sign before digits, no exponent: the 1e left behind is
		// the digit-led operand check's.
		{"an unsigned exponent is silent", `r = 1e5 + 1`, nil},
		{"a spaced sign leaves a digit-led operand", `r = 1e - 5`, []Finding{digitLedOperandAt(1, "1e")}},
		{"a sign before a name leaves a digit-led operand", `r = 1e-x + 1`, []Finding{digitLedOperandAt(1, "1e")}},
		{"a name ending in e is silent", `r = rate-5 + 1`, nil},
		// A leading-dot number inside a longer expression is no number.
		{"a leading dot before a +", `r = .5 + 1`, []Finding{leadingDotAt(1, ".5", "0.5")}},
		{"a leading dot after a *", `r = x * .25`, []Finding{leadingDotAt(1, ".25", "0.25")}},
		{"a leading dot in a condition", "if .5 > x then\nendif", []Finding{leadingDotAt(1, ".5", "0.5")}},
		{"a leading dot in an until", "repeat\nuntil x < .5", []Finding{leadingDotAt(2, ".5", "0.5")}},
		{"a leading dot in a for field", "for i = 1 to n + .5\nnext i", []Finding{leadingDotAt(1, ".5", "0.5")}},
		{"a leading dot in a call argument with more", `r = max(1, .5 + 1)`, []Finding{leadingDotAt(1, ".5", "0.5")}},
		{"a leading dot in an is tail", "selectCase x\ncase is > .5\ny = 1\nendSelect", []Finding{leadingDotAt(2, ".5", "0.5")}},
		{"a leading dot after a sign", `r = 1 - -.5`, []Finding{
			{1, Error, "The minus after the operator - is not a sign here: it has no operand before it. Put the signed operand in parentheses, as in a - (-1).", CheckSignAfterOperator},
			leadingDotAt(1, ".5", "0.5")}},
		{"a leading dot before an exponent, first in written order", `r = .5 + 1e-5`, []Finding{leadingDotAt(1, ".5", "0.5")}},
		{"an exponent before a leading dot, first in written order", `r = 1e-5 + .5`, []Finding{signedExponentAt(1, "1e-5", "-", "1e", "5", "0.00001")}},
		// A whole-slot leading dot is read as one number.
		{"a whole leading-dot value is silent", `x = .5`, nil},
		{"a whole signed leading-dot value is silent", `x = -.5`, nil},
		{"a whole leading-dot group is silent", `r = (.5) + 1`, nil},
		{"a whole signed leading-dot group is silent", `r = (-.5) + 1`, nil},
		{"a whole leading-dot argument is silent", `r = max(.5, 1)`, nil},
		{"a whole leading-dot index keeps only the fractional-index warning", `r = y[.5]`, []Finding{
			{1, Warning, "The index is the fractional number .5; use an integer literal or a parameter with an integer value for the index.", CheckFractionalIndex}}},
		{"a whole leading-dot target index keeps only the fractional-index warning", `y[.5] = 1`, []Finding{
			{1, Warning, "The index is the fractional number .5; use an integer literal or a parameter with an integer value for the index.", CheckFractionalIndex}}},
		{"a whole leading-dot case value is silent", "selectCase x\ncase .5\ny = 1\nendSelect", nil},
		{"a whole signed leading-dot case value is silent", "selectCase x\ncase -.5\ny = 1\nendSelect", nil},
		{"a plus-signed whole leading dot is still split", `x = +.5`, []Finding{leadingDotAt(1, ".5", "0.5")}},
		// An attribute dot follows its receiver, and a spaced dot is no number.
		{"an attribute is silent", `r = a.b + 1`, nil},
		{"a dot after a name keeps quirk 37", `r = a.5 + 1`, []Finding{valueSlotAt(1)}},
		{"a spaced dot keeps quirk 37", `r = . 5 + 1`, []Finding{valueSlotAt(1)}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, _ := Analyze(test.source, Options{})
			checkFindings(t, got, test.want)
		})
	}
}
