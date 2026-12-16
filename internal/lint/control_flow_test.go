package lint

import "testing"

func TestMalformedHeaderFindings(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{
			// SRC-STM-09's reading: a header without then is complete, its
			// condition the rest of the line (the then-less header row).
			name:   "a then-less if header stays quiet",
			source: "if x\nendif\n",
		},
		{
			name:   "a then-less if header with a parenthesized condition stays quiet",
			source: "if (x == 1)\nendif\n",
		},
		{
			// A bare if has nothing to test: quirk 4's empty condition.
			name:   "bare if reports the missing condition",
			source: "if\n",
			want:   []Finding{{1, Error, missingIfConditionMessage, CheckMalformedBlockHeader}},
		},
		{
			name:   "text after then",
			source: "if x then y = 1\nendif\n",
			want:   []Finding{{1, Error, textAfterThenMessage, CheckMalformedBlockHeader}},
		},
		{
			name:   "a quoted literal after then",
			source: "if x then \"done\"\nendif\n",
			want:   []Finding{{1, Error, textAfterThenMessage, CheckMalformedBlockHeader}},
		},
		{
			name:   "text after a compact )then",
			source: "if (x)then y\nendif\n",
			want:   []Finding{{1, Error, textAfterThenMessage, CheckMalformedBlockHeader}},
		},
		{
			name:   "a comment after then stays quiet",
			source: "if x then // note\nendif\n",
		},
		{
			// The empty condition wins: one finding per header.
			name:   "text after a then that leaves no condition reports the condition",
			source: "if then y = 1\nendif\n",
			want:   []Finding{{1, Error, missingIfConditionMessage, CheckMalformedBlockHeader}},
		},
		{
			// Quirk 4's truncated cut: the first then sits inside a name, so
			// the tail after it is that cut's text, with no separate finding.
			name:   "a then inside a name is the truncated cut",
			source: "if athena == 1 then\nendif\n",
		},
		{
			name:   "a then inside a quoted string is the truncated cut",
			source: "if x == \"then\" then\nendif\n",
		},
		{
			name:   "a then running on into a name is not the cut word",
			source: "if x == 1 thenx\nendif\n",
		},
		{
			name:   "if with then stays quiet",
			source: "if x then\nendif\n",
		},
		{
			// Quirk 4: the then-cut left no condition between if and then.
			name:   "an if header ending at then reports the missing condition",
			source: "if then\nendif\n",
			want:   []Finding{{1, Error, missingIfConditionMessage, CheckMalformedBlockHeader}},
		},
		{
			// The first-then cut is a substring match, so a then-led spelling
			// cuts at the first character and leaves the same empty condition.
			name:   "a then-led spelling cuts the condition to empty",
			source: "if thenX == 1 then\nendif\n",
			want:   []Finding{{1, Error, missingIfConditionMessage, CheckMalformedBlockHeader}},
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
			// The cut is exact-case, so THEN is part of a then-less header's
			// condition and the header stays quiet.
			name:   "then in other casing is part of the condition",
			source: "if x THEN y\nendif\n",
		},
		{
			name:   "unreliable quoting stays ambiguous",
			source: "if \"x then\n",
		},
		{
			name:   "bare selectCase",
			source: "selectCase\nendSelect\n",
			want:   []Finding{{1, Error, missingTestMessage, CheckMalformedBlockHeader}},
		},
		{
			name:   "folded bare selectCase",
			source: "SELECTCASE\nendSelect\n",
			want:   []Finding{{1, Error, missingTestMessage, CheckMalformedBlockHeader}},
		},
		{
			name:   "selectCase with a test stays quiet",
			source: "selectCase x\nendSelect\n",
		},
		{
			name:   "bare until",
			source: "repeat\nuntil\n",
			want:   []Finding{{2, Error, missingConditionMessage, CheckMalformedBlockHeader}},
		},
		{
			name:   "folded bare until",
			source: "repeat\nUNTIL\n",
			want:   []Finding{{2, Error, missingConditionMessage, CheckMalformedBlockHeader}},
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
			source: "for i = 1 to 2\nif b then c\nnext i\n",
			want:   []Finding{{2, Error, textAfterThenMessage, CheckMalformedBlockHeader}},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			checkFindings(t, malformedHeaderFindings(parseSource(t, test.source)), test.want)
		})
	}
}

func TestTextAfterThenFollowsTheParserCut(t *testing.T) {
	tests := []struct {
		name string
		text string
		want bool
	}{
		{"then-less header", "if x", false},
		{"bare if", "if", false},
		{"then at the end", "if x then", false},
		{"then then spaces", "if x then   ", false},
		{"compact )then", "if (x)then", false},
		{"text after then", "if x then extra", true},
		{"tab before then", "if x\tthen extra", true},
		{"text after compact )then", "if (x)then extra", true},
		{"then in other casing", "if x THEN extra", false},
		{"then inside a name", "if athena then extra", false},
		{"then running into a name", "if x thenx", false},
		{"then followed by an operator", "if x then+1", true},
		{"then inside a quoted literal after a space", `if "a then b" == c then`, false},
		{"then after a closed literal", `if x == "a" then b`, true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := textAfterThen(test.text); got != test.want {
				t.Fatalf("textAfterThen(%q) = %v, want %v", test.text, got, test.want)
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
			want:   []Finding{{2, Error, noCaseMessage, CheckCaseElseWithoutCase}},
		},
		{
			name:   "a case before caseElse stays quiet",
			source: "selectCase x\ncase 1\ncaseElse\nendSelect\n",
		},
		{
			name:   "a later caseElse after a case stays quiet",
			source: "selectCase x\ncaseElse\ncase 1\ncaseElse\nendSelect\n",
			want:   []Finding{{2, Error, noCaseMessage, CheckCaseElseWithoutCase}},
		},
		{
			name:   "caseElse inside a nested block belongs to the nested depth",
			source: "selectCase x\ncase 1\nif y then\ncaseElse\nendif\nendSelect\n",
		},
		{
			name:   "a nested select owns its own caseElse",
			source: "selectCase x\ncase 1\nselectCase y\ncaseElse\nendSelect\nendSelect\n",
			want:   []Finding{{4, Error, noCaseMessage, CheckCaseElseWithoutCase}},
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
			want:   []Finding{{3, Error, noCaseMessage, CheckCaseElseWithoutCase}},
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
			want:   []Finding{{3, Error, noCaseMessage, CheckCaseElseWithoutCase}, {5, Error, noCaseMessage, CheckCaseElseWithoutCase}},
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
			want:   []Finding{{3, Error, noCaseMessage, CheckCaseElseWithoutCase}},
		},
		{
			// A for closed by the wrong closer keeps its statements in the
			// selection's walk: the pairing does not vouch for it.
			name:   "a caseElse behind a for closed by the wrong closer counts toward the selection",
			source: "selectCase a\nfor i = 1 to 2\ncaseElse\nendif\nendSelect\n",
			want:   []Finding{{3, Error, noCaseMessage, CheckCaseElseWithoutCase}},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			checkFindings(t, caseElseFindings(runFlow(t, test.source)), test.want)
		})
	}
}
