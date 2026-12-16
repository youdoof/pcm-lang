package lint

import (
	"slices"
	"testing"

	"pcm-lang/internal/syntax"
)

// runLoopFindings runs the loop checks the way Analyze does: the parsed
// tree and the shared document-level flow pass over it. The tree's own
// extents decide which loops participate and where their bodies end.
func runLoopFindings(t *testing.T, source string) []Finding {
	t.Helper()
	tree, _ := syntax.Parse(source)
	f := newFlow(tree)
	return loopFindings(tree, f)
}

func TestLoopFindingsWarnAboutStepZeroAndIndexReassignment(t *testing.T) {
	source := "for i = 1 to 10 step 0\ni = 3\nnext i\n"
	checkFindings(t, runLoopFindings(t, source), []Finding{
		{1, Warning, stepZeroMessage, CheckZeroStep},
		{2, Warning, "The loop index i is reassigned in the body; the linter cannot verify how that changes the iteration. Use a different variable for calculations in the body.", CheckLoopIndexReassigned},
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
				{1, Warning, stepZeroMessage, CheckZeroStep},
			},
		},
		{
			// The tree knows a degraded opener's block still opened, so the
			// scan's uncertainty model no longer silences the loop around
			// it; the flip moved the participation decision onto the tree.
			name:   "a same-kind malformed opener no longer silences the loop around it",
			source: "for i = 1 to 2 step 0\nfor j\n",
			want: []Finding{
				{1, Warning, stepZeroMessage, CheckZeroStep},
			},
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
				{2, Warning, "The loop index total is reassigned in the body; the linter cannot verify how that changes the iteration. Use a different variable for calculations in the body.", CheckLoopIndexReassigned},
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
				{1, Warning, stepZeroMessage, CheckZeroStep},
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			checkFindings(t, runLoopFindings(t, test.source), test.want)
		})
	}
}

// The pairing shapes the tree decides now: which loops participate and
// where their bodies end. The shipped scan's poison-and-discard answers are
// gone; the tree's pairing is the truth.
func TestLoopFindingsFollowTheTreePairing(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{
			// The tree pairs the stray endif with the for, so the loop's
			// extent ends there and the assignment after it is outside the
			// body; the crossed closer itself is quirk 17's finding.
			name:   "a stray closer ends the tree's body extent",
			source: "for j = 1 to 10\nendif\nj = 3\nnext j\n",
		},
		{
			// The tree leaves the loop open when its closer crosses an if,
			// so the loop still participates and step 0 still fires; the
			// scan used to discard the loop whole.
			name:   "a crossed closer leaves the loop open, and it still participates",
			source: "for i = 1 to 2 step 0\nif a then\nnext i\n",
			want: []Finding{
				{1, Warning, stepZeroMessage, CheckZeroStep},
			},
		},
		{
			// The glued prefix is an assignment to the parser and the later
			// next i pairs the loop, so the loop participates; the scan
			// used to poison the block.
			name:   "a glued next-prefix assignment no longer silences the loop",
			source: "for i = 1 to 2 step 0\nnextrun = 1\nx = i\nnext i\n",
			want: []Finding{
				{1, Warning, stepZeroMessage, CheckZeroStep},
			},
		},
		{
			// A mismatched but well-formed closer keeps the block reliable,
			// so the step 0 warning still fires; the mismatch itself is the
			// terminator check's finding.
			name:   "a mismatched closer keeps the loop checks running",
			source: "for i = 1 to 2 step 0\nnext j\n",
			want: []Finding{
				{1, Warning, stepZeroMessage, CheckZeroStep},
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			checkFindings(t, runLoopFindings(t, test.source), test.want)
		})
	}
}

// The body walk visits the loop's own subtree. The once-per-line cap keeps
// a physical line's verdict to the first statement seen on it, so a
// physical line reports at most once no matter how many statements share
// it or how many nested loops count it.
func TestLoopFindingsBodyWalkShapes(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{
			// A repeat line's tail is dropped text, never a statement, so an
			// index assignment written there is no reassignment: it never
			// runs (the dropped tail is its own rule's finding).
			name:   "an index assignment in a repeat line's tail is not a reassignment",
			source: "for i = 1 to 2\nrepeat i = 3 until done\nuntil i > 1\nnext i\n",
		},
		{
			// Nested loops with one index both count the shared body line;
			// the once-per-line cap deduplicates the shipped double report.
			name:   "nested loops with one index report the shared body line once",
			source: "for i = 1 to 2\nfor i = 1 to 2\ni = 3\nnext i\nnext i\n",
			want: []Finding{
				{3, Warning, "The loop index i is reassigned in the body; the linter cannot verify how that changes the iteration. Use a different variable for calculations in the body.", CheckLoopIndexReassigned},
			},
		},
		{
			// An unclosed loop still has a subtree, so the reassignment
			// warning fires where the shipped extent-based walk stayed
			// silent.
			name:   "an unclosed loop's body still reports its reassignment",
			source: "for i = 1 to 2\ni = 3\n",
			want: []Finding{
				{2, Warning, "The loop index i is reassigned in the body; the linter cannot verify how that changes the iteration. Use a different variable for calculations in the body.", CheckLoopIndexReassigned},
			},
		},
		{
			name:   "statements of a nested block inside the body are checked",
			source: "for i = 1 to 2\nif a then\ni = 3\nendif\nnext i\n",
			want: []Finding{
				{3, Warning, "The loop index i is reassigned in the body; the linter cannot verify how that changes the iteration. Use a different variable for calculations in the body.", CheckLoopIndexReassigned},
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			checkFindings(t, runLoopFindings(t, test.source), test.want)
		})
	}
}

// Only the literal step 0 draws the step-0 warning. A sound header reads
// its step tree; a header the verdict faulted keeps the masked line scan.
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
		{"for i = 1 to 10 step 0 x", true},
		{"for i = 1 to 10 step 1 x", false},
	}
	for _, test := range tests {
		findings, _ := Analyze(test.header+"\nnext i\n", Options{})
		got := slices.ContainsFunc(findings, func(f Finding) bool { return f.Message == stepZeroMessage })
		if got != test.want {
			t.Fatalf("step-0 warning on %q = %v, want %v (findings %+v)", test.header, got, test.want, findings)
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
			if got := assignsIndex(lineOf(t, test.line), test.index); got != test.want {
				t.Fatalf("assignsIndex(%q, %q) = %v, want %v", test.line, test.index, got, test.want)
			}
		})
	}
}
