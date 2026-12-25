package lint

import "testing"

// runTreeBlocks parses the source and walks the
// tree's boundary events through the shipped pairing: the reliably paired
// blocks the terminator checks judge, and the malformed-closer findings.
func runTreeBlocks(t *testing.T, source string) ([]block, []Finding, int) {
	t.Helper()
	tree := parseSource(t, source)
	return scanTreeBlocks(tree)
}

// The missing-terminator expectations, re-expressed over the tree walk: the
// same silences and reports the preprocessed-line scan produced, judged
// from the parser's statements.
func TestTerminatorFindingsOverTheTree(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{
			name:   "unclosed reliable if",
			source: "if a then\nx = 1\n",
			want:   []Finding{{1, Error, "Missing endif for this if block.", CheckUnclosedBlock}},
		},
		{
			name:   "a malformed opener silences its own and its ancestor's kind",
			source: "if a then\nif \"b\nendif\n",
		},
		{
			// Only a lower-case if pairs: a miscased opener is no boundary,
			// so the endif closes the outer if (quirk 68).
			name:   "a miscased if opener takes no part in the pairing",
			source: "if a then\nIF b\nendif\n",
		},
		{
			// A then-less header is a reliable opener: the reference pairs if
			// blocks by their if and endif lines alone.
			name:   "a then-less if header pairs like any if",
			source: "if a then\nif b\nendif\n",
			want:   []Finding{{1, Error, "Missing endif for this if block.", CheckUnclosedBlock}},
		},
		{
			name:   "other kinds keep reporting around a malformed opener",
			source: "for i = 1 to 2\nif \"b\n",
			want:   []Finding{{1, Error, "Missing next for this for block.", CheckUnclosedBlock}},
		},
		{
			name:   "uncertain unclosed openings stay silent",
			source: "for i = 1 to 2\nfor j\n",
		},
		{
			name:   "crossed closers stay silent",
			source: "if a then\nfor b = 1 to 2\nendif\nnext b\n",
		},
		{
			name:   "a crossed close poisons the ancestor openings",
			source: "if a then\nfor i = 1 to 2\nif b then\nnext i\nendif\n",
		},
		{
			name:   "stray closers pair nothing",
			source: "endif\nnext i\nuntil x\nendSelect\n",
		},
		{
			// There is no one-line form: the reference opens a repeat on
			// the keyword whatever follows, and an until on the repeat line
			// closes nothing, so the loop is missing its until.
			name:   "an until on the repeat line leaves the loop unclosed",
			source: "repeat x = 1 until done\n",
			want:   []Finding{{1, Error, "Missing until for this repeat block.", CheckUnclosedBlock}},
		},
		{
			name:   "a repeat line holding only an until is unclosed",
			source: "repeat until done\nx = 1\n",
			want:   []Finding{{1, Error, "Missing until for this repeat block.", CheckUnclosedBlock}},
		},
		{
			name:   "a repeat with any tail is a reliable opener",
			source: "REPEAT x = 1\ny = 2\n",
			want:   []Finding{{1, Error, "Missing until for this repeat block.", CheckUnclosedBlock}},
		},
		{
			// A later repeat nests inside the one-line opener and takes the
			// only until, so the outer opener is the one left unclosed.
			name:   "a later repeat block takes the until and the repeat line stays open",
			source: "repeat x = 1 until x > 0\nrepeat\ny = 1\nuntil y > 2\n",
			want:   []Finding{{1, Error, "Missing until for this repeat block.", CheckUnclosedBlock}},
		},
		{
			name:   "a repeat tail with unclosed quoting stays uncertain",
			source: "repeat x = \"a\ny = 2\n",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			blocks, _, _ := runTreeBlocks(t, test.source)
			checkFindings(t, blockFindings(blocks), test.want)
		})
	}
}

// The flow pass's own contribution: a repeat line's tail is dropped text,
// so the walk sees the one boundary event the line carries, and the glued
// closer prefixes the parser's whole-word contract does not model keep
// pairing exactly as the guide documents.
func TestTreeWalkFlowPassShapes(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{
			name: "a glued identifier closer pairs the block and draws no report",
			// docs/lint.md, "Missing block terminator": nextbin counts as a
			// closer, and the index-mismatch check judges the name it carries.
			source: "for bin = 1 to 3\ntotal = total + bin\nnextbin\n",
		},
		{
			name: "a repeat line's tail adds no boundary event",
			// The tail `nextstep=0 until done` is dropped text; seeing it as
			// its own closer would draw a malformed-closer report.
			source: "for i = 1 to 2\nrepeat nextstep=0 until done\nuntil i > 1\nnext i\n",
		},
		{
			// The reference's capture: the next until line closes the
			// one-line opener, and nothing in the pairing is wrong.
			name:   "a later until closes a repeat line that carries one",
			source: "repeat x = 1 until done\ny = 2\nuntil y > 2\n",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			blocks, malformed, _ := runTreeBlocks(t, test.source)
			checkFindings(t, blockFindings(blocks), test.want)
			checkFindings(t, malformed, test.want)
		})
	}
}

