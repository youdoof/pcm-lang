package lint

import "testing"

func TestStringIndexFindings(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{
			name:   "literal index is reported",
			source: "x = a[\"k\"]\n",
			want: []Finding{
				{1, Error, "The index is a string literal, not a number; this access reports an internal evaluation error and falls back to element 9999. Use the number without quotes."},
			},
		},
		{
			name:   "name index stays quiet",
			source: "x = a[k]\n",
		},
		{
			name:   "brackets inside a string literal are masked away",
			source: "x = \"a[i]\"\n",
		},
		{
			name:   "an unterminated line stays silent here",
			source: "x = a[\"k\n",
		},
		// The cases below pin the shapes the tree port keeps or adds, so the
		// flip (ticket 14) decides over each of them deliberately.
		{
			name:   "an indexed assignment target is scanned",
			source: "offsets[\"4\"] = 12\n",
			want: []Finding{
				{1, Error, "The index is a string literal, not a number; this access reports an internal evaluation error and falls back to element 9999. Use the number without quotes."},
			},
		},
		{
			// The condition slot is not parsed into an expression yet, so the
			// statement keeps the masked line scan.
			name:   "a condition slot keeps the line scan",
			source: "if a[\"k\"] == 1 then\nendif\n",
			want: []Finding{
				{1, Error, "The index is a string literal, not a number; this access reports an internal evaluation error and falls back to element 9999. Use the number without quotes."},
			},
		},
		{
			// A goto destination is text, not an expression, so the line keeps
			// the scan.
			name:   "a goto destination keeps the line scan",
			source: "goto a[\"k\"]\n",
			want: []Finding{
				{1, Error, "The index is a string literal, not a number; this access reports an internal evaluation error and falls back to element 9999. Use the number without quotes."},
			},
		},
		{
			name:   "a nested literal index is reported once",
			source: "x = a[b[\"k\"]]\n",
			want: []Finding{
				{1, Error, "The index is a string literal, not a number; this access reports an internal evaluation error and falls back to element 9999. Use the number without quotes."},
			},
		},
		{
			name:   "a literal index inside a call argument is found",
			source: "x = f(a[\"k\"])\n",
			want: []Finding{
				{1, Error, "The index is a string literal, not a number; this access reports an internal evaluation error and falls back to element 9999. Use the number without quotes."},
			},
		},
		{
			name:   "a literal index on a dotted chain is found",
			source: "x = a.b[\"k\"]\n",
			want: []Finding{
				{1, Error, "The index is a string literal, not a number; this access reports an internal evaluation error and falls back to element 9999. Use the number without quotes."},
			},
		},
		{
			// The value does not parse whole, so the line keeps the scan that
			// sees the bracket pair as written.
			name:   "a degraded value keeps the line scan",
			source: "x = a[\"k\"]junk\n",
			want: []Finding{
				{1, Error, "The index is a string literal, not a number; this access reports an internal evaluation error and falls back to element 9999. Use the number without quotes."},
			},
		},
		{
			// The index does not parse whole; the inner pair still fires.
			name:   "a degraded index keeps the line scan",
			source: "a[b[\"k\"]c] = 1\n",
			want: []Finding{
				{1, Error, "The index is a string literal, not a number; this access reports an internal evaluation error and falls back to element 9999. Use the number without quotes."},
			},
		},
		{
			// The tree represents the physical line twice (the repeat header
			// and its inline body statement); the check reports at most once
			// per line, as the line scan did.
			name:   "an inline repeat does not report twice",
			source: "repeat a[\"k\"] = 1 until y\n",
			want: []Finding{
				{1, Error, "The index is a string literal, not a number; this access reports an internal evaluation error and falls back to element 9999. Use the number without quotes."},
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			checkFindings(t, stringIndexFindings(parseSource(t, test.source)), test.want)
		})
	}
}
