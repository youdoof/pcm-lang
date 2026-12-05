package lint

import "testing"

func TestExtraExpressionFindings(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{
			name:   "and and or in one group",
			source: "x = a and b or c\n",
			want:   []Finding{{1, Warning, andOrGroupingMessage}},
		},
		{
			name:   "chained power",
			source: "x = 2**3**2\n",
			want:   []Finding{{1, Warning, powerGroupingMessage}},
		},
		{
			name:   "both warnings on one line keep the and/or check first",
			source: "x = a and b or c + 2**3**2\n",
			want: []Finding{
				{1, Warning, andOrGroupingMessage},
				{1, Warning, powerGroupingMessage},
			},
		},
		{
			name:   "inner parentheses keep the grouping explicit",
			source: "x = (a and b) or c\n",
		},
		{
			name:   "an unbalanced line is left to the default checks",
			source: "x = (a and b or c\n",
		},
		{
			name:   "an unreliable line stays silent",
			source: "x = \"a and b or c\n",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			checkFindings(t, extraExpressionFindings(sourceLines(test.source)), test.want)
		})
	}
}

func TestCaseTwinFindings(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{
			name:   "a case-distinct spelling is reported once at the later line",
			source: "a = 1\nA = 2\n",
			want: []Finding{
				{2, Warning, "A defines a separate parameter from a; PCM names are case-sensitive."},
			},
		},
		{
			name:   "repeating a spelling stays quiet",
			source: "a = 1\na = 2\n",
		},
		{
			name:   "each new spelling is reported against the first",
			source: "aB = 1\nAB = 2\nAb = 3\n",
			want: []Finding{
				{2, Warning, "AB defines a separate parameter from aB; PCM names are case-sensitive."},
				{3, Warning, "Ab defines a separate parameter from aB; PCM names are case-sensitive."},
			},
		},
		{
			name:   "call names are not parameters",
			source: "foo(x)\nFOO(y)\n",
		},
		{
			name:   "a goto target is a label",
			source: "goto x\ngoto X\n",
		},
		{
			name:   "Boolean literals stay out",
			source: "x = True\ny = TRUE\n",
		},
		{
			name:   "keywords stay out",
			source: "then = 1\nTHEN = 2\n",
		},
		{
			name:   "an indexed base counts as a name",
			source: "a[1] = 2\nA[1] = 3\n",
			want: []Finding{
				{2, Warning, "A defines a separate parameter from a; PCM names are case-sensitive."},
			},
		},
		{
			name:   "an unreliable line stays silent",
			source: "a = \"x\nA = 2\n",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			checkFindings(t, caseTwinFindings(sourceLines(test.source)), test.want)
		})
	}
}
