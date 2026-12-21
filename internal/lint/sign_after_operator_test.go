package lint

import "testing"

// signAfterAt spells the sign-after-operator finding out in full, so the
// table pins the wording the guide documents rather than the production
// helper.
func signAfterAt(line int, op string) Finding {
	return Finding{line, Error, "The minus after the operator " + op + " is not a sign here: it has no operand before it. Put the signed operand in parentheses, as in a " + op + " (-1).", CheckSignAfterOperator}
}

// TestSignAfterOperatorFindings runs the whole default analysis, so each
// case pins the line's complete output: the sign-after-operator finding
// and the findings it leaves alone.
func TestSignAfterOperatorFindings(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{"a spaced sign after a comparison in a value", "x = a > -1", []Finding{signAfterAt(1, ">")}},
		{"a spaced sign after a minus", "x = 3 - -1", []Finding{signAfterAt(1, "-")}},
		{"a spaced sign after a times", "x = a * -1", []Finding{signAfterAt(1, "*")}},
		{"a sign glued after a two-character comparison", "x = a>=-1", []Finding{signAfterAt(1, ">=")}},
		{"a sign glued after a power", "x = 2**-3", []Finding{signAfterAt(1, "**")}},
		{"a sign glued after a not-equal", "x = a<>-1", []Finding{signAfterAt(1, "<>")}},
		{"a spaced sign in a condition", "if offset == -1 then\nendif", []Finding{signAfterAt(1, "==")}},
		{"a spaced sign in a for field", "for i = 1 to limit * -1\nnext i", []Finding{signAfterAt(1, "*")}},
		{"a spaced sign in a call argument", "message(sin(a * -2))", []Finding{signAfterAt(1, "*")}},
		{"a spaced sign in the target index", "y[a - -1] = 2", []Finding{signAfterAt(1, "-")}},
		{"one finding per statement", "x = a * -1 and b * -2", []Finding{signAfterAt(1, "*")}},
		{"one finding per statement names the first sign written", "x = a * -1 - -2", []Finding{signAfterAt(1, "*")}},
		{"a glued one-character sign is quirk 44's alone", "x = a*-1", []Finding{
			{1, Error, "The operator characters *- are written together, and PCM has no *- operator. Put the signed operand in parentheses, as in a * (-1).", CheckMergedOperator},
		}},
		{"a sign whose operand continues into a times", "x = 3 - -1 * 2", []Finding{signAfterAt(1, "-")}},
		{"a sign whose operand continues into a times in a comparison", "x = a == -b * 2", []Finding{signAfterAt(1, "==")}},
		{"a sign whose operand continues into a divide", "x = a > -b / 2", []Finding{signAfterAt(1, ">")}},
		{"a sign whose operand continues into a power", "x = 2 * -3 ** 2", []Finding{signAfterAt(1, "*")}},
		{"a signed group before a times is silent", "x = 3 - (-1) * 2", nil},
		{"a leading sign is silent", "x = -1", nil},
		{"a leading sign before a power is silent", "x = -2**2", nil},
		{"a signed group is silent", "x = a * (-1)", nil},
		{"a group that starts with a sign is silent", "x = (-1)", nil},
		{"a sign inside a call argument is silent", "message(sin(-1))", nil},
		{"a binary minus is silent", "x = a - 1", nil},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, _ := Analyze(test.source, Options{})
			checkFindings(t, got, test.want)
		})
	}
}

// plusAfterAt spells the plus form of the sign-after-operator finding.
func plusAfterAt(line int, op string) Finding {
	return Finding{line, Error, "The plus after the operator " + op + " is not a sign here: it has no operand before it. Drop the plus, as in a " + op + " 1.", CheckSignAfterOperator}
}

// TestLeadingPlusFindings pins the leading plus as a sign, read like the
// leading minus, and the plus after an operator as quirk 74's.
func TestLeadingPlusFindings(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{"a plus glued to the assignment = is silent", "x =+1", nil},
		{"a spaced leading plus is silent", "x = +1", nil},
		{"a plus spaced from its number is silent", "x = + 1", nil},
		{"a leading plus on a name is silent", "x = +a", nil},
		{"a leading plus before a power is silent", "x = +2**2", nil},
		{"a group that starts with a plus is silent", "x = (+a) * 2", nil},
		{"a plus inside a call argument is silent", "message(sin(+a))", nil},
		{"a leading plus in a condition is silent", "if +a > 0 then\nendif", nil},
		{"a leading plus in the for fields is silent", "for i = +1 to +3 step +1\nnext i", nil},
		{"a leading plus in a case part is silent", "selectCase a\ncase +2\nx = 1\nendSelect", nil},
		{"a leading plus on quoted text is text-in-arithmetic's alone", `x = +"5"`, []Finding{leadingPlusTextAt(1, `"5"`)}},
		{"a spaced plus after a times", "x = a * +1", []Finding{plusAfterAt(1, "*")}},
		{"a plus glued after a power", "x = 2**+3", []Finding{plusAfterAt(1, "**")}},
		{"a spaced plus in a condition", "if a == +1 then\nendif", []Finding{plusAfterAt(1, "==")}},
		{"a spaced plus after a minus", "x = 3 - +1", []Finding{plusAfterAt(1, "-")}},
		{"a plus whose operand continues into a power", "x = 2 * +3 ** 2", []Finding{plusAfterAt(1, "*")}},
		{"one finding per statement names its sign", "x = a * +1 and b * -2", []Finding{plusAfterAt(1, "*")}},
		{"a glued one-character plus is quirk 44's alone", "x = a*+1", []Finding{
			{1, Error, "The operator characters *+ are written together, and PCM has no *+ operator. Drop the plus, as in a * 1.", CheckMergedOperator},
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, _ := Analyze(test.source, Options{})
			checkFindings(t, got, test.want)
		})
	}
}
