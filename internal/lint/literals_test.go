package lint

import "testing"

func TestHasStringLiteralIndexRecognizesOnlyTheLiteralForm(t *testing.T) {
	// Inputs are masked code: bytes inside a quoted literal are quotes, so
	// brackets inside a literal never reach the scan.
	tests := []struct {
		name       string
		maskedCode string
		want       bool
	}{
		{"string literal index", `a[""]`, true},
		{"literal index inside a nested access", `a[b[""]]`, true},
		{"spaced literal index", `a[ ""]`, true},
		{"name index", `a[x]`, false},
		{"numeric index", `a[1]`, false},
		{"literal plus expression", `a["" + b]`, false},
		{"empty index", `a[]`, false},
		{"unclosed bracket", `a["`, false},
		{"no brackets at all", `a = 1`, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := hasStringLiteralIndex(test.maskedCode); got != test.want {
				t.Fatalf("hasStringLiteralIndex(%q) = %v, want %v", test.maskedCode, got, test.want)
			}
		})
	}
}

func TestIsQuotedLiteral(t *testing.T) {
	tests := []struct {
		name string
		text string
		want bool
	}{
		{"empty literal", `""`, true},
		{"masked literal body", `""""""`, true},
		{"surrounding spaces", ` "" `, true},
		{"single quote", `"`, false},
		{"literal plus expression", `"" + b`, false},
		{"two literals are not one literal", ` "" "" `, false},
		{"empty text", ``, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := isQuotedLiteral(test.text); got != test.want {
				t.Fatalf("isQuotedLiteral(%q) = %v, want %v", test.text, got, test.want)
			}
		})
	}
}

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
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			checkFindings(t, stringIndexFindings(sourceLines(test.source)), test.want)
		})
	}
}

func TestUnterminatedStringFindings(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{
			name:   "unterminated quote",
			source: "x = \"abc\n",
			want: []Finding{
				{1, Error, "This string literal has no closing quote."},
			},
		},
		{
			name:   "a comment cut can remove the closing quote",
			source: "x = \"a//b\"\n",
			want: []Finding{
				{1, Error, "This string literal has no closing quote."},
			},
		},
		{
			name:   "closed quotes stay quiet",
			source: "x = \"ok\"\n",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			checkFindings(t, unterminatedStringFindings(sourceLines(test.source)), test.want)
		})
	}
}
