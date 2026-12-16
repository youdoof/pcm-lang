package lint

import "testing"

func TestConditionShapeFindings(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{
			name:   "single = in an if condition",
			source: "if a = b then\nendif\n",
			want:   []Finding{{1, Error, conditionEqualsMessage, CheckSingleEqualsInCondition}},
		},
		{
			name:   "single = in an until condition",
			source: "repeat\nx = 1\nuntil a = b\n",
			want:   []Finding{{3, Error, conditionEqualsMessage, CheckSingleEqualsInCondition}},
		},
		{
			// The until on a repeat line is dropped tail text, not a
			// condition, so its shape is not judged here.
			name:   "single = after an until on the repeat line stays silent",
			source: "repeat f(1) until a = b\nuntil a == b\n",
		},
		{
			name:   "== stays quiet",
			source: "if a == b then\nendif\nuntil a == b\n",
			want:   nil,
		},
		{
			name:   "other comparison operators stay quiet",
			source: "if a < b then\nendif\nif a > b then\nendif\nif a <> b then\nendif\nif a >= b then\nendif\nif a <= b then\nendif\n",
			want:   nil,
		},
		{
			name:   "single = stays quiet in a for header",
			source: "for i = 1 to 3\nnext i\n",
			want:   nil,
		},
		{
			name:   "single = inside a string stays quiet, outside one fires",
			source: "if a = \"b\" then\nendif\nif c == \"x=y\" then\nendif\n",
			want:   []Finding{{1, Error, conditionEqualsMessage, CheckSingleEqualsInCondition}},
		},
		{
			name:   "keyword spellings are matched case-insensitively",
			source: "IF a = b THEN\nENDIF\nUNTIL a = b\n",
			want:   []Finding{{1, Error, conditionEqualsMessage, CheckSingleEqualsInCondition}, {3, Error, conditionEqualsMessage, CheckSingleEqualsInCondition}},
		},
		{
			// The condition is the parser's slot — the text between if and the
			// first then — so a header without then still carries its condition
			// and the single = in it reports, alongside the missing-then error.
			name:   "a header without then still reports its condition's single =",
			source: "if a = b\nendif\n",
			want:   []Finding{{1, Error, conditionEqualsMessage, CheckSingleEqualsInCondition}},
		},
		{
			name:   "unreliable quoting stays silent",
			source: "if a = \"b then\nendif\n",
			want:   nil,
		},
		{
			name:   "a lone = with no left operand stays silent",
			source: "until = 5\nif = b then\nendif\n",
			want:   nil,
		},
		{
			name:   "one report per line",
			source: "if a = b or c = d then\nendif\n",
			want:   []Finding{{1, Error, conditionEqualsMessage, CheckSingleEqualsInCondition}},
		},
		{
			name:   "condition inside call arguments fires",
			source: "if f(a = b) then\nendif\n",
			want:   []Finding{{1, Error, conditionEqualsMessage, CheckSingleEqualsInCondition}},
		},
		{
			// The maintainer-observed mis-lint: written with a single = where
			// PCM compares with ==. The stopgap check already reports it, so
			// the pin records a firing shape; the bare operands below are the
			// shapes that stay silent until the flip.
			name:   "the observed mis-lint fires: a parameter compared with one =",
			source: "if foo = 0 then\nendif\n",
			want:   []Finding{{1, Error, conditionEqualsMessage, CheckSingleEqualsInCondition}},
		},
		{
			// Quirk 2, activated at the flip: a condition that is one bare
			// literal cannot be a Boolean test.
			name:   "a bare number condition is quirk 2's error",
			source: "if 3 then\nendif\n",
			want:   []Finding{{1, Error, conditionBareLiteralMessage, CheckNonBooleanCondition}},
		},
		{
			name:   "a bare quoted condition is quirk 2's error",
			source: "if \"ready\" then\nendif\n",
			want:   []Finding{{1, Error, conditionBareLiteralMessage, CheckNonBooleanCondition}},
		},
		{
			name:   "a bare fractional number condition is quirk 2's error",
			source: "repeat\nx = 1\nuntil 4.9\n",
			want:   []Finding{{3, Error, conditionBareLiteralMessage, CheckNonBooleanCondition}},
		},
		{
			name:   "a signed number is an expression, not a bare literal",
			source: "if -3 then\nendif\n",
		},
		{
			name:   "a parenthesized literal is a group, not a bare literal",
			source: "if (3) then\nendif\n",
		},
		{
			name:   "a Boolean literal condition stays quiet",
			source: "if true then\nendif\nrepeat\nx = 1\nuntil false\n",
		},
		{
			name:   "a name condition may hold a Boolean and stays quiet",
			source: "if ready then\nendif\nuntil done\n",
		},
		{
			name:   "a selectCase test is a value, not a Boolean test, and stays quiet",
			source: "selectCase 3\ncase 3\n    a = 1\nendSelect\n",
		},
		{
			// The parser reads this line as a command, not an if; the check
			// keeps the masked-token scan for it so the finding survives.
			name:   "a glued if keyword still fires",
			source: "if(a = b) then\nendif\n",
			want:   []Finding{{1, Error, conditionEqualsMessage, CheckSingleEqualsInCondition}},
		},
		{
			// The shipped scan covered the whole line after the leading
			// keyword; the flip narrowed the check to the parsed condition
			// slot, so the shape is silent now.
			name:   "a bare = after then is no longer part of the condition",
			source: "if a == b then c = 1\n",
		},
		{
			name:   "a quoted until condition contributes no operator",
			source: "until status = \"done=y\"\n",
			want:   []Finding{{1, Error, conditionEqualsMessage, CheckSingleEqualsInCondition}},
		},
		{
			name:   "a quoted comparison in an until condition stays quiet",
			source: "until status == \"done=y\"\n",
			want:   nil,
		},
		{
			// The until the parser finds sits inside the string, so the
			// extracted condition fragment does not quote cleanly and the
			// line stays silent, like the masked scan's view of it.
			name:   "an until inside a quoted string keeps the line silent",
			source: "repeat a = \"qq until ww\" y = \"z = 1\"\n",
			want:   nil,
		},
		{
			// A repeat line's whole tail is dropped: neither the glued
			// keyword nor the until in it is a condition the check reads.
			name:   "a repeat line's tail draws no condition finding",
			source: "repeat if(a=1) then z until b = 2\nuntil b == 2\n",
		},
		{
			// The parser reads a keyword glued to a parenthesis as a command,
			// not a keyword line; the masked-token scan keeps the finding.
			name:   "a glued until keyword still fires",
			source: "until(a = b)\n",
			want:   []Finding{{1, Error, conditionEqualsMessage, CheckSingleEqualsInCondition}},
		},
		{
			// The parser cuts at the first then, here inside a string, so
			// the slot's quoting never closes and the slot stays silent.
			name:   "a condition the then cut leaves with open quoting stays silent",
			source: "if x = \"a then b\" then\nendif\n",
		},
		{
			name:   "a glued repeat keyword still fires",
			source: "repeat(x = 1) until a = b\n",
			want:   []Finding{{1, Error, conditionEqualsMessage, CheckSingleEqualsInCondition}},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			checkFindings(t, conditionShapeFindings(parseSource(t, test.source)), test.want)
		})
	}
}
