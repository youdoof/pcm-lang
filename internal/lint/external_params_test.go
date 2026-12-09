package lint

import (
	"reflect"
	"testing"
)

func TestAdvisoryFlagsUnassignedReads(t *testing.T) {
	findings, notes := runAdvisory(t, "x = y\n")
	checkFindings(t, findings, []Finding{advisoryAt(1, "y")})
	checkNotes(t, notes, nil)
}

func TestAdvisoryRespectsPriorAssignmentsAndExactCase(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{
			name:   "assigned name reads quietly",
			source: "y = 1\nx = y\n",
		},
		{
			name:   "assignment names are case-sensitive",
			source: "x = 1\ny = X\n",
			want:   []Finding{advisoryAt(2, "X")},
		},
		{
			name:   "true false and pi are exempt in any casing",
			source: "x = true + FALSE + Pi\n",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			findings, notes := runAdvisory(t, test.source)
			checkFindings(t, findings, test.want)
			checkNotes(t, notes, nil)
		})
	}
}

func TestAdvisoryMatchesIndexedKeys(t *testing.T) {
	// A literal-index write registers its indexed name as written; a
	// literal-index read consults those keys and names the indexed text as
	// written when nothing was written under it.
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{
			name:   "a read of the written key stays quiet",
			source: "PX[2] = 5\nx = PX[2]\n",
		},
		{
			name:   "a read under another literal index names the indexed text",
			source: "PX[2] = 5\nx = PX[9]\n",
			want:   []Finding{advisoryAt(2, "PX[9]")},
		},
		{
			name:   "a write under another index of the same base stays a may-read",
			source: "PY[2] = 5\nx = PX[2]\n",
			want:   []Finding{advisoryAt(2, "PX[2]")},
		},
		{
			name:   "indexed keys match the written case like plain names",
			source: "PX[2] = 5\nx = px[2]\n",
			want:   []Finding{advisoryAt(2, "px[2]")},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			findings, notes := runAdvisory(t, test.source)
			checkFindings(t, findings, test.want)
			checkNotes(t, notes, nil)
		})
	}
}

func TestExpressionIndexReadDegradesToANoteAndCoverageContinues(t *testing.T) {
	// The indexed value cannot be resolved to a key, so the read gets the
	// per-stop note while the rest of the path keeps its own coverage; the
	// index expression's own reads stay checked as they are today.
	findings, notes := runAdvisory(t, "PX[2] = 5\nx = PX[i]\ny = q\n")
	checkFindings(t, findings, []Finding{advisoryAt(2, "i"), advisoryAt(3, "q")})
	checkNotes(t, notes, []string{skipNoteAt(2)})
}

func TestStringIndexReadDegradesWithoutANote(t *testing.T) {
	// A string-literal index also cannot be resolved to a key, so the read
	// goes unchecked — but the string-literal-as-index error, a separate
	// default check, already names the line's broken access and its fix.
	// The advisory therefore records no per-stop note there, while the
	// statements after the line keep their own coverage.
	findings, notes := runAdvisory(t, "PX[2] = 1\nx = PX[\"a\"]\ny = after\n")
	checkFindings(t, findings, []Finding{advisoryAt(3, "after")})
	checkNotes(t, notes, nil)
}

func TestExpressionIndexReadLeavesTheStatementChecked(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []Finding
		notes  []string
	}{
		{
			name:   "plain reads around the indexed read keep their advisories",
			source: "y = a + PX[i] + c\nz = q\n",
			want:   []Finding{advisoryAt(1, "a"), advisoryAt(1, "i"), advisoryAt(1, "c"), advisoryAt(2, "q")},
			notes:  []string{skipNoteAt(1)},
		},
		{
			name:   "the statement's assignment still happens",
			source: "y = PX[i]\nz = y\n",
			want:   []Finding{advisoryAt(1, "i")},
			notes:  []string{skipNoteAt(1)},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			findings, notes := runAdvisory(t, test.source)
			checkFindings(t, findings, test.want)
			checkNotes(t, notes, test.notes)
		})
	}
}

func TestOpaqueCallStopsTheWalk(t *testing.T) {
	findings, notes := runAdvisory(t, "x = foo()\ny = z\n")
	// Reads before the call were checked (none here); the rest of the path is
	// not followed, so the read of z goes unchecked.
	checkFindings(t, findings, nil)
	checkNotes(t, notes, []string{skipNoteAt(1)})
}

func TestMessageCallDoesNotStopTheWalk(t *testing.T) {
	findings, notes := runAdvisory(t, "x = message(\"hi\")\ny = z\n")
	checkFindings(t, findings, []Finding{advisoryAt(2, "z")})
	checkNotes(t, notes, nil)
}

func TestReadsBeforeAnOpaqueCallAreStillChecked(t *testing.T) {
	findings, notes := runAdvisory(t, "x = y + foo()\nz = w\n")
	checkFindings(t, findings, []Finding{advisoryAt(1, "y")})
	checkNotes(t, notes, []string{skipNoteAt(1)})
}

