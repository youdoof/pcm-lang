package lint

import (
	"fmt"
	"testing"
)

func TestDecimalCommaAnalyze(t *testing.T) {
	commaAt := func(line int, number string) Finding {
		return Finding{line, Error, fmt.Sprintf("The number %s is written with a comma, and a PCM number takes a period as its decimal separator. Write the decimal point as a period, as in 12.5, and leave out any thousands separator.", number), CheckDecimalComma}
	}
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{"a decimal comma replaces the value-slot error", "total = 12,5", []Finding{commaAt(1, "12,5")}},
		{"a thousands separator", "total = 1,000", []Finding{commaAt(1, "1,000")}},
		{"a spaced comma is one operand", "total = 1, 5", []Finding{commaAt(1, "1, 5")}},
		{"a trailing comma", "total = 12,", []Finding{commaAt(1, "12,")}},
		{"an operand after an operator", "total = offset + 2,5 * 3", []Finding{commaAt(1, "2,5")}},
		{"an operand after a logical word", "total = ready and 2,5", []Finding{commaAt(1, "2,5")}},
		{"an operand before a logical word", "total = 2,5 or ready", []Finding{commaAt(1, "2,5")}},
		{"a word holding a logical word is no cut", "total = band 2,5", []Finding{
			{1, Error, valueNotExpressionMessage, CheckMalformedValue},
		}},
		{"a group is one expression", "total = (1,5) * 2", []Finding{commaAt(1, "1,5")}},
		{"a group inside a call argument", "total = max((1,5), 2)", []Finding{commaAt(1, "1,5")}},
		{"an index", "total = x[1,5]", []Finding{commaAt(1, "1,5")}},
		{"a target index", "x[1,5] = 3", []Finding{commaAt(1, "1,5")}},
		{"a command line with no =", "12,5 + 1", []Finding{commaAt(1, "12,5")}},
		{"a blank-free digit-led line is a numbered label", "12,5", nil},
		{"a group after the comma stays in the operand", "total = 1,x[2] + 3", []Finding{commaAt(1, "1,x[2]")}},
		{"the first comma number wins", "total = 1,5 + 2,5", []Finding{commaAt(1, "1,5")}},
		{"a target outside its index is never evaluated", "2,5 = 3", []Finding{
			{1, Error, digitLeadingTargetMessage("2,5"), CheckDigitLedTarget},
		}},
		{"an if condition", "if offset == 2,5 then\nendif", []Finding{commaAt(1, "2,5")}},
		{"an until condition", "repeat\nx = 1\nuntil x > 2,5", []Finding{commaAt(3, "2,5")}},
		{"a selectCase test", "selectCase 2,5\ncase 1\nx = 1\nendSelect", []Finding{commaAt(1, "2,5")}},
		{"a for start field", "for i = 1,5 to 3\nnext i", []Finding{commaAt(1, "1,5")}},
		{"a for end field", "for i = 1 to 2,5\nnext i", []Finding{commaAt(1, "2,5")}},
		{"a for step field", "for i = 1 to 3 step 0,5\nnext i", []Finding{commaAt(1, "0,5")}},
		{"a case match list splits at its commas", "selectCase x\ncase 1,5\ny = 1\ncase is > 2,7\ny = 2\nendSelect", nil},
		{"a goto destination is never evaluated", "goto 1,5", []Finding{
			{1, Error, "This goto names 1,5, but no label in the script has that text. Add the label at the top level, or correct the destination.", CheckUnknownLabel},
		}},
		{"a single = in the condition keeps its own error", "if x = 2,5 then\nendif", []Finding{
			commaAt(1, "2,5"), {1, Error, conditionEqualsMessage, CheckSingleEqualsInCondition},
		}},
		{"a merged pair keeps its own error", "x = 2*-3,5", []Finding{
			mergedAt(1, "*-"), commaAt(1, "3,5"),
		}},
		{"call arguments are not a number", "total = max(1,5)", nil},
		{"nested call arguments", "total = mod(mod(17,5)+1,2*2)", nil},
		{"a comma in quoted text", `total = val("3,75")`, nil},
		{"a decimal point", "total = 12.5", nil},
		{"a name-led operand keeps the value-slot error", "total = offset,5", []Finding{
			{1, Error, valueNotExpressionMessage, CheckMalformedValue},
		}},
		{"a first-= split line keeps quirk 42", "total = 1,5 = 3", []Finding{
			{1, Error, "This line has a second =. The linter splits an assignment at its first =, so the value 1,5 = 3 is not one expression. Assign each parameter on its own line.", CheckFirstEqualsSplit},
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, _ := Analyze(test.source, Options{})
			checkFindings(t, got, test.want)
		})
	}
}
