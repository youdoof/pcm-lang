package lint

import (
	"fmt"
	"testing"
)

func TestQuotedBracketAnalyze(t *testing.T) {
	bracketAt := func(line int, literal, char, pair string) Finding {
		return Finding{line, Warning, fmt.Sprintf("The quoted text %s holds a %s that leaves the %s around it unbalanced when quoted characters are counted. Put the text in a parameter on its own line, as in text = %s, and use the parameter inside the %s.", literal, char, pair, literal, pair), CheckQuotedBracketInGroup}
	}
	parens := func(line int, literal, char string) Finding { return bracketAt(line, literal, char, "parentheses") }
	opener := func(line int, literal string) Finding {
		return Finding{line, Error, fmt.Sprintf("The quoted text %s holds a ( that the parentheses around it never close when quoted characters are counted, so the group gives no value. Put the text in a parameter on its own line, as in text = %s, and use the parameter inside the parentheses.", literal, literal), CheckQuotedOpenParenthesis}
	}
	stringIndex := Finding{1, Error, "The index is a string literal, not a number; this access reports an internal evaluation error. Use the number without quotes.", CheckStringIndex}
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{"a quoted ) inside a call", `message("a)")`, []Finding{parens(1, `"a)"`, ")")}},
		{"a quoted ) inside nested groups", `total = (("a)"))`, []Finding{parens(1, `"a)"`, ")")}},
		{"a quoted ( keeps the group open", `message("a(b")`, []Finding{opener(1, `"a(b"`)}},
		{"a quoted ( after an operator", `x = 1 + len("(", "x")`, []Finding{opener(1, `"("`)}},
		{"a quoted ( inside nested groups is one finding", `total = (len("a(b"))`, []Finding{opener(1, `"a(b"`)}},
		{"a quoted ( in an if condition", "if len(\"x(\") > 0 then\nendif", []Finding{opener(1, `"x("`)}},
		{"a quoted ( in a for field", "for i = 1 to len(\"x(\")\nnext i", []Finding{opener(1, `"x("`)}},
		{"a quoted ( in a case part", "selectCase x\ncase 1, len(\"x(\")\ny = 1\nendSelect", []Finding{opener(2, `"x("`)}},
		{"a quoted ( inside an index group", `total = x[len("a(")]`, []Finding{opener(1, `"a("`)}},
		{"an early close and a later opener keep both", `x = len("a)") + len("b(")`, []Finding{opener(1, `"b("`), parens(1, `"a)"`, ")")}},
		{"a flagged index still lets its parentheses count", `total = x[("a]" + len("b("))]`, []Finding{opener(1, `"b("`), bracketAt(1, `"a]"`, "]", "brackets")}},
		{"a literal whose own ( closes is not named", `message("(a)", "b(")`, []Finding{opener(1, `"b("`)}},
		{"a literal before the group is not named", `x = "a" + len("b(")`, []Finding{opener(1, `"b("`)}},
		{"a literal before a warned group is not named", `x = "a)" + len("b)")`, []Finding{parens(1, `"b)"`, ")")}},
		{"a quoted [ the brackets never close stays the warning", `total = x[len("a[")]`, []Finding{bracketAt(1, `"a["`, "[", "brackets")}},
		{"text whose ( the call's own ) closes stays the warning", `message(")(")`, []Finding{parens(1, `")("`, ")")}},
		{"a quoted ( outside any group", `label = "a("`, nil},
		{"a quoted [ inside parentheses", `message("a[")`, nil},
		{"a quoted ( inside brackets alone", `total = x[("a(")]`, []Finding{opener(1, `"a("`)}},
		{"a quoted ( index keeps quirk 34 alone", `total = x["a("]`, []Finding{stringIndex}},
		{"a quoted ( on an elseif line keeps quirk 3", `elseif message("a(")`, []Finding{
			{1, Error, elseifMessage, CheckElseifLine},
		}},
		{"a quoted ( on a first-= split line keeps quirk 42", `total = f("a(") = 3`, []Finding{
			{1, Error, fmt.Sprintf(chainedSplitMessage, `f("a(") = 3`), CheckFirstEqualsSplit},
		}},
		{"a quoted ] inside an index", `total = x[("a]")]`, []Finding{bracketAt(1, `"a]"`, "]", "brackets")}},
		{"a quoted index keeps quirk 34 alone", `total = x["a]"]`, []Finding{stringIndex}},
		{"a quoted = is no split", `message("a=)")`, []Finding{parens(1, `"a=)"`, ")")}},
		{"a doubled quote stays in the literal", `message("say ""a)""")`, []Finding{parens(1, `"say ""a)"""`, ")")}},
		{"the first group on the line wins", `total = len("a)") + len("b)")`, []Finding{parens(1, `"a)"`, ")")}},
		{"the first unpaired literal is named", `message("a", "b)", "c)")`, []Finding{parens(1, `"b)"`, ")")}},
		{"an if condition", "if len(\"x)\") > 0 then\nendif", []Finding{parens(1, `"x)"`, ")")}},
		{"an until condition", "repeat\nx = 1\nuntil len(\"x)\") > 0", []Finding{parens(3, `"x)"`, ")")}},
		{"a selectCase test", "selectCase len(\"x)\")\ncase 1\nx = 1\nendSelect", []Finding{parens(1, `"x)"`, ")")}},
		{"a for field", "for i = 1 to len(\"x)\")\nnext i", []Finding{parens(1, `"x)"`, ")")}},
		{"a case part", "selectCase x\ncase 1, len(\"x)\")\ny = 1\nendSelect", []Finding{parens(2, `"x)"`, ")")}},
		{"a quoted target index keeps quirk 42", `x[len("a)")] = 1`, []Finding{
			{1, Error, guardedSplitMessage, CheckFirstEqualsSplit},
		}},
		{"a plain target index beside a value", `x[1] = len("a)")`, []Finding{parens(1, `"a)"`, ")")}},
		{"balanced quoted text", `message("Result (mm)")`, nil},
		{"a quoted bracket of the other kind", `message("a]")`, nil},
		{"a quoted ) of the other kind inside an index", `total = x[len("a)")]`, []Finding{parens(1, `"a)"`, ")")}},
		{"quoted text outside any group", `label = "a)"`, nil},
		{"literals whose brackets cancel", `message("(", ")")`, nil},
		{"an unbalanced line keeps the group error", `message("a)"`, []Finding{
			{1, Error, unbalancedParenthesesMessage, CheckUnbalancedGroup},
		}},
		{"a first-= split line keeps quirk 42", `total = f("a)") = 3`, []Finding{
			{1, Error, fmt.Sprintf(chainedSplitMessage, `f("a)") = 3`), CheckFirstEqualsSplit},
		}},
		{"an elseif line keeps quirk 3", `elseif message("a)")`, []Finding{
			{1, Error, elseifMessage, CheckElseifLine},
		}},
		{"a goto destination is never evaluated", `goto ("a)")`, []Finding{
			{1, Error, "This goto names (\"a)\"), but no label in the script has that text. Add the label at the top level, or correct the destination.", CheckUnknownLabel},
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, _ := Analyze(test.source, Options{})
			checkFindings(t, got, test.want)
		})
	}
}