func TestUnparseableStatementDegradesToANote(t *testing.T) {
	// The unsupported write is not treated as an assignment, so the later
	// read of x is still flagged.
	findings, notes := runAdvisory(t, "x = (\ny = 1\nz = x\n")
	checkFindings(t, findings, []Finding{advisoryAt(3, "x")})
	checkNotes(t, notes, []string{skipNoteAt(1)})
}

func TestIfBranchAssignmentsNeedAProvenBooleanCondition(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{
			name:   "unproven condition keeps only the skipping path",
			source: "if c then\nx = 1\nelse\nx = 2\nendif\ny = x\n",
			want:   []Finding{advisoryAt(1, "c"), advisoryAt(6, "x")},
		},
		{
			name:   "proven boolean condition joins both branches",
			source: "if 1 < 2 then\nx = 1\nelse\nx = 2\nendif\ny = x\n",
		},
		{
			name:   "join keeps only assignments both branches make",
			source: "if 1 < 2 then\nx = 1\nelse\ny = 2\nendif\nz = x\n",
			want:   []Finding{advisoryAt(6, "x")},
		},
		{
			name:   "without an else no branch assignment survives",
			source: "if 1 < 2 then\nx = 1\nendif\ny = x\n",
			want:   []Finding{advisoryAt(4, "x")},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			findings, notes := runAdvisory(t, test.source)
			checkFindings(t, findings, test.want)
			checkNotes(t, notes, nil)
		})
	}
}

func TestForLoopSemantics(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []Finding
		notes  []string
	}{
		{
			name:   "the index from next survives the loop, body writes do not",
			source: "for i = 1 to 2\nx = 1\nnext i\ny = x\nz = i\n",
			want:   []Finding{advisoryAt(4, "x")},
		},
		{
			name:   "header reads are checked",
			source: "for i = n to 2\nnext i\n",
			want:   []Finding{advisoryAt(1, "n")},
		},
		{
			name:   "body reads see the loop index",
			source: "for i = 1 to 2\nx = i\nnext i\n",
		},
		{
			name:   "an opaque call in the header stops the walk",
			source: "for i = foo() to 2\nnext i\ny = z\n",
			notes:  []string{skipNoteAt(1)},
		},
		{
			name:   "a non-strict header degrades the whole loop",
			source: "for i = 1 to 2 extra\nw = q\nnext i\n",
			notes:  []string{skipNoteAt(1)},
		},
		{
			name:   "an expression index in the range notes the header and coverage continues",
			source: "for i = 1 to PX[j]\nx = 1\nnext i\ny = q\n",
			want:   []Finding{advisoryAt(1, "j"), advisoryAt(4, "q")},
			notes:  []string{skipNoteAt(1)},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			findings, notes := runAdvisory(t, test.source)
			checkFindings(t, findings, test.want)
			checkNotes(t, notes, test.notes)
		})
	}
}

func TestNeverRunsPartition(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []Finding
		notes  []string
	}{
		{
			name:   "a plain header runs the body",
			source: "for i = 1 to 2\nw = q\nnext i\n",
			want:   []Finding{advisoryAt(2, "q")},
		},
		{
			name: "an index containing the to substring empties the start value",
			// The source-derived header split cuts at the first to
			// substring without word boundaries, so the cut lands before
			// the =.
			source: "for total = 1 to 5\nw = q\nnext total\n",
			notes:  []string{neverRunsNoteAt(1)},
		},
		{
			name:   "a quoted start value containing to empties the split value",
			source: "for i = \"a to b\" to 5\nw = q\nnext i\n",
			notes:  []string{neverRunsNoteAt(1)},
		},
		{
			name:   "a quoted start value without to keeps the loop running",
			source: "for i = \"ab\" to 5\nw = q\nnext i\n",
			want:   []Finding{advisoryAt(2, "q")},
		},
		{
			name: "an expression-index read in a never-runs header still gets its note",
			// The header parse is strict, so the indexed read reaches the
			// advisory even though the loop never runs.
			source: "for total = 1 to PX[j]\nx = 1\nnext total\n",
			want:   []Finding{advisoryAt(1, "j")},
			notes:  []string{skipNoteAt(1), neverRunsNoteAt(1)},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			findings, notes := runAdvisory(t, test.source)
			checkFindings(t, findings, test.want)
			checkNotes(t, notes, test.notes)
		})
	}
}

