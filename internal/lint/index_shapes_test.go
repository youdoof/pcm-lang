package lint

import "testing"

// secondBracketPairAt spells quirk 82 out in full, so the table pins the
// wording the guide documents: the indexed name as written.
func secondBracketPairAt(line int, name string) Finding {
	return Finding{line, Error, "The name " + name + " has a second bracket pair, so it is not a two-level element: a name takes one index in square brackets. Write the element with one index.", CheckSecondIndex}
}

// indexAfterCallAt spells quirk 83 out in full: the callee as written.
func indexAfterCallAt(line int, callee string) Finding {
	return Finding{line, Error, "The bracket pair after the call to " + callee + " is not an index into the call's result: only a name takes an index. Assign the result to a name first, then index that name.", CheckIndexAfterCall}
}

// TestIndexShapeFindings runs the whole default analysis, so each case
// pins the line's complete output, including the quirks that share it.
func TestIndexShapeFindings(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{"two bracket pairs read in a value", "x = m[1][2]", []Finding{secondBracketPairAt(1, "m")}},
		{"three bracket pairs are one finding", "x = m[1][2][3]", []Finding{secondBracketPairAt(1, "m")}},
		{"two bracket pairs inside arithmetic", "x = 1 + m[i][j] * 2", []Finding{secondBracketPairAt(1, "m")}},
		{"two bracket pairs in a call argument", "message(m[1][2])", []Finding{secondBracketPairAt(1, "m")}},
		{"two bracket pairs inside an index", "x = a[m[1][2]]", []Finding{secondBracketPairAt(1, "m")}},
		{"two bracket pairs in an if condition", "if m[1][2] > 0 then\nendif", []Finding{secondBracketPairAt(1, "m")}},
		{"two bracket pairs in an until condition", "repeat\nuntil m[1][2] > 0", []Finding{secondBracketPairAt(2, "m")}},
		{"two bracket pairs in a selectCase test", "selectCase m[1][2]\ncase 1\nendSelect", []Finding{secondBracketPairAt(1, "m")}},
		{"two bracket pairs in a for field", "for i = 1 to m[1][2]\nnext i", []Finding{secondBracketPairAt(1, "m")}},
		{"two bracket pairs in a case value", "selectCase t\ncase m[1][2]\nendSelect", []Finding{secondBracketPairAt(2, "m")}},
		{"the first name on a line is the one finding", "x = a[1][2] + b[3][4]", []Finding{secondBracketPairAt(1, "a")}},
		{"two bracket pairs on an assignment target", "m[1][2] = 5", []Finding{secondBracketPairAt(1, "m")}},
		{"three bracket pairs on a target are one finding", "m[1][2][3] = 1", []Finding{secondBracketPairAt(1, "m")}},
		{"the target comes before the value", "m[1][2] = n[3][4]", []Finding{secondBracketPairAt(1, "m")}},
		{"a target's second index is read like any slot", "m[1][a and not b] = 5", []Finding{notAfterOperatorAt(1, "and", "a and (not b)"), secondBracketPairAt(1, "m")}},
		// A target index that does not parse is a recorded limitation
		// (docs/agents/known-debts.md), so the pair is the line's one finding.
		{"a second target index that does not parse still names the pair", "m[1][3 +] = 5", []Finding{secondBracketPairAt(1, "m")}},
		{"a target with an empty value keeps quirk 37 alone", "m[1][2] =", []Finding{{1, Error, valueMissingMessage, CheckMalformedValue}}},
		{"a comparison split keeps quirk 42 alone", "m[1][2] == 3", []Finding{{1, Error, "The linter splits this line at its first =, inside ==, so the assignment target is m[1][2], which is not a parameter name. Use == only in a condition.", CheckFirstEqualsSplit}}},
		{"an index after a call in a value", "q = list(5, 6)[1]", []Finding{indexAfterCallAt(1, "list")}},
		{"an index after a call inside arithmetic", "q = max(1, 2)[1] + 1", []Finding{indexAfterCallAt(1, "max")}},
		{"an index after a call in a call argument", "message(list(1, 2)[1])", []Finding{indexAfterCallAt(1, "list")}},
		{"an index after a call in an if condition", "if max(1, 2)[1] > 0 then\nendif", []Finding{indexAfterCallAt(1, "max")}},
		{"an index after a call in a for field", "for i = 1 to max(1, 2)[1]\nnext i", []Finding{indexAfterCallAt(1, "max")}},
		{"an index after a call in a case value", "selectCase t\ncase abs(n)[1]\nendSelect", []Finding{indexAfterCallAt(2, "abs")}},
		{"an index after a call with no arguments", "q = getActual()[1]", []Finding{indexAfterCallAt(1, "getActual")}},
		{"two pairs after a call are the call's finding alone", "q = max(1, 2)[1][2]", []Finding{indexAfterCallAt(1, "max")}},
		{"the first call on a line is the one finding", "q = max(1, 2)[1] + min(3, 4)[1]", []Finding{indexAfterCallAt(1, "max")}},
		{"both shapes on one line are both reported", "q = m[1][2] + max(1, 2)[1]", []Finding{secondBracketPairAt(1, "m"), indexAfterCallAt(1, "max")}},
		// One bracket pair on a name is the documented element.
		{"one bracket pair is silent", "x = m[1] + m[2]", nil},
		{"an index holding an index is silent", "x = a[b[1]]", nil},
		{"a call inside an index is silent", "x = a[max(1, 2)]", nil},
		{"an indexed name passed to a call is silent", "message(a[1])", nil},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, _ := Analyze(test.source, Options{})
			checkFindings(t, got, test.want)
		})
	}
}
