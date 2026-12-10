package lint

import "testing"

func TestMalformedHeaderFindings(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{
			name:   "if without then",
			source: "if x\nendif\n",
			want:   []Finding{{1, Error, missingThenMessage}},
		},
		{
			name:   "bare if",
			source: "if\n",
			want:   []Finding{{1, Error, missingThenMessage}},
		},
		{
			name:   "if with then stays quiet",
			source: "if x then\nendif\n",
		},
		{
			name:   "compact )then stays quiet",
			source: "if (x)then\nendif\n",
		},
		{
			name:   "then in other casing stays ambiguous",
			source: "if x THEN\nendif\n",
		},
		{
			name:   "unreliable quoting stays ambiguous",
			source: "if \"x then\n",
		},
		{
			name:   "bare selectCase",
			source: "selectCase\nendSelect\n",
			want:   []Finding{{1, Error, missingTestMessage}},
		},
		{
			name:   "folded bare selectCase",
			source: "SELECTCASE\nendSelect\n",
			want:   []Finding{{1, Error, missingTestMessage}},
		},
		{
			name:   "selectCase with a test stays quiet",
			source: "selectCase x\nendSelect\n",
		},
		{
			name:   "bare until",
			source: "repeat\nuntil\n",
			want:   []Finding{{2, Error, missingConditionMessage}},
		},
		{
			name:   "folded bare until",
			source: "repeat\nUNTIL\n",
			want:   []Finding{{2, Error, missingConditionMessage}},
		},
		{
			name:   "until with a condition stays quiet",
			source: "repeat\nuntil x\n",
		},
		{
			name:   "other malformed closers are not among the three forms",
			source: "if x then\nendif extra\n",
		},
		{
			name: "an uppercase if stays ambiguous",
			// The shipped check required a lowercase `if` first word; the
			// parser folds keyword casing, so the exact-case gate stays
			// textual here until the flip decides it.
			source: "IF ready\nendif\n",
		},
		{
			name:   "a malformed header inside a block is still reported",
			source: "for i = 1 to 2\nif b\nnext i\n",
			want:   []Finding{{2, Error, missingThenMessage}},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			checkFindings(t, malformedHeaderFindings(parseSource(t, test.source)), test.want)
		})
	}
}

func TestMissingThenMirrorsTheBoundaryShape(t *testing.T) {
	tests := []struct {
		name       string
		tail       []string
		maskedCode string
		want       bool
	}{
		{"condition without then", []string{"x"}, "if x", true},
		{"bare if", nil, "if", true},
		{"then at the end", []string{"x", "then"}, "if x then", false},
		{"compact )then", []string{"x)then"}, "if x)then", false},
		{"then in other casing", []string{"x", "THEN"}, "if x THEN", false},
		{"then with trailing text", []string{"x", "then", "extra"}, "if x then extra", true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := missingThen(test.tail, test.maskedCode); got != test.want {
				t.Fatalf("missingThen(%q, %q) = %v, want %v", test.tail, test.maskedCode, got, test.want)
			}
		})
	}
}

func TestCaseElseFindings(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{
			name:   "caseElse without a case",
			source: "selectCase x\ncaseElse\nendSelect\n",
			want:   []Finding{{2, Error, noCaseMessage}},
		},
		{
			name:   "a case before caseElse stays quiet",
			source: "selectCase x\ncase 1\ncaseElse\nendSelect\n",
		},
		{
			name:   "a later caseElse after a case stays quiet",
			source: "selectCase x\ncaseElse\ncase 1\ncaseElse\nendSelect\n",
			want:   []Finding{{2, Error, noCaseMessage}},
		},
		{
			name:   "caseElse inside a nested block belongs to the nested depth",
			source: "selectCase x\ncase 1\nif y then\ncaseElse\nendif\nendSelect\n",
		},
		{
			name:   "a nested select owns its own caseElse",
			source: "selectCase x\ncase 1\nselectCase y\ncaseElse\nendSelect\nendSelect\n",
			want:   []Finding{{4, Error, noCaseMessage}},
		},
		{
			name:   "an unclosed select stays silent",
			source: "selectCase x\ncaseElse\n",
		},
		{
			name:   "an uncertain select stays silent",
			source: "selectCase x\nselectCase\ncaseElse\nendSelect\nendSelect\n",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			lines := sourceLines(test.source)
			blocks, _ := scanBlocks(lines)
			checkFindings(t, caseElseFindings(lines, blocks), test.want)
		})
	}
}

func TestFirstMarkerFoldsTheFirstWord(t *testing.T) {
	tests := []struct {
		maskedCode string
		want       string
	}{
		{"Case 1", "case"},
		{"CASEELSE", "caseelse"},
		{"x = 1", "x"},
		{"", ""},
	}
	for _, test := range tests {
		if got := firstMarker(test.maskedCode); got != test.want {
			t.Fatalf("firstMarker(%q) = %q, want %q", test.maskedCode, got, test.want)
		}
	}
}
