package lint

import (
	"reflect"
	"testing"
)

func TestScanBlocksPairsReliablyAndRecordsElse(t *testing.T) {
	source := "if a then\nif b then\nelse\nendif\nendif\n"
	lines := sourceLines(source)
	blocks, _ := scanBlocks(lines)
	want := []block{
		{kind: ifBlock, opening: lines[1], closing: lines[3], elseLine: 3},
		{kind: ifBlock, opening: lines[0], closing: lines[4]},
	}
	if !reflect.DeepEqual(blocks, want) {
		t.Fatalf("scanBlocks = %+v, want %+v", blocks, want)
	}
}

func TestScanBlocksGivesTheElseToTheInnermostOpenIf(t *testing.T) {
	source := "if a then\nfor i = 1 to 2\nelse\nnext i\nendif\n"
	blocks, _ := scanBlocks(sourceLines(source))
	// The else arrives while the for is the innermost open block, so it
	// belongs to no if; the if stays without an else line.
	if len(blocks) != 2 {
		t.Fatalf("scanBlocks returned %d blocks, want 2: %+v", len(blocks), blocks)
	}
	for _, blk := range blocks {
		if blk.kind == ifBlock && blk.elseLine != 0 {
			t.Fatalf("if recorded elseLine %d, want 0", blk.elseLine)
		}
	}
}

func TestScanBlocksDropsCrossedClosers(t *testing.T) {
	source := "if a then\nfor i = 1 to 2\nendif\nnext i\n"
	blocks, _ := scanBlocks(sourceLines(source))
	checkFindings(t, blockFindings(blocks), nil)
	if len(blocks) != 0 {
		t.Fatalf("crossed closers produced blocks %+v, want none", blocks)
	}
}

func TestScanBlocksPoisonsAncestorOpeningsAfterACrossedClose(t *testing.T) {
	// The next crosses both inner openings; the surviving outer if must not
	// be reported as missing its endif even though an endif follows.
	source := "if a then\nfor i = 1 to 2\nif b then\nnext i\nendif\n"
	blocks, _ := scanBlocks(sourceLines(source))
	checkFindings(t, blockFindings(blocks), nil)
	if len(blocks) != 0 {
		t.Fatalf("poisoned openings produced blocks %+v, want none", blocks)
	}
}

func TestScanBlocksMarksOpeningsUncertainAfterAMalformedOpener(t *testing.T) {
	// The malformed if poisons the reliable if before it; the endif that
	// matches the innermost opening must not rescue the outer one.
	source := "if a then\nif b\nendif\n"
	blocks, _ := scanBlocks(sourceLines(source))
	checkFindings(t, blockFindings(blocks), nil)
	if len(blocks) != 0 {
		t.Fatalf("uncertain openings produced blocks %+v, want none", blocks)
	}
}

func TestScanBlocksKeepsUnclosedReliableOpenings(t *testing.T) {
	source := "if a then\nx = 1\n"
	blocks, _ := scanBlocks(sourceLines(source))
	if len(blocks) != 1 || blocks[0].closing.number != 0 {
		t.Fatalf("scanBlocks returned %+v, want one unclosed if", blocks)
	}
	checkFindings(t, blockFindings(blocks), []Finding{
		{1, Error, "Missing endif for this if block."},
	})
}

func TestScanBlocksStaysSilentAboutUncertainUnclosedOpenings(t *testing.T) {
	// The malformed for opener poisons the reliable for before it; neither
	// is reported as missing its next.
	source := "for i = 1 to 2\nfor j\n"
	blocks, _ := scanBlocks(sourceLines(source))
	checkFindings(t, blockFindings(blocks), nil)
	if len(blocks) != 0 {
		t.Fatalf("uncertain openings produced blocks %+v, want none", blocks)
	}
}

func TestScanBlocksKeepsReportingOtherKindsAroundAMalformedOpener(t *testing.T) {
	// A malformed if opener poisons only if openings; the for before it
	// stays reliable and is still reported unclosed.
	source := "for i = 1 to 2\nif b\n"
	lines := sourceLines(source)
	blocks, _ := scanBlocks(lines)
	checkFindings(t, blockFindings(blocks), []Finding{
		{1, Error, "Missing next for this for block."},
	})
	if len(blocks) != 1 || blocks[0].closing.number != 0 {
		t.Fatalf("scanBlocks returned %+v, want one unclosed for", blocks)
	}
}

func TestScanBlocksIgnoresStrayClosers(t *testing.T) {
	blocks, _ := scanBlocks(sourceLines("endif\n"))
	checkFindings(t, blockFindings(blocks), nil)
	if len(blocks) != 0 {
		t.Fatalf("stray closer produced blocks %+v, want none", blocks)
	}
}

