package lint

import "testing"

// digitLedOperandAt spells the digit-led operand message out in full, so
// the table pins the wording the guide documents.
func digitLedOperandAt(line int, operand string) Finding {
	return Finding{line, Error, "The operand " + operand + " starts with a digit, so it is not a parameter name. Write a number as digits with at most one decimal point, and start a parameter name with a letter.", CheckDigitLedOperand}
}

// TestDigitLedOperandFindings runs the whole default analysis, so each case
// pins the line's complete output, including the quirks that share it.
func TestDigitLedOperandFindings(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{"a whole value", `x = 2offset`, []Finding{digitLedOperandAt(1, "2offset")}},
		// The exponent family is quirk 85's: an e or d glued to digits, or
		// to a signed exponent.
		{"an unsigned exponent is silent", `r = 1e5 + 1`, nil},
		{"a capital D exponent with a fraction is silent", `r = 1.5D3`, nil},
		{"a whole signed exponent is silent", `x = 1e-5`, nil},
		{"a whole plus-signed exponent keeps quirk 85 alone", `x = 1e+5`, []Finding{signedExponentAt(1, "1e+5", "+", "1e", "5", "100000")}},
		{"a split exponent keeps quirk 85 alone", `r = 1e-5 + 1`, []Finding{signedExponentAt(1, "1e-5", "-", "1e", "5", "0.00001")}},
		// Without its exponent digits, an e is a letter like any other.
		{"a bare e", `r = 1e`, []Finding{digitLedOperandAt(1, "1e")}},
		{"the e of a spaced sign", `r = 1e + 5`, []Finding{digitLedOperandAt(1, "1e")}},
		{"an e before a signed name", `r = 1e-x`, []Finding{digitLedOperandAt(1, "1e")}},
		{"a bare d", `r = 2d`, []Finding{digitLedOperandAt(1, "2d")}},
		// The shapes after the plain number.
		{"a fraction before letters", `r = 2.5abc`, []Finding{digitLedOperandAt(1, "2.5abc")}},
		{"an underscore", `r = 3_a`, []Finding{digitLedOperandAt(1, "3_a")}},
		{"a radix-looking form", `r = 0x1F`, []Finding{digitLedOperandAt(1, "0x1F")}},
		{"letters then a period, as written", `r = 2a.b`, []Finding{digitLedOperandAt(1, "2a.b")}},
		{"a second period is silent", `r = 2.5.3`, nil},
		{"a plain number is silent", `r = 2.5 + 3`, nil},
		{"a letter-led name with digits is silent", `r = offset2`, nil},
		{"quoted text is silent", `r = "2offset"`, nil},
		// The slots quirks 82 and 85 read.
		{"inside a longer value", `r = 2offset + 1`, []Finding{digitLedOperandAt(1, "2offset")}},
		{"under a sign", `r = -2offset`, []Finding{digitLedOperandAt(1, "2offset")}},
		{"in a group", `r = (2offset) * 2`, []Finding{digitLedOperandAt(1, "2offset")}},
		{"in an if condition", "if (2offset > 1) then\nendif", []Finding{digitLedOperandAt(1, "2offset")}},
		{"in an until condition", "repeat\nn = n + 1\nuntil n > 2a", []Finding{digitLedOperandAt(3, "2a")}},
		{"in a selectCase condition", "selectCase 2a\ncase 1\ny = 1\nendSelect", []Finding{digitLedOperandAt(1, "2a")}},
		{"in a for start", "for i = 2a to 3\nnext i", []Finding{digitLedOperandAt(1, "2a")}},
		{"in a for end", "for i = 1 to 3offset\nnext i", []Finding{digitLedOperandAt(1, "3offset")}},
		{"in a for step", "for i = 1 to 3 step 1s\nnext i", []Finding{digitLedOperandAt(1, "1s")}},
		{"in a call argument", `r = max(2offset, 1)`, []Finding{digitLedOperandAt(1, "2offset")}},
		{"in an index", `r = m[2offset]`, []Finding{digitLedOperandAt(1, "2offset")}},
		{"in a target index", `m[2a] = 1`, []Finding{digitLedOperandAt(1, "2a")}},
		{"as an index base", `r = 2a[1]`, []Finding{digitLedOperandAt(1, "2a")}},
		{"an exact case value", "selectCase x\ncase 2a\ny = 1\nendSelect", []Finding{digitLedOperandAt(2, "2a")}},
		{"an is bound", "selectCase x\ncase is > 2b\ny = 1\nendSelect", []Finding{digitLedOperandAt(2, "2b")}},
		{"a to bound", "selectCase x\ncase 1 to 3c\ny = 1\nendSelect", []Finding{digitLedOperandAt(2, "3c")}},
		{"the first of two on a line", `r = 2a + 3b`, []Finding{digitLedOperandAt(1, "2a")}},
		{"the target index first", `m[2a] = 3b`, []Finding{digitLedOperandAt(1, "2a")}},
		// What the check never reads.
		{"a digit-led target keeps quirk 23 alone", `2offset = 1`, []Finding{
			{1, Error, "The assignment target 2offset is not a valid parameter name; parameter names cannot start with a digit. Rename the target.", CheckDigitLedTarget}}},
		{"a goto destination is never read", "goto 2a\n10", []Finding{
			{1, Error, "This goto names 2a, but no label in the script has that text. Add the label at the top level, or correct the destination.", CheckUnknownLabel}}},
		{"a digit-led call name keeps the call-name error alone", `r = 2abc(1)`, []Finding{
			{1, Error, "2abc is not a PCM function name. Call a function from the documented catalog, spelled exactly as documented.", CheckUnknownFunction}}},
		{"a comma keeps quirk 45 alone", `r = 2,5abc`, []Finding{
			{1, Error, "The number 2,5abc is written with a comma, and a PCM number takes a period as its decimal separator. Write the decimal point as a period, as in 12.5, and leave out any thousands separator.", CheckDecimalComma}}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, _ := Analyze(test.source, Options{})
			checkFindings(t, got, test.want)
		})
	}
}
