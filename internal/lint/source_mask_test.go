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

func TestIsJumpLabel(t *testing.T) {
	tests := []struct {
		text string
		want bool
	}{
		{"200", true},
		{"done:", true},
		{"2offset=12", true},
		{"if ready then", false},
		{"for bin = 1 to 2", false},
		{"repeat", false},
		{"selectCase x", false},
		{"x = 1", false},
		{"done: x = 1", false},
		{"a(b):", false},
		{"if:", true},
		{"for:", true},
		// The repeat prefix matches without a word boundary, like the
		// scanner's closer prefixes, so a label spelled after it is not a
		// jump label here.
		{"repeatReady:", false},
	}
	for _, test := range tests {
		if got := isJumpLabel(test.text); got != test.want {
			t.Fatalf("isJumpLabel(%q) = %v, want %v", test.text, got, test.want)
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
