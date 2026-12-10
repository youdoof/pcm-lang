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
			want:   []Finding{{1, Error, conditionEqualsMessage}},
		},
		{
			name:   "single = in an until condition",
			source: "repeat\nx = 1\nuntil a = b\n",
			want:   []Finding{{3, Error, conditionEqualsMessage}},
		},
		{
			name:   "single = in an inline repeat condition",
			source: "repeat f(1) until a = b\n",
			want:   []Finding{{1, Error, conditionEqualsMessage}},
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
			want:   []Finding{{1, Error, conditionEqualsMessage}},
		},
		{
			name:   "keyword spellings are matched case-insensitively",
			source: "IF a = b THEN\nENDIF\nUNTIL a = b\n",
			want:   []Finding{{1, Error, conditionEqualsMessage}, {3, Error, conditionEqualsMessage}},
		},
		{
			name:   "if without then stays silent here",
			source: "if a = b\nendif\n",
			want:   nil,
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
			want:   []Finding{{1, Error, conditionEqualsMessage}},
		},
		{
			name:   "condition inside call arguments fires",
			source: "if f(a = b) then\nendif\n",
			want:   []Finding{{1, Error, conditionEqualsMessage}},
		},
		{
			// The maintainer-observed mis-lint: written with a single = where
			// PCM compares with ==. The stopgap check already reports it, so
			// the pin records a firing shape; the bare operands below are the
			// shapes that stay silent until the flip.
			name:   "the observed mis-lint fires: a parameter compared with one =",
			source: "if foo = 0 then\nendif\n",
			want:   []Finding{{1, Error, conditionEqualsMessage}},
		},
		{
			// A bare operand cannot be a Boolean test; reporting it is the
			// condition-validity finding the flip adds.
			name:   "a bare number condition stays silent",
			source: "if 3 then\nendif\n",
			want:   nil,
		},
		{
			name:   "a bare quoted condition stays silent",
			source: "if \"ready\" then\nendif\n",
			want:   nil,
		},
		{
			// The parser reads this line as a command, not an if; the check
			// keeps the masked-token scan for it so the finding survives.
			name:   "a glued if keyword still fires",
			source: "if(a = b) then\nendif\n",
			want:   []Finding{{1, Error, conditionEqualsMessage}},
		},
		{
			// The shipped scan covers the whole line after the leading
			// keyword; narrowing it to the parsed condition slot is the
			// flip's decision.
			name:   "a bare = after then still fires",
			source: "if a == b then c = 1\n",
			want:   []Finding{{1, Error, conditionEqualsMessage}},
		},
		{
			name:   "a quoted until condition contributes no operator",
			source: "until status = \"done=y\"\n",
			want:   []Finding{{1, Error, conditionEqualsMessage}},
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
			// The repeat reports the condition once; the inline body shares
			// the line and must not report it again.
			name:   "an inline repeat reports its line once",
			source: "repeat if(a=1) then z until b = 2\n",
			want:   []Finding{{1, Error, conditionEqualsMessage}},
		},
		{
			// The parser reads a keyword glued to a parenthesis as a command,
			// not a keyword line; the masked-token scan keeps the finding.
			name:   "a glued until keyword still fires",
			source: "until(a = b)\n",
			want:   []Finding{{1, Error, conditionEqualsMessage}},
		},
		{
			name:   "a glued repeat keyword still fires",
			source: "repeat(x = 1) until a = b\n",
			want:   []Finding{{1, Error, conditionEqualsMessage}},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			checkFindings(t, conditionShapeFindings(parseSource(t, test.source)), test.want)
		})
	}
}