func TestRepeatLoopSemantics(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []Finding
		notes  []string
	}{
		{
			name:   "body assignments survive until",
			source: "repeat\nx = 1\nuntil 1 == 1\ny = x\n",
		},
		{
			name:   "until reads are checked against the state after one body pass",
			source: "repeat\nx = 1\nuntil z == 1\n",
			want:   []Finding{advisoryAt(3, "z")},
		},
		{
			name:   "an unparseable until condition degrades",
			source: "repeat\nx = 1\nuntil x = 1\n",
			notes:  []string{skipNoteAt(3)},
		},
		{
			name:   "an opaque call in the until stops the walk",
			source: "repeat\nx = 1\nuntil foo() == 1\ny = z\n",
			notes:  []string{skipNoteAt(3)},
		},
		{
			name:   "an expression index in the until notes the condition and coverage continues",
			source: "repeat\nx = 1\nuntil PX[i]\ny = q\n",
			want:   []Finding{advisoryAt(3, "i"), advisoryAt(4, "q")},
			notes:  []string{skipNoteAt(3)},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			findings, notes := runAdvisory(t, test.source)
			checkFindings(t, findings, test.want)
			checkNotes(t, notes, test.notes)
		})
	}
}

func TestSelectCaseBlocksDegradeAsOneStatement(t *testing.T) {
	tests := []struct {
		name   string
		source string
		notes  []string
	}{
		{
			name:   "the whole select block is skipped, analysis resumes after it",
			source: "selectCase x\nw = q\nendSelect\nz = 1\n",
			notes:  []string{skipNoteAt(1)},
		},
		{
			name:   "an unclosed select block degrades to the end of the script",
			source: "selectCase x\nw = q\n",
			notes:  []string{skipNoteAt(1)},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			findings, notes := runAdvisory(t, test.source)
			checkFindings(t, findings, nil)
			checkNotes(t, notes, test.notes)
		})
	}
}

func TestNotesAreReportedInLineOrder(t *testing.T) {
	_, notes := runAdvisory(t, "x = (\ny = (\nz = 1\n")
	checkNotes(t, notes, []string{skipNoteAt(1), skipNoteAt(2)})
}

func TestJoinAssignmentsIntersectsReachedPaths(t *testing.T) {
	tests := []struct {
		name  string
		left  map[string]bool
		right map[string]bool
		want  map[string]bool
	}{
		{"nil left takes the right", nil, map[string]bool{"a": true}, map[string]bool{"a": true}},
		{"nil right keeps the left", map[string]bool{"a": true}, nil, map[string]bool{"a": true}},
		{"both nil stay nil", nil, nil, nil},
		{"only shared names survive", map[string]bool{"a": true, "b": true}, map[string]bool{"a": true, "c": true}, map[string]bool{"a": true}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := joinAssignments(test.left, test.right)
			if len(got) != len(test.want) {
				t.Fatalf("joinAssignments = %v, want %v", got, test.want)
			}
			for name := range test.want {
				if !got[name] {
					t.Fatalf("joinAssignments = %v, want %v", got, test.want)
				}
			}
		})
	}
}

func TestParseForHeaderStrictness(t *testing.T) {
	tests := []struct {
		name         string
		header       string
		reads        []string
		indexedReads []string
		opaque       bool
		strict       bool
	}{
		{"plain range", "i = 1 to 5", nil, nil, false, true},
		{"reads in all three parts", "i = n to m step s", []string{"n", "m", "s"}, nil, false, true},
		{"folded keywords", "i = n TO m STEP s", []string{"n", "m", "s"}, nil, false, true},
		{"an expression-index read lands in indexedReads", "i = 1 to PX[j]", []string{"j"}, []string{"PX[j]"}, false, true},
		{"trailing text after the increment", "i = 1 to 5 step 2 extra", nil, nil, false, false},
		{"missing increment", "i = 1 to 5 step", nil, nil, false, false},
		{"start runs into to", "i = to 5", []string{"to"}, nil, false, false},
		{"too instead of to", "i = 1 too 3", nil, nil, false, false},
		{"no assignment sign", "1 = 2 to 3", nil, nil, false, false},
		{"opaque call in the start", "i = foo() to 5", nil, nil, true, true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			parser, strict := parseForHeader(test.header)
			if !reflect.DeepEqual(parser.reads, test.reads) || !reflect.DeepEqual(parser.indexedReads, test.indexedReads) || parser.opaque != test.opaque || strict != test.strict {
				t.Fatalf("parseForHeader(%q) = (%q, %q, %v, %v), want (%q, %q, %v, %v)",
					test.header, parser.reads, parser.indexedReads, parser.opaque, strict, test.reads, test.indexedReads, test.opaque, test.strict)
			}
		})
	}
}

func TestStartValueEmptyMirrorsTheSourceDerivedHeaderSplit(t *testing.T) {
	tests := []struct {
		header string
		want   bool
	}{
		{"i = 1 to 5", false},
		{"i = 1 to 5 step 0", false},
		{"i = to 5", true},
		{"total = 1 to 5", true},
		{"i = 1 step 2 to 3", false},
		{"i = \"a to b\" to 5", true},
		{"i = \"ab\" to 5", false},
		{"i to 5", false},
	}
	for _, test := range tests {
		if got := startValueEmpty(test.header); got != test.want {
			t.Fatalf("startValueEmpty(%q) = %v, want %v", test.header, got, test.want)
		}
	}
}
