package lint

import "testing"

// The masking and jump-label helpers are the shared machinery every
// statement-level check reads its lines through; their branches are pinned
// directly.
func TestMaskStrings(t *testing.T) {
	tests := []struct {
		text       string
		masked     string
		wellQuoted bool
	}{
		{"plain", "plain", true},
		{`x = "a b"`, `x = """""`, true},
		{`x = "a""b"`, `x = """"""`, true},
		{`x = "a`, `x = ""`, false},
		{"no quotes at all", "no quotes at all", true},
	}
	for _, test := range tests {
		masked, ok := maskStrings(test.text)
		if masked != test.masked || ok != test.wellQuoted {
			t.Fatalf("maskStrings(%q) = %q, %v; want %q, %v", test.text, masked, ok, test.masked, test.wellQuoted)
		}
	}
}

func TestCaseElseTailNeedsTheKeyword(t *testing.T) {
	if got := caseElseTail("caseElse extra"); got != "extra" {
		t.Fatalf("caseElseTail = %q", got)
	}
	if got := caseElseTail("case 1"); got != "" {
		t.Fatalf("caseElseTail(case line) = %q", got)
	}
}
