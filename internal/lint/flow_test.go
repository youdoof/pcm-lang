package lint

import (
	"reflect"
	"slices"
	"testing"

	"pcm-lang/internal/syntax"
)

// runFlow parses the source and runs the shared document-level flow pass
// over the tree.
func runFlow(t *testing.T, source string) *flow {
	t.Helper()
	tree, _ := syntax.Parse(source)
	return newFlow(tree)
}

// blockAt summarizes one paired block for the tables: what opened it, where
// it closed, and how.
type blockAt struct {
	kind     syntax.Kind
	open     int
	close    int
	elseLine int
	paired   bool
}

func blocksOf(f *flow) []blockAt {
	var got []blockAt
	for _, blk := range f.blocks {
		got = append(got, blockAt{
			kind:     blk.stmt.Kind,
			open:     blk.open,
			close:    blk.close,
			elseLine: blk.elseLine,
			paired:   blk.paired,
		})
	}
	return got
}

func checkBlocks(t *testing.T, got, want []blockAt) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("blocks\n got: %+v\nwant: %+v", got, want)
	}
	for i := range got {
		if got[i] != want[i] {
			t.Fatalf("block %d\n got: %+v\nwant: %+v", i, got[i], want[i])
		}
	}
}

// The grammar's block forms pair opener and closer; the pass reports each
// block's extent once for every check that today re-walks the lines.
func TestFlowBlockPairing(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []blockAt
	}{
		{
			name:   "if with else and endif",
			source: "if a then\nx = 1\nelse\ny = 2\nendif\n",
			want:   []blockAt{{syntax.If, 1, 5, 3, true}},
		},
		{
			name:   "if without else",
			source: "if a then\nx = 1\nendif\n",
			want:   []blockAt{{syntax.If, 1, 3, 0, true}},
		},
		{
			name:   "for closed by next",
			source: "for i = 1 to 3\nx = i\nnext i\n",
			want:   []blockAt{{syntax.For, 1, 3, 0, true}},
		},
		{
			name:   "repeat closed by until",
			source: "repeat\nx = 1\nuntil done\n",
			want:   []blockAt{{syntax.Repeat, 1, 3, 0, true}},
		},
		{
			name:   "an until on the repeat line closes nothing",
			source: "repeat x = 1 until done\ny = 2\n",
			want:   []blockAt{{syntax.Repeat, 1, 0, 0, false}},
		},
		{
			name:   "a later until closes a repeat whose line carries one",
			source: "repeat x = 1 until done\ny = 2\nuntil y > 2\n",
			want:   []blockAt{{syntax.Repeat, 1, 3, 0, true}},
		},
		{
			name:   "selectCase with branches and endSelect",
			source: "selectCase x\ncase 1\na = 1\ncaseElse\nb = 2\nendSelect\n",
			want:   []blockAt{{syntax.SelectCase, 1, 6, 0, true}},
		},
		{
			name:   "nested blocks pair individually",
			source: "if a then\nfor i = 1 to 2\nnext i\nendif\n",
			want: []blockAt{
				{syntax.If, 1, 4, 0, true},
				{syntax.For, 2, 3, 0, true},
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			checkBlocks(t, blocksOf(runFlow(t, test.source)), test.want)
		})
	}
}

