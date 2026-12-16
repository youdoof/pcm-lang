package lint

import "testing"

// truthGroupingAt spells the truth-grouping finding out in full, so the table
// pins the wording the guide documents rather than the production helper: the
// operator that takes the truth value, then the comparison or logical operator
// on its left.
func truthGroupingAt(line int, outer, inner string) Finding {
	return Finding{line, Error, "The " + outer + " on this line takes the unparenthesized " + inner + " on its left, so the line groups from left to right. Add parentheses so each comparison groups on its own.", CheckOperatorAfterComparison}
}

// TestTruthGroupingFindings runs the whole default analysis, so each case pins
// the line's complete output: the truth-grouping error and the warnings it
// takes over or leaves alone.
func TestTruthGroupingFindings(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{"a comparison after an and", "x = a > 0 and b > 0", []Finding{truthGroupingAt(1, ">", "and")}},
		{"a comparison after an or", "x = a == 1 or b == 2", []Finding{truthGroupingAt(1, "==", "or")}},
		{"a chained comparison", "x = 0 <= n <= 10", []Finding{truthGroupingAt(1, "<=", "<=")}},
		{"an additive after a comparison", "x = 3 < count + 1", []Finding{truthGroupingAt(1, "+", "<")}},
		{"a subtraction after a comparison", "x = a < b - 1", []Finding{truthGroupingAt(1, "-", "<")}},
		{"an additive after an and", "x = a > 0 and b + 1", []Finding{truthGroupingAt(1, "+", "and")}},
		{"a comparison in a condition", "if a > 0 and b > 0 then\nendif", []Finding{truthGroupingAt(1, ">", "and")}},
		{"an additive in a condition", "if 3 < count + 1 then\nendif", []Finding{truthGroupingAt(1, "+", "<")}},
		{"an until condition inside its repeat", "repeat\nuntil a > 0 and b > 0", []Finding{truthGroupingAt(2, ">", "and")}},
		{"a for field", "for i = 1 to a < b + 1\nnext i", []Finding{truthGroupingAt(1, "+", "<")}},
		{"a group's inner expression", "x = (a > 0 and b > 0)", []Finding{truthGroupingAt(1, ">", "and")}},
		{"a call argument", "x = sin(a > 0 and b > 0)", []Finding{truthGroupingAt(1, ">", "and")}},
		{"the target index", "y[a > 0 and b > 0] = 1", []Finding{truthGroupingAt(1, ">", "and")}},
		{"one finding per line", "x = a > 0 and b + 1 == 2", []Finding{truthGroupingAt(1, "+", "and")}},
		// The line's arithmetic-first warning is quirk 31's only when no
		// truth-grouping error reports the line.
		{"left-order arithmetic stays quirk 31's", "x = count + 1 > 3", []Finding{
			{1, Warning, "The comparison and the unparenthesized + or - on this line share one group, so the grouping is ambiguous. Add parentheses around the operands.", CheckArithmeticInComparison},
		}},
		{"a line with an error drops quirk 31's warning for its arithmetic",
			"x = count + 1 > 3 and b > 0", []Finding{truthGroupingAt(1, ">", "and")}},
		{"a comparison after an and later in a chain", "x = a and b > 0 or c", []Finding{truthGroupingAt(1, ">", "and")}},
		{"an as-written and after a comparison is silent", "x = a > 0 and b", nil},
		{"an as-written and after a comparison in a condition is silent", "if count > 0 and ready then\nendif", nil},
		{"parenthesized comparisons are silent", "x = (a > 0) and (b > 0)", nil},
		{"a logical chain is quirk 32's alone", "x = a or b and c", nil},
		// Case parts are EXP-R4's; their comparison-with-arithmetic stays
		// quirk 31's warning until then.
		{"a case line keeps quirk 31's warning", caseLines("case 1 < 2 + 3"), []Finding{
			{4, Warning, comparisonAdditiveMessage, CheckArithmeticInComparison},
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, _ := Analyze(test.source, Options{})
			checkFindings(t, got, test.want)
		})
	}
}
