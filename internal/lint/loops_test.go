package lint

import (
	"testing"

	"pcm-lang/internal/syntax"
)

// runLoopFindings runs the loop checks the way Analyze does: the parsed
// tree, the shared document-level flow pass over it, and the tree-sourced
// block walk whose shipped pairing gates which loops participate.
func runLoopFindings(t *testing.T, source string) []Finding {
	t.Helper()
	tree, _ := syntax.Parse(source)
	f := newFlow(tree)
	blocks, _, _ := scanTreeBlocks(tree, f)
	return loopFindings(tree, f, blocks)
}

func TestLoopFindingsWarnAboutStepZeroAndIndexReassignment(t *testing.T) {
	source := "for i = 1 to 10 step 0\ni = 3\nnext i\n"
	checkFindings(t, runLoopFindings(t, source), []Finding{
		{1, Warning, stepZeroMessage},
		{2, Warning, "The loop index i is reassigned in the body; PCM reads the index back before adding the step, so this changes the iteration. Use a different variable for calculations in the body."},
	})
}

// The boundaries the shipped checks observe, re-expressed over the flow
// pass's loop extents and the parser's for-headers.
func TestLoopFindingsBoundaries(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{
			name:   "reassignment outside the body stays quiet",
			source: "i = 3\nfor i = 1 to 2\nnext i\n",
		},
		{
			name:   "indexed write is not a reassignment",
			source: "for i = 1 to 2\na[i] = 3\nnext i\n",
		},
		{
			name:   "case-distinct name is not a reassignment",
			source: "for I = 1 to 2\ni = 3\nnext I\n",
		},
		{
			name:   "non-name index stays quiet even when reassigned",
			source: "for 1a = 1 to 2\n1a = 3\nnext 1a\n",
		},
		{
			name:   "step 0 is reported even when the loop never closes",
			source: "for i = 1 to 2 step 0\n",
			want: []Finding{
				{1, Warning, stepZeroMessage},
			},
		},
		{
			name:   "a loop poisoned by a same-kind malformed opener stays silent even with step 0",
			source: "for i = 1 to 2 step 0\nfor j\n",
		},
		{
			name:   "step value other than the literal zero stays quiet",
			source: "for i = 1 to 10 step 1\nnext i\n",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			checkFindings(t, runLoopFindings(t, test.source), test.want)
		})
	}
}

// The parser's for-header split degrades on the to/step substring shapes
// the shipped header cut survives (`for total`, trailing junk after the
// step value); the masked-line fallback keeps those loops reporting as
// they do today. The fallback is the header-split degradation point
// enumerated for the flip: once the parser's header slots are
// authoritative, these shapes change answer or gain the parser's own
// diagnostics.
func TestLoopFindingsHeaderSplitFallback(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{
			name:   "a mid-name to header keeps its reassignment warning through the fallback",
			source: "for total = 1 to 5\ntotal = 3\nnext total\n",
			want: []Finding{
				{2, Warning, "The loop index total is reassigned in the body; PCM reads the index back before adding the step, so this changes the iteration. Use a different variable for calculations in the body."},
			},
		},
		{
			name:   "a mid-name to header without a reassignment stays quiet",
			source: "for tool = 2 to 8\nmessage(tool)\nnext tool\n",
		},
		{
			name:   "trailing junk after the step value keeps the step 0 warning through the fallback",
			source: "for i = 1 to 2 step 0 extra\nnext i\n",
			want: []Finding{
				{1, Warning, stepZeroMessage},
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			checkFindings(t, runLoopFindings(t, test.source), test.want)
		})
	}
}