// The degraded shapes: the parser's tree records what each closer actually
// closed, so the pass pairs the real structure instead of guessing by
// prefix.
func TestFlowDegradedPairing(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []blockAt
	}{
		{
			name:   "unclosed if at end of source",
			source: "if a then\nx = 1\n",
			want:   []blockAt{{syntax.If, 1, 0, 0, false}},
		},
		{
			name:   "if with else but no endif",
			source: "if a then\nx = 1\nelse\n",
			want:   []blockAt{{syntax.If, 1, 0, 3, false}},
		},
		{
			name:   "unclosed for swallows the rest",
			source: "for i = 1 to 2\nx = 1\ny = 2\n",
			want:   []blockAt{{syntax.For, 1, 0, 0, false}},
		},
		{
			name: "endif closes the for it crosses",
			// The next finds no for open (quirk 10), so it closes nothing:
			// the if is left without a closer.
			source: "if a then\nfor b = 1 to 2\nendif\nnext b\n",
			want: []blockAt{
				{syntax.If, 1, 0, 0, false},
				{syntax.For, 2, 3, 0, false},
			},
		},
		{
			name:   "mis-nested closer leaves the outer block unclosed",
			source: "if a then\nfor b = 1 to 2\nendif\n",
			want: []blockAt{
				{syntax.If, 1, 0, 0, false},
				{syntax.For, 2, 3, 0, false},
			},
		},
		{
			// The closer pops the innermost open block, so the next lands in
			// the if it crossed and the for stays unclosed — the parser's
			// pairing, which the pass reports as written.
			name:   "next closes the if it crosses",
			source: "for i = 1 to 2\nif a then\nnext i\n",
			want: []blockAt{
				{syntax.For, 1, 0, 0, false},
				{syntax.If, 2, 3, 0, false},
			},
		},
		{
			name:   "degraded for header still opens its block",
			source: "for i = 1 to 5 junk\nnext i\n",
			want:   []blockAt{{syntax.For, 1, 2, 0, true}},
		},
		{
			name:   "selectCase closed by endif crosses",
			source: "selectCase x\ncase 1\na = 1\nendif\n",
			want:   []blockAt{{syntax.SelectCase, 1, 4, 0, false}},
		},
		{
			name:   "stray closers open and pair nothing",
			source: "endif\nnext i\nuntil x\nendSelect\n",
			want:   nil,
		},
		{
			name:   "case branch left open at end of source",
			source: "selectCase x\ncase 1\na = 1\n",
			want:   []blockAt{{syntax.SelectCase, 1, 0, 0, false}},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			checkBlocks(t, blocksOf(runFlow(t, test.source)), test.want)
		})
	}
}

// Branch attribution: the else line once per if, and the selection's case
// branches in order for the case-line checks.
func TestFlowBranchAttribution(t *testing.T) {
	tests := []struct {
		name      string
		source    string
		ifAt      int   // opener line of the if to inspect, 0 to skip
		elseLine  int   // want elseLine, 0 when there is none
		selectAt  int   // opener line of the selection to inspect, 0 to skip
		caseLines []int // want branch opener lines in order
		caseKinds []syntax.Kind
	}{
		{
			name:     "else line and branch bodies",
			source:   "if a then\nx = 1\nelse\ny = 2\nendif\n",
			ifAt:     1,
			elseLine: 3,
		},
		{
			name:     "if without else",
			source:   "if a then\nx = 1\nendif\n",
			ifAt:     1,
			elseLine: 0,
		},
		{
			name:     "second else does not move the split",
			source:   "if a then\nelse\nelse\nendif\n",
			ifAt:     1,
			elseLine: 2,
		},
		{
			name:      "case branches in order with the default last",
			source:    "selectCase x\ncase 1\na = 1\ncase 2\nb = 2\ncaseElse\nc = 3\nendSelect\n",
			selectAt:  1,
			caseLines: []int{2, 4, 6},
			caseKinds: []syntax.Kind{syntax.Case, syntax.Case, syntax.CaseElse},
		},
		{
			name:      "caseElse only selection",
			source:    "selectCase x\ncaseElse\nc = 3\nendSelect\n",
			selectAt:  1,
			caseLines: []int{2},
			caseKinds: []syntax.Kind{syntax.CaseElse},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			f := runFlow(t, test.source)
			if test.ifAt != 0 {
				blk := f.byOpen[test.ifAt]
				if blk == nil {
					t.Fatalf("no block opens at line %d", test.ifAt)
				}
				if blk.elseLine != test.elseLine {
					t.Fatalf("elseLine: got %d, want %d", blk.elseLine, test.elseLine)
				}
			}
			if test.selectAt != 0 {
				blk := f.byOpen[test.selectAt]
				var lines []int
				var kinds []syntax.Kind
				for _, branch := range blk.stmt.Body {
					if branch.Kind == syntax.Case || branch.Kind == syntax.CaseElse {
						lines = append(lines, branch.Line)
						kinds = append(kinds, branch.Kind)
					}
				}
				if !reflect.DeepEqual(lines, test.caseLines) || !reflect.DeepEqual(kinds, test.caseKinds) {
					t.Fatalf("branches: got %v %v, want %v %v", lines, kinds, test.caseLines, test.caseKinds)
				}
			}
		})
	}
}

