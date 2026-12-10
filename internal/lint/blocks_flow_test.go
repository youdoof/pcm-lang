package lint

import "testing"

// runTreeBlocks parses the source, runs the shared flow pass, and walks the
// tree's boundary events through the shipped pairing: the reliably paired
// blocks the terminator checks judge, and the malformed-closer findings.
func runTreeBlocks(t *testing.T, source string) ([]block, []Finding) {
	t.Helper()
	tree := parseSource(t, source)
	return scanTreeBlocks(tree, newFlow(tree))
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
			want:   []Finding{{1, Error, "Missing endif for this if block."}},
		},
		{
			name:   "a malformed opener silences its own and its ancestor's kind",
			source: "if a then\nif b\nendif\n",
		},
		{
			name:   "other kinds keep reporting around a malformed opener",
			source: "for i = 1 to 2\nif b\n",
			want:   []Finding{{1, Error, "Missing next for this for block."}},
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
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			blocks, _ := runTreeBlocks(t, test.source)
			checkFindings(t, blockFindings(blocks), test.want)
		})
	}
}

// The flow pass's own contribution: the one-line repeat's inline body
// statements share their opener's physical line, so the walk must see the
// one boundary event the line scan saw there, and the glued closer
// prefixes the parser's whole-word contract does not model keep pairing
// exactly as the guide documents.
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
			name: "an inline repeat's body adds no boundary event",
			// The inline body `nextstep=0` shares the repeat's line; seeing
			// it as its own closer would draw a malformed-closer report the
			// line scan never produced for that line.
			source: "for i = 1 to 2\nrepeat nextstep=0 until done\nnext i\n",
		},
		{
			name:   "an inline repeat alone opens no block the checks judge",
			source: "repeat x = 1 until done\n",
		},
		{
			name:   "an inline repeat with an empty body stays silent",
			source: "repeat until done\nx = 1\n",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			blocks, malformed := runTreeBlocks(t, test.source)
			checkFindings(t, blockFindings(blocks), test.want)
			checkFindings(t, malformed, test.want)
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
			want:   []Finding{{2, Error, "Expected index i after next to match this for block."}},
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
			want:   []Finding{{1, Error, "Missing next for this for block."}},
		},
		{
			name:   "missing endSelect",
			source: "selectCase x\n",
			want:   []Finding{{1, Error, "Missing endSelect for this selectCase block."}},
		},
		{
			name:   "missing until",
			source: "repeat\n",
			want:   []Finding{{1, Error, "Missing until for this repeat block."}},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			blocks, _ := runTreeBlocks(t, test.source)
			checkFindings(t, blockFindings(blocks), test.want)
		})
	}
}
