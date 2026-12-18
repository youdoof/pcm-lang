package lint

import "testing"

// notAfterOperatorAt spells quirk 79 out in full, so the table pins the
// wording the guide documents: the operator the not follows, and the
// parenthesized fix with that operator in it.
func notAfterOperatorAt(line int, op, example string) Finding {
	return Finding{line, Error, "The not after the operator " + op + " is not the start of an operand here: negation reads only at the start of an expression or a group. Put the negation in parentheses, as in " + example + ".", CheckNotAfterOperator}
}

// notBeforeComparisonAt spells quirk 80 out in full: a not before == or <>.
func notBeforeComparisonAt(line int, op string) Finding {
	return Finding{line, Warning, "The not on this line negates only the operand after it, so the " + op + " then works on that result. Write the negation around the whole expression, as in not (x " + op + " 0).", CheckNotBeforeComparison}
}

// notBeforeOperatorAt spells quirk 90 out in full: a not before an ordering
// comparison or an arithmetic operator.
func notBeforeOperatorAt(line int, op string) Finding {
	return Finding{line, Error, "The " + op + " on this line takes the not on its left, so it works on the negated operand, not on the whole expression. Write the negation around the whole expression, as in not (x " + op + " 0).", CheckNotBeforeOperator}
}

// TestNotAfterOperatorFindings runs the whole default analysis, so each case
// pins the line's complete output, including the quirks that share it.
func TestNotAfterOperatorFindings(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{"a not after an and", "x = a and not b", []Finding{notAfterOperatorAt(1, "and", "a and (not b)")}},
		{"a not after an or", "x = a or not b", []Finding{notAfterOperatorAt(1, "or", "a or (not b)")}},
		{"a not after a comparison", "x = ready == not y", []Finding{notAfterOperatorAt(1, "==", "a == (not b)")}},
		{"a not after an additive", "x = a + not b", []Finding{notAfterOperatorAt(1, "+", "a + (not b)")}},
		{"a not after a product", "x = a * not b", []Finding{notAfterOperatorAt(1, "*", "a * (not b)")}},
		{"a not after a power", "x = a ** not b", []Finding{notAfterOperatorAt(1, "**", "a ** (not b)")}},
		{"a not after an and in a condition", "if ready and not done then\nendif", []Finding{notAfterOperatorAt(1, "and", "a and (not b)")}},
		{"a not after an or in an until", "repeat\nuntil a or not b", []Finding{notAfterOperatorAt(2, "or", "a or (not b)")}},
		{"a not after an and in a call argument", "x = sin(a and not b)", []Finding{notAfterOperatorAt(1, "and", "a and (not b)")}},
		{"a doubled not after an and", "x = a and not not b", []Finding{notAfterOperatorAt(1, "and", "a and (not b)")}},
		{"a not after an and before an arithmetic", "x = a and not b > 0", []Finding{
			{1, Error, "The > on this line takes the unparenthesized and on its left, so the line groups from left to right. Add parentheses so each comparison groups on its own.", CheckOperatorAfterComparison},
			notAfterOperatorAt(1, "and", "a and (not b)"),
		}},
		// A parenthesized not is a group's own start, and a not that begins
		// an operand is never after an operator.
		{"a parenthesized not after an and is silent", "x = a and (not b)", nil},
		{"a not at the start of an expression is silent", "x = not a and b", nil},
		{"a not in front of a parenthesized comparison is silent", "x = not (a > 0)", nil},
		{"a doubled not at the start is silent", "x = not not a", nil},
		{"a not as a call argument is silent", "x = sin(a, not b)", nil},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, _ := Analyze(test.source, Options{})
			checkFindings(t, got, test.want)
		})
	}
}

// TestNotBeforeOperatorFindings pins quirks 80 and 90: a not whose operand is
// the left operand of a comparison or arithmetic operator. Before an ordering
// comparison or arithmetic the operator then works on a truth value, which is
// an error (quirk 90). Before == or <> a truth value can be what the author
// meant, so it stays a warning (quirk 80).
func TestNotBeforeOperatorFindings(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{"a not before a greater-than", "x = not a > 0", []Finding{notBeforeOperatorAt(1, ">")}},
		{"a not before a less-than", "x = not a < 0", []Finding{notBeforeOperatorAt(1, "<")}},
		{"a not before a greater-or-equal", "x = not a >= 0", []Finding{notBeforeOperatorAt(1, ">=")}},
		{"a not before a less-or-equal", "x = not a <= 0", []Finding{notBeforeOperatorAt(1, "<=")}},
		{"a not before an ordering comparison in a condition", "if not x > 0 then\nendif", []Finding{notBeforeOperatorAt(1, ">")}},
		{"a not before a sum", "x = not x + 1", []Finding{notBeforeOperatorAt(1, "+")}},
		{"a not before a difference", "x = not x - 1", []Finding{notBeforeOperatorAt(1, "-")}},
		{"a not before a product", "x = not a * 2", []Finding{notBeforeOperatorAt(1, "*")}},
		{"a not before a quotient", "x = not a / 2", []Finding{notBeforeOperatorAt(1, "/")}},
		{"a not before a power", "x = not a ** 2", []Finding{notBeforeOperatorAt(1, "**")}},
		{"a not before a parenthesized operand", "x = not (x) > 0", []Finding{notBeforeOperatorAt(1, ">")}},
		{"a not before an ordering comparison inside an until", "repeat\nuntil not done > 1", []Finding{notBeforeOperatorAt(2, ">")}},
		{"a not before an equality", "x = not a == b", []Finding{notBeforeComparisonAt(1, "==")}},
		{"a not before an inequality", "x = not a <> b", []Finding{notBeforeComparisonAt(1, "<>")}},
		{"a not before an equality inside an until", "repeat\nuntil not done == 1", []Finding{notBeforeComparisonAt(2, "==")}},
		// Each check reports once per line, so a line with both shapes keeps both.
		{"a not before an ordering and a not before an equality", "x = (not a > 0) == (not b == 1)", []Finding{
			notBeforeOperatorAt(1, ">"),
			notBeforeComparisonAt(1, "=="),
		}},
		{"two nots before ordering comparisons are one finding", "x = (not a > 0) and (not b < 1)", []Finding{notBeforeOperatorAt(1, ">")}},
		// The parenthesized comparison, the logical operator, and the bare
		// negation read as written and are silent.
		{"a parenthesized comparison under a not is silent", "x = not (a > 0)", nil},
		{"a parenthesized not before a comparison is silent", "x = (not a) > 0", nil},
		{"a not before an and is silent", "x = not a and b", nil},
		{"a not before an or is silent", "x = not a or b", nil},
		{"a bare not is silent", "x = not a", nil},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, _ := Analyze(test.source, Options{})
			checkFindings(t, got, test.want)
		})
	}
}
