package lint

import "testing"

// textOperandAt spells quirk 84 out in full, so the table pins the wording
// the guide documents: the operator and its text operand as the tree
// renders it.
func textOperandAt(line int, op, operand string) Finding {
	return Finding{line, Error, "The " + op + " has text as an operand, " + operand + ", and text is never converted to a number, so the arithmetic gives no value. Write the number without quotes, or put arithmetic that follows joined text in parentheses.", CheckTextInArithmetic}
}

// leadingPlusTextAt spells out the leading-plus shape of quirk 84: the
// value it gives is neither the number nor the text, and no cause is named.
func leadingPlusTextAt(line int, text string) Finding {
	return Finding{line, Error, "The + before the quoted text " + text + " gives a value that is neither the number nor the text. Drop the + to keep the text, or the quotes to get the number.", CheckTextInArithmetic}
}

// TestTextOperandFindings runs the whole default analysis, so each case
// pins the line's complete output, including the quirks that share it.
func TestTextOperandFindings(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{"quoted text times a number", `x = "5" * 2`, []Finding{textOperandAt(1, "*", `"5"`)}},
		{"a number minus quoted text", `x = 3 - "a"`, []Finding{textOperandAt(1, "-", `"a"`)}},
		{"quoted text as a divisor", `x = 10 / "2"`, []Finding{textOperandAt(1, "/", `"2"`)}},
		{"quoted text as an exponent", `x = 2 ** "3"`, []Finding{textOperandAt(1, "**", `"3"`)}},
		{"a quoted Boolean times a number", `x = "true" * 2`, []Finding{textOperandAt(1, "*", `"true"`)}},
		{"the first of two on a line", `x = "a" - 1 - "b"`, []Finding{textOperandAt(1, "-", `"a"`)}},
		{"a product right of a subtraction", `x = 3 - 2 * "a"`, []Finding{textOperandAt(1, "*", `"a"`)}},
		{"in a condition", "if \"5\" * 2 > 3 then\nendif", []Finding{textOperandAt(1, "*", `"5"`)}},
		{"in an until", "repeat\nuntil \"5\" * 2 > 3", []Finding{textOperandAt(2, "*", `"5"`)}},
		{"in a for field", "for i = 1 to \"5\" - 1\nnext i", []Finding{textOperandAt(1, "-", `"5"`)}},
		{"in a call argument", `message("a" * 2)`, []Finding{textOperandAt(1, "*", `"a"`)}},
		// A quote in the target index comes before the first =, so the line
		// is one expression and quirk 42 speaks for it.
		{"in a target index it keeps quirk 42", `arr[2 * "1"] = 0`, []Finding{{1, Error, "A quote or an opening parenthesis comes before the = on this line, so the linter reads it as one expression, not an assignment. Write the target as a name, or a name with an index, with no quote or parenthesis before the =.", CheckFirstEqualsSplit}}},
		{"in a case match", "selectCase x\ncase \"a\" - 1\ny = 1\nendSelect", []Finding{textOperandAt(2, "-", `"a"`)}},
		{"in an is tail", "selectCase x\ncase is > \"b\" * 2\ny = 1\nendSelect", []Finding{textOperandAt(2, "*", `"b"`)}},
		// A leading minus is subtraction from zero, a group around text is
		// text, and + with text on either side joins into text.
		{"a leading minus on quoted text", `x = -"5"`, []Finding{textOperandAt(1, "-", `"5"`)}},
		{"a group around quoted text", `x = ("5") * 2`, []Finding{textOperandAt(1, "*", `("5")`)}},
		{"a subtraction after joined text", `x = "Count: " + n - 1`, []Finding{textOperandAt(1, "-", `("Count: " + n)`)}},
		{"a product of a joined group", `x = ("a" + 1) * 2`, []Finding{textOperandAt(1, "*", `("a" + 1)`)}},
		{"text joined on the right of a +", `x = 2 / (n + "a")`, []Finding{textOperandAt(1, "/", `(n + "a")`)}},
		{"a subtraction inside parentheses after the join is silent", `x = "Count: " + (n - 1)`, nil},
		{"a join after the arithmetic is silent", `x = n - 1 + "a"`, nil},
		{"a group around a number is silent", `x = (5) * 2`, nil},
		{"a leading minus on a number is silent", `x = -5`, nil},
		// Only + takes text, and it joins.
		{"a number plus quoted text is silent", `x = 1 + "5"`, nil},
		{"two quoted texts joined is silent", `x = "a" + "b"`, nil},
		{"a number without quotes is silent", `x = 5 * 2`, nil},
		{"a comparison with quoted text is silent", "if x == \"a\" then\nendif", nil},
		// A leading + directly before quoted text, as the whole slot or the
		// whole of a call argument, gives neither the number nor the text.
		// Wider shapes stay silent.
		{"a leading plus on quoted text", `x = +"5"`, []Finding{leadingPlusTextAt(1, `"5"`)}},
		{"a leading plus on quoted text as a case match", "selectCase x\ncase +\"a\"\ny = 1\nendSelect", []Finding{leadingPlusTextAt(2, `"a"`)}},
		{"a leading plus on text in the first for field", "for i = +\"1\" to 3\nnext i", []Finding{leadingPlusTextAt(1, `"1"`)}},
		{"a leading plus before a later text operand keeps written order", "for i = +\"1\" to \"5\" - 1\nnext i", []Finding{leadingPlusTextAt(1, `"1"`)}},
		{"a text operand before a later leading plus keeps written order", "for i = \"5\" - 1 to +\"1\"\nnext i", []Finding{textOperandAt(1, "-", `"5"`)}},
		{"a leading plus on a number is silent", `x = +5`, nil},
		{"a leading plus on a group around text is silent", `x = +("5")`, nil},
		{"a leading plus on text inside a join is silent", `x = +"5" + "a"`, nil},
		{"a leading plus on text as a call argument", `message(+"a")`, []Finding{leadingPlusTextAt(1, `"a"`)}},
		{"a leading plus on text as a later call argument", `x = max(1, +"5")`, []Finding{leadingPlusTextAt(1, `"5"`)}},
		{"a leading plus on text in a call inside a longer expression", `x = 1 + abs(+"5")`, []Finding{leadingPlusTextAt(1, `"5"`)}},
		{"a leading plus on text in a nested call", `x = max(1, abs(+"5"))`, []Finding{leadingPlusTextAt(1, `"5"`)}},
		{"a leading plus on text as a call argument in a condition", "if abs(+\"5\") > 0 then\nendif", []Finding{leadingPlusTextAt(1, `"5"`)}},
		{"a text operand in an earlier argument keeps written order", `message("a" * 2, +"5")`, []Finding{textOperandAt(1, "*", `"a"`)}},
		{"a leading plus argument before a later text operand keeps written order", `x = abs(+"5") - "a"`, []Finding{leadingPlusTextAt(1, `"5"`)}},
		{"a leading plus on text inside a longer argument is silent", `message(+"5" + "a")`, nil},
		{"a leading plus on a group as a call argument is silent", `message(+("5"))`, nil},
		{"a leading plus on a number as a call argument is silent", `message(+5)`, nil},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, _ := Analyze(test.source, Options{})
			checkFindings(t, got, test.want)
		})
	}
}