// The pairing shapes the shipped block scan decides: which loops
// participate and where their bodies end. The checks read those decisions
// from the shipped pairing until the flip moves them onto the tree's own
// answer, which diverges on stray and crossed closers.
func TestLoopFindingsKeepTheShippedPairingShapes(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{
			// The scan ignores the stray endif, so the loop's shipped extent
			// runs to the next i and the body assignment reports; the tree
			// pairs the endif with the for and would end the extent early.
			name:   "a stray closer does not end the shipped body extent",
			source: "for j = 1 to 10\nendif\nj = 3\nnext j\n",
			want: []Finding{
				{3, Warning, "The loop index j is reassigned in the body; PCM reads the index back before adding the step, so this changes the iteration. Use a different variable for calculations in the body."},
			},
		},
		{
			// The next crosses the if, so the scan discards the loop as
			// unreliable and neither warning fires.
			name:   "a crossed closer discards the loop",
			source: "for i = 1 to 2 step 0\nif a then\nnext i\n",
		},
		{
			// The glued prefix is an assignment to the parser, so the tree
			// pairs the loop with the later next i; the scan poisons the
			// block and the loop checks stay silent either way.
			name:   "a glued next-prefix assignment silences the loop checks",
			source: "for i = 1 to 2 step 0\nnextrun = 1\nx = i\nnext i\n",
		},
		{
			// A mismatched but well-formed closer keeps the block reliable,
			// so the step 0 warning still fires; the mismatch itself is the
			// terminator check's finding.
			name:   "a mismatched closer keeps the loop checks running",
			source: "for i = 1 to 2 step 0\nnext j\n",
			want: []Finding{
				{1, Warning, stepZeroMessage},
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			checkFindings(t, runLoopFindings(t, test.source), test.want)
		})
	}
}

// The body walk visits the tree's statements in document order, bounded by
// the shipped extent. The once-per-line cap keeps a physical line's
// verdict to the first statement seen on it — the whole-line view the
// preprocessed scan evaluated — so an inline repeat's body fragment cannot
// add a verdict the scan never made.
func TestLoopFindingsBodyWalkShapes(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{
			// The whole line reads as an assignment to `repeat i`, not to the
			// index, so today's check stays silent; the inline body's own
			// assignment to i is the flip's decision.
			name:   "an inline repeat body reassignment stays silent",
			source: "for i = 1 to 2\nrepeat i = 3 until done\nnext i\n",
		},
		{
			// Nested loops with one index both scan the shared body line, so
			// the warning reports twice — the shipped double-report quirk,
			// preserved until the flip deduplicates it.
			name:   "nested loops with one index report the shared body line twice",
			source: "for i = 1 to 2\nfor i = 1 to 2\ni = 3\nnext i\nnext i\n",
			want: []Finding{
				{3, Warning, "The loop index i is reassigned in the body; PCM reads the index back before adding the step, so this changes the iteration. Use a different variable for calculations in the body."},
				{3, Warning, "The loop index i is reassigned in the body; PCM reads the index back before adding the step, so this changes the iteration. Use a different variable for calculations in the body."},
			},
		},
		{
			name:   "statements of a nested block inside the body are checked",
			source: "for i = 1 to 2\nif a then\ni = 3\nendif\nnext i\n",
			want: []Finding{
				{3, Warning, "The loop index i is reassigned in the body; PCM reads the index back before adding the step, so this changes the iteration. Use a different variable for calculations in the body."},
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			checkFindings(t, runLoopFindings(t, test.source), test.want)
		})
	}
}

func TestStepIsZeroRecognizesOnlyTheLiteralZero(t *testing.T) {
	tests := []struct {
		header string
		want   bool
	}{
		{"for i = 1 to 10 step 0", true},
		{"for i = 1 to 10 STEP 0", true},
		{"for i = 1 to 10 step 00", false},
		{"for i = 1 to 10 step -0", false},
		{"for i = 1 to 10 step 0.0", false},
		{"for i = 1 to 10", false},
		{"for i = 1 to 10 step 1", false},
	}
	for _, test := range tests {
		if got := stepIsZero(test.header); got != test.want {
			t.Fatalf("stepIsZero(%q) = %v, want %v", test.header, got, test.want)
		}
	}
}

func TestAssignsIndexNeedsAPlainExactNameTarget(t *testing.T) {
	tests := []struct {
		name  string
		line  string
		index string
		want  bool
	}{
		{"plain assignment to the index", "i = 3", "i", true},
		{"indexed write keeps a separate name space", "a[i] = 3", "i", false},
		{"comparison is not an assignment", "i == 3", "i", false},
		{"empty right side is not an assignment", "i =", "i", false},
		{"case-distinct target", "i = 3", "I", false},
		// The label rejection lives inside assignsIndex, regardless of the
		// index the caller passes; see its doc comment.
		{"digit-leading jump label is not an assignment", "5=3", "5", false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			lines := sourceLines(test.line)
			if got := assignsIndex(lines[0], test.index); got != test.want {
				t.Fatalf("assignsIndex(%q, %q) = %v, want %v", test.line, test.index, got, test.want)
			}
		})
	}
}