// skippedLines returns the sorted lines the pass marks skipped. An empty
// result comes back as plain nil so the tables compare content only.
func skippedLines(f *flow) []int {
	if len(f.skipped) == 0 {
		return nil
	}
	lines := make([]int, 0, len(f.skipped))
	for line := range f.skipped {
		lines = append(lines, line)
	}
	slices.Sort(lines)
	return lines
}

func TestFlowGotoPendingMarker(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []int // the statement lines that never run, block structure and labels aside
	}{
		{
			name:   "no goto skips nothing",
			source: "x = 1\nif a then\ny = 2\nendif\nz = 3\n",
			want:   nil,
		},
		{
			name:   "forward jump skips up to its label",
			source: "goto packDone\nx = 1\ny = 2\npackDone:\nz = 3\n",
			want:   []int{2, 3},
		},
		{
			name:   "pending clears only at the exact label text",
			source: "goto packDone\nx = 1\npackdone:\ny = 2\npackDone:\nz = 3\n",
			want:   []int{2, 4},
		},
		{
			name:   "leading zeros are part of the label text",
			source: "goto 0200\nx = 1\n200\ny = 2\n0200\nz = 3\n",
			want:   []int{2, 4},
		},
		{
			name:   "dangling goto suppresses the rest of the script",
			source: "x = 1\ngoto nowhere\ny = 2\nz = 3\n",
			want:   []int{3, 4},
		},
		{
			name:   "a label inside a block is unreachable from a pending jump",
			source: "goto done\nif a then\ndone:\nendif\nx = 1\n",
			want:   []int{2, 5},
		},
		{
			name:   "backward jump reruns from its label; the tail stays suppressed",
			source: "top:\nx = 1\ngoto top\ny = 2\n",
			want:   []int{4},
		},
		{
			name:   "self-referential jump terminates with the tail suppressed",
			source: "loop:\ngoto loop\nx = 1\n",
			want:   []int{3},
		},
		{
			name:   "degraded goto sets no pending marker",
			source: "goto a b\nx = 1\n",
			want:   nil,
		},
		{
			name:   "goto without a target sets no pending marker",
			source: "goto \nx = 1\n",
			want:   nil,
		},
		{
			name:   "a suppressed block opener keeps its body from running",
			source: "goto done\nif a then\nx = 1\nendif\ny = 2\ndone:\n",
			want:   []int{2, 3, 5},
		},
		{
			name:   "second forward jump extends the suppression",
			source: "goto first\nx = 1\nfirst:\ngoto second\ny = 2\nsecond:\nz = 3\n",
			want:   []int{2, 5},
		},
		{
			// The pending marker clears at the nearest following label, so
			// the statement between the jump and that label stays skipped
			// even though an earlier label shares the name.
			name:   "a nested jump skips the rest of its branch up to its label",
			source: "if a then\ngoto skip\nx = 1\nskip:\ny = 2\nendif\nz = 3\n",
			want:   []int{3},
		},
		{
			name:   "a nested jump may jump: the statements after its block stay live",
			source: "if a then\ngoto done\nendif\nx = 1\ndone:\ny = 2\n",
			want:   nil,
		},
		{
			name:   "the conditional exit of a top/done loop reaches done",
			source: "top:\nif a then\ngoto done\nendif\ngoto top\ndone:\nx = 1\n",
			want:   nil,
		},
		{
			name:   "a jump out of a for body skips the rest of the body only",
			source: "for i = 1 to 3\ngoto out\nx = 1\nnext i\ny = 2\nout:\nz = 3\n",
			want:   []int{3},
		},
		{
			name:   "a repeat body that always jumps leaves no path past until",
			source: "repeat\ngoto out\nuntil a\nx = 1\nout:\ny = 2\n",
			want:   []int{4},
		},
		{
			name:   "a jump to a label in a branch that is not running never clears",
			source: "if a then\ngoto inner\nx = 1\nelse\ninner:\nendif\n",
			want:   []int{3},
		},
		{
			name:   "duplicate labels clear at the nearest following one",
			source: "mark:\ngoto mark\nx = 1\nmark:\ny = 2\n",
			want:   []int{3},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := skippedLines(runFlow(t, test.source))
			if !reflect.DeepEqual(got, test.want) {
				t.Fatalf("skipped lines: got %v, want %v", got, test.want)
			}
		})
	}
}

