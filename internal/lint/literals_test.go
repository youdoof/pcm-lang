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
