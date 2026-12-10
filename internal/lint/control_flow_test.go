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
			// Quirk 4: the then-cut left no condition between if and then.
			name:   "an if header ending at then reports the missing condition",
			source: "if then\nendif\n",
			want:   []Finding{{1, Error, missingIfConditionMessage}},
		},
		{
			// The first-then cut is a substring match, so a then-led spelling
			// cuts at the first character and leaves the same empty condition.
			name:   "a then-led spelling cuts the condition to empty",
			source: "if thenX == 1 then\nendif\n",
			want:   []Finding{{1, Error, missingIfConditionMessage}},
		},
		{
			// The exact-case gate stands: an uppercase if keeps the header
			// ambiguous, like every other form of this check.
			name:   "an uppercase if with an empty condition stays ambiguous",
			source: "IF then\nendif\n",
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
			name:   "other malformed closers are not among the reported forms",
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
		{
			// The case-line checks are the deliberate flip's content; the
			// pins record today's silence for each shape.
			name:   "a case after caseElse stays silent",
			source: "selectCase x\ncase 1\ncaseElse\ncase 2\nendSelect\n",
		},
		{
			name:   "duplicate case values stay silent",
			source: "selectCase x\ncase 1\ncase 1\nendSelect\n",
		},
		{
			name:   "a reversed to range stays silent",
			source: "selectCase x\ncase 6 to 3\nendSelect\n",
		},
		{
			// The pairing does not vouch for the degraded for header, so its
			// caseElse stays in the selection's walk, as the shipped scan
			// treated the pairings it could not vouch for.
			name:   "a caseElse in a degraded for counts toward the selection",
			source: "selectCase a\nfor i = 1\ncaseElse\nnext\nendSelect\n",
			want:   []Finding{{3, Error, noCaseMessage}},
		},
		{
			name:   "a selection with a degraded closer stays silent",
			source: "selectCase a\ncaseElse\nendSelect junk\n",
		},
		{
			name:   "a selection closed by another block's closer stays silent",
			source: "selectCase a\ncaseElse\nendif\n",
		},
		{
			// The unpaired if keeps its branch statements in the selection's
			// walk, so both stray caseElse lines are judged against it.
			name:   "case lines in an unpaired if count toward the selection",
			source: "selectCase a\nif\ncaseElse\nelse\ncaseElse\nendif\nendSelect\n",
			want:   []Finding{{3, Error, noCaseMessage}, {5, Error, noCaseMessage}},
		},
		{
			name:   "a caseElse in a reliable if's else branch belongs to the nested depth",
			source: "selectCase a\ncase 1\nif x then\nelse\ncaseElse\nendif\ncaseElse\nendSelect\n",
		},
		{
			// A degraded selection anywhere inside marks the pairing around
			// it unreliable, so the outer selection stays silent too.
			name:   "a degraded selectCase inside a selection gates the outer one",
			source: "selectCase a\ncase 1\nif x then\nselectCase\nendSelect\nendif\ncaseElse\nendSelect\n",
		},
		{
			name:   "a caseElse behind a degraded next counts toward the selection",
			source: "selectCase a\nfor i = 1 to 2\ncaseElse\nnext 123\nendSelect\n",
			want:   []Finding{{3, Error, noCaseMessage}},
		},
		{
			// A for closed by the wrong closer keeps its statements in the
			// selection's walk: the pairing does not vouch for it.
			name:   "a caseElse behind a for closed by the wrong closer counts toward the selection",
			source: "selectCase a\nfor i = 1 to 2\ncaseElse\nendif\nendSelect\n",
			want:   []Finding{{3, Error, noCaseMessage}},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			checkFindings(t, caseElseFindings(runFlow(t, test.source)), test.want)
		})
	}
}