// The pass records every goto with the labels its pending destination may
// land on, and every label in document order, nested ones included.
func TestFlowGotoResolution(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []flowGoto
	}{
		{
			name:   "forward jump resolves to the label after it",
			source: "x = 1\ngoto packDone\npackDone:\ny = 2\n",
			want:   []flowGoto{{stmt: &syntax.Stmt{Line: 2, Label: "packDone"}, targets: []int{3}}},
		},
		{
			name:   "jump with no label ahead resolves backward to the first occurrence",
			source: "mark:\nx = 1\ngoto mark\ny = 2\n",
			want:   []flowGoto{{stmt: &syntax.Stmt{Line: 3, Label: "mark"}, targets: []int{1}}},
		},
		{
			name:   "duplicate labels resolve forward to the nearest following",
			source: "mark:\ngoto mark\nmark:\ny = 2\n",
			want:   []flowGoto{{stmt: &syntax.Stmt{Line: 2, Label: "mark"}, targets: []int{3}}},
		},
		{
			name:   "missing label leaves the jump dangling",
			source: "x = 1\ngoto nowhere\n",
			want:   []flowGoto{{stmt: &syntax.Stmt{Line: 2, Label: "nowhere"}, targets: nil}},
		},
		{
			name:   "degraded goto resolves nothing",
			source: "goto a b\n",
			want:   []flowGoto{{stmt: &syntax.Stmt{Line: 1, Label: ""}, targets: nil}},
		},
		{
			name:   "numbered destination resolves the matching numbered label",
			source: "goto 200\nx = 1\n200\n",
			want:   []flowGoto{{stmt: &syntax.Stmt{Line: 1, Label: "200"}, targets: []int{3}}},
		},
		{
			name:   "goto inside a block resolves against the enclosing list's later labels",
			source: "if a then\ngoto done\nendif\ndone:\nx = 1\n",
			want:   []flowGoto{{stmt: &syntax.Stmt{Line: 2, Label: "done"}, targets: []int{4}}},
		},
		{
			name:   "a later label in the same branch catches the jump first",
			source: "if a then\ngoto skip\nx = 1\nskip:\nendif\nskip:\n",
			want:   []flowGoto{{stmt: &syntax.Stmt{Line: 2, Label: "skip"}, targets: []int{4}}},
		},
		{
			name:   "a label in a branch that is not running is no target",
			source: "if a then\ngoto inner\nelse\ninner:\nendif\n",
			want:   []flowGoto{{stmt: &syntax.Stmt{Line: 2, Label: "inner"}, targets: nil}},
		},
		{
			name:   "a label nested deeper than the jump's list is no target",
			source: "goto inner\nif a then\ninner:\nendif\n",
			want:   []flowGoto{{stmt: &syntax.Stmt{Line: 1, Label: "inner"}, targets: nil}},
		},
		{
			// A later pass runs the body with the destination pending, so
			// the earlier label may catch it; when no pass is left the
			// destination escapes to the later top-level label.
			name:   "an earlier label in a for body may catch the jump on a later pass",
			source: "for i = 1 to 3\nagain:\ngoto again\nnext i\nagain:\n",
			want:   []flowGoto{{stmt: &syntax.Stmt{Line: 3, Label: "again"}, targets: []int{2, 5}}},
		},
		{
			name:   "an earlier label in a repeat body may catch the jump on a later pass",
			source: "repeat\nagain:\nif a then\ngoto again\nendif\nuntil b\n",
			want:   []flowGoto{{stmt: &syntax.Stmt{Line: 4, Label: "again"}, targets: []int{2}}},
		},
		{
			name:   "a jump from a case branch skips the other branches",
			source: "selectCase x\ncase 1\ngoto L\ncase 2\nL:\nendSelect\nL:\n",
			want:   []flowGoto{{stmt: &syntax.Stmt{Line: 3, Label: "L"}, targets: []int{7}}},
		},
		{
			name:   "a nested jump with no later label restarts at the first top-level occurrence",
			source: "L:\nif a then\ngoto L\nendif\nL:\n",
			want:   []flowGoto{{stmt: &syntax.Stmt{Line: 3, Label: "L"}, targets: []int{5}}},
		},
		{
			name:   "a nested backward jump restarts at the first top-level occurrence",
			source: "L:\nx = 1\nif a then\ngoto L\nendif\n",
			want:   []flowGoto{{stmt: &syntax.Stmt{Line: 4, Label: "L"}, targets: []int{1}}},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			f := runFlow(t, test.source)
			if len(f.gotos) != len(test.want) {
				t.Fatalf("gotos\n got: %+v\nwant: %+v", f.gotos, test.want)
			}
			for i, got := range f.gotos {
				want := test.want[i]
				if got.stmt.Line != want.stmt.Line || got.stmt.Label != want.stmt.Label || !reflect.DeepEqual(got.targets, want.targets) {
					t.Fatalf("goto %d\n got: %+v\nwant: %+v", i, got, want)
				}
			}
		})
	}
}

