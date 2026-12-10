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
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			lines := sourceLines(test.source)
			checkFindings(t, conditionShapeFindings(lines), test.want)
		})
	}
}