func TestBlockFindingsReportTerminatorMismatches(t *testing.T) {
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
			want: []Finding{
				{2, Error, "Expected index i after next to match this for block."},
			},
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
			want: []Finding{
				{1, Error, "Missing next for this for block."},
			},
		},
		{
			name:   "missing endSelect",
			source: "selectCase x\n",
			want: []Finding{
				{1, Error, "Missing endSelect for this selectCase block."},
			},
		},
		{
			name:   "missing until",
			source: "repeat\n",
			want: []Finding{
				{1, Error, "Missing until for this repeat block."},
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			blocks, _ := scanBlocks(sourceLines(test.source))
			checkFindings(t, blockFindings(blocks), test.want)
		})
	}
}

func TestMalformedCloserFindingsReportABareNextCloser(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{
			name:   "a bare next closing an open for block is reported",
			source: "for i = 1 to 2\nnext\n",
			want: []Finding{
				{2, Error, "A bare next closes this for block, so the loop variable is lost and the run aborts. Name the loop index after next."},
			},
		},
		{
			name:   "a bare next with no open for block stays silent",
			source: "next\n",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			checkFindings(t, malformedCloserFindings(sourceLines(test.source)), test.want)
		})
	}
}

func TestMalformedCloserFindingsReportAGluedOrExtraCloserTail(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{
			name:   "a glued assignment prefix closing an open for block is reported",
			source: "for i = 1 to 2\nnextstep=0\n",
			want: []Finding{
				{2, Error, gluedNextCloserMessage},
			},
		},
		{
			name:   "a digit-leading tail closing an open for block is reported",
			source: "for i = 1 to 2\nnext 2bin\n",
			want: []Finding{
				{2, Error, gluedNextCloserMessage},
			},
		},
		{
			name:   "an extra-name tail closing an open for block is reported",
			source: "for i = 1 to 2\nnext i j\n",
			want: []Finding{
				{2, Error, gluedNextCloserMessage},
			},
		},
		{
			name:   "a quoted tail closing an open for block is reported",
			source: "for i = 1 to 2\nnext \"i\"\n",
			want: []Finding{
				{2, Error, gluedNextCloserMessage},
			},
		},
		{
			name:   "a glued prefix with no open for block stays silent",
			source: "nextstep=0\n",
		},
		{
			name:   "an extra-name tail with no open for block stays silent",
			source: "next i j\n",
		},
		{
			name:   "a glued prefix inside an if block stays silent",
			source: "if a then\nnextstep=0\nendif\n",
		},
		{
			name:   "a glued prefix after the for block closed stays silent",
			source: "for i = 1 to 2\nnext i\nnextstep=0\n",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			checkFindings(t, malformedCloserFindings(sourceLines(test.source)), test.want)
		})
	}
}

func TestMalformedCloserDegradesDownstreamAnalysisOnce(t *testing.T) {
	// The malformed closer pairs through the uncertain-block path, so the
	// affected for blocks drop once and no per-line errors follow: the
	// later named closer draws nothing, and the body lines keep their
	// ordinary checks without a cascade.
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{
			name:   "a bare closer silences only its own line",
			source: "for i = 1 to 2\nnext\nx = i\nnext i\n",
			want: []Finding{
				{2, Error, bareNextCloserMessage},
			},
		},
		{
			name:   "a bare closer silences the outer loop's mismatch too",
			source: "for a = 1 to 2\nfor b = 1 to 2\nnext\nnext a\n",
			want: []Finding{
				{3, Error, bareNextCloserMessage},
			},
		},
		{
			name:   "a glued closer silences only its own line",
			source: "for i = 1 to 2\nnextstep=0\nx = i\nnext i\n",
			want: []Finding{
				{2, Error, gluedNextCloserMessage},
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			checkFindings(t, mustFindings(test.source), test.want)
		})
	}
}

func mustFindings(source string) []Finding {
	findings, _ := Analyze(source, Options{})
	return findings
}

func TestLoopFindingsWarnAboutStepZeroAndIndexReassignment(t *testing.T) {
	source := "for i = 1 to 10 step 0\ni = 3\nnext i\n"
	lines := sourceLines(source)
	blocks, _ := scanBlocks(lines)
	checkFindings(t, loopFindings(lines, blocks), []Finding{
		{1, Warning, "step 0 adds nothing to the index and the loop can repeat indefinitely. Use a nonzero step."},
		{2, Warning, "The loop index i is reassigned in the body; PCM reads the index back before adding the step, so this changes the iteration. Use a different variable for calculations in the body."},
	})
}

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
				{1, Warning, "step 0 adds nothing to the index and the loop can repeat indefinitely. Use a nonzero step."},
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
			lines := sourceLines(test.source)
			blocks, _ := scanBlocks(lines)
			checkFindings(t, loopFindings(lines, blocks), test.want)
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

func TestScanBlocksBlockShape(t *testing.T) {
	// Pin the block record itself: opening and closing source lines travel
	// with the block, so downstream checks read masked code from them.
	source := "for i = 1 to 2\nnext i\n"
	lines := sourceLines(source)
	blocks, _ := scanBlocks(lines)
	want := []block{{kind: forBlock, opening: lines[0], closing: lines[1]}}
	if !reflect.DeepEqual(blocks, want) {
		t.Fatalf("scanBlocks = %+v, want %+v", blocks, want)
	}
}
