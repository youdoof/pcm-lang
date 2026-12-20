package lint

import "testing"

// A parameter name cannot start with a digit (pp. 1-10, 1-60), whatever
// follows the digit. These cases pin the digit-led targets whose rest is not
// letters, digits, and underscores, so the full line's findings are the spec.
func TestDigitLedTargetAnalyze(t *testing.T) {
	digitLed := func(line int, name string) Finding {
		return Finding{line, Error, digitLeadingTargetMessage(name), CheckDigitLedTarget}
	}
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{"a comma after the digit", "2,5 = 3", []Finding{digitLed(1, "2,5")}},
		{"a period after the digit", "2.5 = 3", []Finding{digitLed(1, "2.5")}},
		{"a comma and letters", "2,5offset = 4", []Finding{digitLed(1, "2,5offset")}},
		{"an indexed comma base", "2,5[1] = 3", []Finding{digitLed(1, "2,5")}},
		{"an indexed period base", "2.5[i] = 3", []Finding{digitLed(1, "2.5")}},
		{"a sign after the digit keeps the digit message", "2-offset = 1", []Finding{digitLed(1, "2-offset")}},
		{"a comma target with a second name", "2,5 KM = 1", []Finding{
			{1, Error, "The assignment target 2,5 KM is not a valid parameter name, so nothing is assigned. Use a single name as the target.", CheckMultiTokenTarget},
		}},
		{"a comma index on a comma base keeps both", "2,5[1,5] = 3", []Finding{
			digitLed(1, "2,5"),
			{1, Error, "The number 1,5 is written with a comma, and a PCM number takes a period as its decimal separator. Write the decimal point as a period, as in 12.5, and leave out any thousands separator.", CheckDecimalComma},
		}},
		{"a comma line with no blank is a label, not a target", "2,5=3", []Finding{{1, Error, "This line is the jump label 2,5=3, so it assigns nothing: a parameter name cannot start with a digit. To assign, use a target name that starts with a letter.", CheckAssignmentShapedLabel}}},
		{"a period line with no blank is a label, not a target", "2.5=3", []Finding{{1, Error, "This line is the jump label 2.5=3, so it assigns nothing: a parameter name cannot start with a digit. To assign, use a target name that starts with a letter.", CheckAssignmentShapedLabel}}},
		{"a digit after the first character is a name", "offset2 = 3", nil},
		{"a comparison split keeps quirk 42", "2,5 == 3", []Finding{
			{1, Error, "The linter splits this line at its first =, inside ==, so the assignment target is 2,5, which is not a parameter name. Use == only in a condition.", CheckFirstEqualsSplit},
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, _ := Analyze(test.source, Options{})
			checkFindings(t, got, test.want)
		})
	}
}