// The dropped count the coverage notes report: the openings the walk pushed
// minus the blocks it returned, the same discard counter the preprocessed
// line scan kept, now derived from the parser's statements. The table pins
// the count on the shapes the notes' own expectations use.
func TestTreeWalkDroppedCount(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   int
	}{
		{
			name:   "clean pairing drops nothing",
			source: "if a then\nendif\n",
			want:   0,
		},
		{
			name:   "crossed closers drop both openings",
			source: "if a then\nfor b = 1 to 2\nendif\nnext b\n",
			want:   2,
		},
		{
			name:   "a malformed opener drops its block",
			source: "if \"a\nendif\n",
			want:   1,
		},
		{
			name:   "a miscased if opener is pushed and dropped nowhere",
			source: "IF a\nendif\n",
			want:   0,
		},
		{
			name:   "a then-less if header is not dropped",
			source: "if a\nendif\n",
			want:   0,
		},
		{
			name:   "an unclosed reliable block still counts as returned",
			source: "if a then\n",
			want:   0,
		},
		{
			name:   "a malformed opener silencing its kind drops both",
			source: "if a then\nif \"b\nendif\n",
			want:   2,
		},
		{
			name:   "stray closers push nothing and drop nothing",
			source: "endif\nnext i\nuntil x\nendSelect\n",
			want:   0,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, _, dropped := runTreeBlocks(t, test.source)
			if dropped != test.want {
				t.Fatalf("dropped %d, want %d", dropped, test.want)
			}
		})
	}
}

// The for/next index mismatch table, re-expressed over the tree walk.
func TestTerminatorMismatchOverTheTree(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{
			name:   "matching for and next stay quiet",
			source: "for i = 1 to 2\nnext i\n",
		},
		{
			name:   "mismatched next index",
			source: "for i = 1 to 2\nnext j\n",
			want:   []Finding{{2, Error, "Expected index i after next to match this for block.", CheckNextIndexMismatch}},
		},
		{
			name:   "non-name for index stays quiet",
			source: "for 1a = 1 to 2\nnext j\n",
		},
		{
			name:   "non-name next index stays quiet",
			source: "for i = 1 to 2\nnext 1b\n",
		},
		{
			name:   "missing next",
			source: "for i = 1 to 2\n",
			want:   []Finding{{1, Error, "Missing next for this for block.", CheckUnclosedBlock}},
		},
		{
			name:   "missing next after a to glued to a number",
			source: "for i = 1to 5\n",
			want:   []Finding{{1, Error, "Missing next for this for block.", CheckUnclosedBlock}},
		},
		{
			name:   "missing next after a to glued to a group",
			source: "for i = (1)to 5\n",
			want:   []Finding{{1, Error, "Missing next for this for block.", CheckUnclosedBlock}},
		},
		{
			name:   "missing next after a to glued to a sign",
			source: "for i = 1 to-1\n",
			want:   []Finding{{1, Error, "Missing next for this for block.", CheckUnclosedBlock}},
		},
		{
			name:   "missing next after a to glued to quoted text",
			source: "for i = \"a b\"to\"c\"\n",
			want:   []Finding{{1, Error, "Missing next for this for block.", CheckUnclosedBlock}},
		},
		{
			name:   "mismatched next index after a to between brackets",
			source: "for i=a[1]TO(5)\nnext j\n",
			want:   []Finding{{2, Error, "Expected index i after next to match this for block.", CheckNextIndexMismatch}},
		},
		{
			name:   "mismatched next index after a to between numbers",
			source: "for i=1to5step2\nnext j\n",
			want:   []Finding{{2, Error, "Expected index i after next to match this for block.", CheckNextIndexMismatch}},
		},
		{
			name:   "a glued to with no end value stays quiet",
			source: "for i=1to\nnext j\n",
		},
		{
			name:   "a to glued to a letter stays quiet",
			source: "for i=1ton\nnext j\n",
		},
		{
			name:   "missing endSelect",
			source: "selectCase x\n",
			want:   []Finding{{1, Error, "Missing endSelect for this selectCase block.", CheckUnclosedBlock}},
		},
		{
			name:   "missing until",
			source: "repeat\n",
			want:   []Finding{{1, Error, "Missing until for this repeat block.", CheckUnclosedBlock}},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			blocks, _, _ := runTreeBlocks(t, test.source)
			checkFindings(t, blockFindings(blocks), test.want)
		})
	}
}