func TestFlowLabels(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []flowLabel
	}{
		{
			name:   "labels in order",
			source: "start:\nx = 1\n200\ny = 2\n",
			want: []flowLabel{
				{stmt: &syntax.Stmt{Line: 1, Label: "start"}},
				{stmt: &syntax.Stmt{Line: 3, Label: "200"}},
			},
		},
		{
			name:   "labels inside blocks are listed with the top-level ones",
			source: "start:\nif a then\ninner:\nendif\n",
			want: []flowLabel{
				{stmt: &syntax.Stmt{Line: 1, Label: "start"}},
				{stmt: &syntax.Stmt{Line: 3, Label: "inner"}},
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			f := runFlow(t, test.source)
			if len(f.labels) != len(test.want) {
				t.Fatalf("labels\n got: %+v\nwant: %+v", f.labels, test.want)
			}
			for i, got := range f.labels {
				want := test.want[i].stmt
				if got.stmt.Label != want.Label || got.stmt.Line != want.Line {
					t.Fatalf("label %d: got %q at %d, want %q at %d",
						i, got.stmt.Label, got.stmt.Line, want.Label, want.Line)
				}
			}
		})
	}
}

// Loop extents for the loop checks: the closer statement carries the fields
// the rules read, and the body statements are the opener's Body minus the
// closer.
func TestFlowLoopExtents(t *testing.T) {
	tests := []struct {
		name      string
		source    string
		open      int
		wantBody  []int // the body statements' lines as the tree holds them
		close     int   // 0 when unclosed
		nextIndex string
		untilCond string
	}{
		{
			name:      "for body between opener and next",
			source:    "for i = 1 to 3 step 1\nx = i\ny = 2\nnext i\n",
			open:      1,
			wantBody:  []int{2, 3},
			close:     4,
			nextIndex: "i",
		},
		{
			name:      "repeat body between opener and until",
			source:    "repeat\nx = 1\nuntil done == 1\n",
			open:      1,
			wantBody:  []int{2},
			close:     3,
			untilCond: "done == 1",
		},
		{
			name:      "a repeat line's until is dropped and a later until closes the loop",
			source:    "repeat x = 1 until done\ny = 2\nuntil y > 2\n",
			open:      1,
			wantBody:  []int{2},
			close:     3,
			untilCond: "y > 2",
		},
		{
			name:     "unclosed loop has no closer",
			source:   "for i = 1 to 3\nx = i\n",
			open:     1,
			wantBody: []int{2},
			close:    0,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			blk := runFlow(t, test.source).byOpen[test.open]
			if blk == nil {
				t.Fatalf("no block opens at line %d", test.open)
			}
			var body []int
			for _, stmt := range blk.stmt.Body {
				if stmt.Kind != syntax.Next && stmt.Kind != syntax.Until {
					body = append(body, stmt.Line)
				}
			}
			if !reflect.DeepEqual(body, test.wantBody) {
				t.Fatalf("body lines: got %v, want %v", body, test.wantBody)
			}
			if blk.close != test.close {
				t.Fatalf("close: got %d, want %d", blk.close, test.close)
			}
			if test.nextIndex != "" && blk.closer.Index != test.nextIndex {
				t.Fatalf("next index: got %q, want %q", blk.closer.Index, test.nextIndex)
			}
			if test.untilCond != "" && blk.closer.Condition != test.untilCond {
				t.Fatalf("until condition: got %q, want %q", blk.closer.Condition, test.untilCond)
			}
		})
	}
}

