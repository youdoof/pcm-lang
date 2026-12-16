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
		{"a glued one-character sign is quirk 44's alone", "x = a*-1", []Finding{
			{1, Error, "The operator characters *- are written together, and PCM has no *- operator. Put the signed operand in parentheses, as in a * (-1).", CheckMergedOperator},
		}},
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