// The pass over an empty script computes nothing.
func TestFlowEmptySource(t *testing.T) {
	f := runFlow(t, "")
	if len(f.blocks) != 0 || len(f.labels) != 0 || len(f.gotos) != 0 || len(f.skipped) != 0 {
		t.Fatalf("empty source computed %+v", f)
	}
}

// Blocks are recorded in document order, nested ones included, and the
// byOpen index finds each opener's block.
func TestFlowBlockOrder(t *testing.T) {
	source := "if a then\nfor i = 1 to 2\nif b then\nendif\nnext i\nendif\n"
	f := runFlow(t, source)
	wantOpen := []int{1, 2, 3}
	if len(f.blocks) != len(wantOpen) {
		t.Fatalf("blocks: got %d, want %d", len(f.blocks), len(wantOpen))
	}
	for i, blk := range f.blocks {
		if blk.open != wantOpen[i] || f.byOpen[blk.open] != blk {
			t.Fatalf("block %d: open %d not indexed in order", i, blk.open)
		}
	}
}

// A block nested in a case branch pairs against its own subtree.
func TestFlowBlockInsideCaseBranch(t *testing.T) {
	source := "selectCase x\ncase 1\nif a then\nendif\nendSelect\n"
	f := runFlow(t, source)
	blk := f.byOpen[3]
	if blk == nil || blk.stmt.Kind != syntax.If || !blk.paired || blk.close != 4 {
		t.Fatalf("if inside the case branch: %+v", blk)
	}
}

// Degraded headers still open the blocks the runtime scan opens, so the
// terminator checks see the same structure the parser recorded.
func TestFlowDegradedHeaders(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []blockAt
	}{
		{
			name:   "if without then still opens its block",
			source: "if b\nx = 1\nendif\n",
			want:   []blockAt{{syntax.If, 1, 3, 0, true}},
		},
		{
			name:   "malformed repeat header still opens its block",
			source: "repeat junk\nx = 1\nuntil y\n",
			want:   []blockAt{{syntax.Repeat, 1, 3, 0, true}},
		},
		{
			name:   "selectCase without a test still opens its block",
			source: "selectCase\ncase 1\nendSelect\n",
			want:   []blockAt{{syntax.SelectCase, 1, 3, 0, true}},
		},
		{
			name:   "a repeat line holding only an until never closes",
			source: "repeat until done\nx = 1\n",
			want:   []blockAt{{syntax.Repeat, 1, 0, 0, false}},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			checkBlocks(t, blocksOf(runFlow(t, test.source)), test.want)
		})
	}
}

// An else inside a for body is a stray statement, not a branch split: the
// parser diagnoses it and the loop still pairs with its next. Branch
// attribution follows the parser's own attachment.
func TestFlowElseSwallowedByNestedBlock(t *testing.T) {
	source := "if a then\nfor i = 1 to 2\nelse\nnext i\nendif\n"
	f := runFlow(t, source)
	outer := f.byOpen[1]
	if outer == nil || outer.elseLine != 0 {
		t.Fatalf("outer if elseLine: %+v", outer)
	}
	inner := f.byOpen[2]
	if inner == nil || inner.elseLine != 0 || inner.close != 4 || !inner.paired {
		t.Fatalf("inner for: %+v", inner)
	}
	if outer.close != 5 || !outer.paired {
		t.Fatalf("outer if: %+v", outer)
	}
}
