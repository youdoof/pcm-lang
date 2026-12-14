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

func TestExpressionIndexReadLeavesCoverageWhole(t *testing.T) {
	// An indexed read whose index is an expression cannot be resolved to a
	// key, so the read itself is not reported; the flip retired the
	// per-stop note, and coverage continues past the statement with the
	// statement's own bare reads still checked.
	findings, notes := runAdvisory(t, "PX[2] = 5\nx = PX[i]\ny = q\n")
	checkFindings(t, findings, []Finding{advisoryAt(2, "i"), advisoryAt(3, "q")})
	checkNotes(t, notes, nil)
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
	}{
		{
			name:   "plain reads around the indexed read keep their advisories",
			source: "y = a + PX[i] + c\nz = q\n",
			want:   []Finding{advisoryAt(1, "a"), advisoryAt(1, "i"), advisoryAt(1, "c"), advisoryAt(2, "q")},
		},
		{
			name:   "the statement's assignment still happens",
			source: "y = PX[i]\nz = y\n",
			want:   []Finding{advisoryAt(1, "i")},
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
			name: "a non-strict header still models the loop behind its note",
			// The header's own reads go unchecked behind the per-stop note;
			// the body is walked with the loop semantics, so its reads are
			// checked against the incoming state.
			source: "for i = 1 to 2 extra\nw = q\nnext i\n",
			want:   []Finding{advisoryAt(2, "q")},
			notes:  []string{skipNoteAt(1)},
		},
		{
			name: "an expression index in the range leaves coverage whole",
			// The indexed range read is not resolvable and not reported;
			// the header's plain reads and the rest of the path keep their
			// coverage, and the flip retired the per-stop note.
			source: "for i = 1 to PX[j]\nx = 1\nnext i\ny = q\n",
			want:   []Finding{advisoryAt(1, "j"), advisoryAt(4, "q")},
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
			name:   "a quoted start value containing to is cut inside the quotes",
			source: "for i = \"a to b\" to 5\nw = q\nnext i\n",
			notes:  []string{"External-parameter analysis did not check the body of the loop at line 1; the linter's header split cuts its start value inside quoted text."},
		},
		{
			// Only a name-initial to leaves the start empty: a to later in
			// the name keeps the name's prefix before the cut, and the end
			// value takes the header's own =.
			name:   "a to later in the index name puts the = in the end value",
			source: "for stop = 1 to 5\nw = q\nnext stop\n",
			notes:  []string{"External-parameter analysis did not check the body of the loop at line 1; the linter's header split cuts the index name at its to, which leaves the header's = in the end value."},
		},
		{
			name:   "a step before the keyword to leaves no end value",
			source: "for stepLimit = 1 to 5\nw = q\nnext stepLimit\n",
			notes:  []string{"External-parameter analysis did not check the body of the loop at line 1; the linter's header split finds step before to, so the header has no end value."},
		},
		{
			// Quirk 5 flags the header, so its reads as written are not the
			// ones the split evaluates: the advisory leaves them unchecked.
			name:   "a to-led start name leaves the start value empty",
			source: "for i = total to 5\nw = q\nnext i\n",
			notes:  []string{neverRunsNoteAt(1)},
		},
		{
			// The split still finds an end and runs the body, but its end
			// is max, and the step is s: the header's reads go unchecked
			// behind the per-stop note, and the body is walked.
			name:   "a step inside the end name leaves the header's reads unchecked",
			source: "for i = 1 to maxSteps\nw = q\nnext i\n",
			want:   []Finding{advisoryAt(2, "q")},
			notes:  []string{skipNoteAt(1)},
		},
		{
			name:   "a quoted start value without to keeps the loop running",
			source: "for i = \"ab\" to 5\nw = q\nnext i\n",
			want:   []Finding{advisoryAt(2, "q")},
		},
		{
			name: "an expression-index read in a never-runs header is quirk 5's",
			// Quirk 5 flags the header, so the indexed read as written is
			// not checked, and the never-runs note stands alone.
			source: "for total = 1 to PX[j]\nx = 1\nnext total\n",
			notes:  []string{neverRunsNoteAt(1)},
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
			name: "an expression index in the until leaves coverage whole",
			// The indexed read is not resolvable and not reported; the flip
			// retired the per-stop note.
			source: "repeat\nx = 1\nuntil PX[i]\ny = q\n",
			want:   []Finding{advisoryAt(3, "i"), advisoryAt(4, "q")},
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

func TestSelectCaseWalksItsBranches(t *testing.T) {
	// The selectCase stop is gone: the test expression's reads are checked,
	// every branch is walked with the case-dispatch join (exactly one branch
	// runs), and a statement the parser filed directly under the selection
	// runs where it stands.
	findings, notes := runAdvisory(t, "selectCase x\nw = q\nendSelect\nz = 1\n")
	checkFindings(t, findings, []Finding{advisoryAt(1, "x"), advisoryAt(2, "q")})
	checkNotes(t, notes, nil)

	findings, notes = runAdvisory(t, "selectCase x\nw = q\n")
	checkFindings(t, findings, []Finding{advisoryAt(1, "x"), advisoryAt(2, "q")})
	checkNotes(t, notes, nil)
}

func TestSelectCaseBranchJoin(t *testing.T) {
	// Exactly one branch runs, so only the names every branch leaves
	// assigned survive the selection; a branch that assigns nothing keeps
	// nothing alive for the statements after it.
	findings, notes := runAdvisory(t, "selectCase mode\ncase 1\n    a = 1\ncase 2\n    b = 1\nendSelect\nz = a\n")
	checkFindings(t, findings, []Finding{advisoryAt(1, "mode"), advisoryAt(7, "a")})
	checkNotes(t, notes, nil)

	// A name both branches assign survives the join.
	findings, notes = runAdvisory(t, "selectCase mode\ncase 1\n    a = 1\ncaseElse\n    a = 2\nendSelect\nz = a\n")
	checkFindings(t, findings, []Finding{advisoryAt(1, "mode")})
	checkNotes(t, notes, nil)
}

func TestNotesAreReportedInLineOrder(t *testing.T) {
	_, notes := runAdvisory(t, "x = (\ny = (\nz = 1\n")
	checkNotes(t, notes, []string{skipNoteAt(1), skipNoteAt(2)})
}

func TestAdvisorySkipsRuntimeLabelLines(t *testing.T) {
	// The runtime's own classifier takes a digit-led single token for a
	// numbered label line even where the tree classifies it as a degraded
	// assignment; such a line executes nothing, so the walk skips it
	// silently alongside the tree's own label kinds.
	findings, notes := runAdvisory(t, "available = 1\ndone:\n200\n2offset=12\nmessage(available, probeOffset)\n")
	checkFindings(t, findings, []Finding{advisoryAt(5, "probeOffset")})
	checkNotes(t, notes, nil)
}

func TestUnterminatedStatementDegradesToANote(t *testing.T) {
	// Quoting that does not close leaves the line unreadable; the statement
	// degrades to its per-stop note and the rest of the path keeps its own
	// coverage.
	findings, notes := runAdvisory(t, "x = \"a\ny = z\n")
	checkFindings(t, findings, []Finding{advisoryAt(2, "z")})
	checkNotes(t, notes, []string{skipNoteAt(1)})
}

func TestUnclosedIfDegradesTheRemainder(t *testing.T) {
	// An if the flow pass never pairs — no endif anywhere — keeps the
	// shipped degradation: the header is the one unsupported statement, and
	// everything the parser nested inside it goes unchecked behind that
	// single note.
	findings, notes := runAdvisory(t, "if c then\nx = 1\ny = z\n")
	checkFindings(t, findings, nil)
	checkNotes(t, notes, []string{skipNoteAt(1)})
}

func TestIfWithoutThenDegradesTheWholeBlock(t *testing.T) {
	// A paired if whose condition the statement parse rejects — here the
	// missing then — degrades the whole block as one unsupported statement;
	// the walk resumes after its closer.
	findings, notes := runAdvisory(t, "if b\nx = 1\nendif\ny = z\n")
	checkFindings(t, findings, []Finding{advisoryAt(4, "z")})
	checkNotes(t, notes, []string{skipNoteAt(1)})
}

func TestOpaqueConditionStopsTheWalk(t *testing.T) {
	// The condition's reads were checked before the unknown effect; the
	// paths past the if are not followed.
	findings, notes := runAdvisory(t, "if clearParameter(c) then\nx = 1\nendif\ny = z\n")
	checkFindings(t, findings, []Finding{advisoryAt(1, "c")})
	checkNotes(t, notes, []string{skipNoteAt(1)})
}

func TestNonSeparatorElseMarkerFallsThrough(t *testing.T) {
	// A marker the runtime does not split on falls through into the true
	// branch, where the marker line runs as the unsupported statement it
	// is: the whole block walks as one branch, the marker earns its
	// per-stop note, and no branch assignment survives. A miscased ELSE is
	// a command line to the parser (quirk 68); an else followed by a tab
	// is an else statement to the parser, but the runtime splits only on
	// else alone or else and a space (SRC-CLS-27).
	for name, marker := range map[string]string{
		"a miscased ELSE":        "ELSE",
		"an else and a tab text": "else\tw = 3",
	} {
		t.Run(name, func(t *testing.T) {
			findings, notes := runAdvisory(t, "if 1 == 2 then\nx = 1\n"+marker+"\ny = 2\nendif\nz = x\n")
			checkFindings(t, findings, []Finding{advisoryAt(6, "x")})
			checkNotes(t, notes, []string{skipNoteAt(3)})
		})
	}
}

func TestUnrecognizedForHeaderModelsTheLoop(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []Finding
		notes  []string
	}{
		{
			// A header the strict parse rejects keeps its per-stop note for
			// the header's own reads; the closer is structure and the loop
			// is modeled, so the closer's index survives.
			name:   "the header earns its note and the loop is modeled",
			source: "for bin = to 3\nnext bin\nx = bin\n",
			notes:  []string{skipNoteAt(1)},
		},
		{
			name:   "the body's reads keep their own coverage",
			source: "for bin = to 3\nx = q\nnext bin\n",
			want:   []Finding{advisoryAt(2, "q")},
			notes:  []string{skipNoteAt(1)},
		},
		{
			name:   "an unclosed unrecognized header leaves the body walked",
			source: "for bin = to 3\nx = q\n",
			want:   []Finding{advisoryAt(2, "q")},
			notes:  []string{skipNoteAt(1)},
		},
		{
			name:   "an opaque call in the body ends the walk",
			source: "for bin = to 3\nx = foo()\nnext bin\ny = z\n",
			notes:  []string{skipNoteAt(1), skipNoteAt(2)},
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

func TestRepeatBodyPathDeathEndsTheWalk(t *testing.T) {
	// The body runs at least once, so a path that dies inside it leaves no
	// path to the until line: the condition goes unchecked and the walk
	// past the loop ends.
	findings, notes := runAdvisory(t, "repeat\nx = foo()\nuntil 1 == 1\ny = z\n")
	checkFindings(t, findings, nil)
	checkNotes(t, notes, []string{skipNoteAt(2)})
}

func TestRepeatLineTailNeverRuns(t *testing.T) {
	// There is no one-line repeat: the tail after repeat, its until
	// included, is dropped. The tail's assignment never runs, so the body's
	// read of x is unassigned, and the tail's condition reads nothing; the
	// later until line is the loop's condition.
	findings, notes := runAdvisory(t, "repeat x = 1 until done\ny = x\nuntil y > 0\n")
	checkFindings(t, findings, []Finding{advisoryAt(2, "x")})
	checkNotes(t, notes, nil)
}

func TestUnclosedRepeatStillChecksItsBody(t *testing.T) {
	// No until line exists, so no condition is checked; the body's
	// assignments still survive past the walk.
	findings, notes := runAdvisory(t, "repeat\nx = 1\ny = x\n")
	checkFindings(t, findings, nil)
	checkNotes(t, notes, nil)
}

func TestAdvisoryWalksNestedTreeStructure(t *testing.T) {
	// Nesting evaluates through the tree's own structure: the for body's
	// assignment lives in the branch clone, so it does not survive past
	// next even inside a proven branch.
	findings, notes := runAdvisory(t, "if 1 < 2 then\nfor i = 1 to 2\nx = q\nnext i\nendif\nz = x\n")
	checkFindings(t, findings, []Finding{advisoryAt(3, "q"), advisoryAt(6, "x")})
	checkNotes(t, notes, nil)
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
		{"no assignment sign after a name", "i to 5", nil, nil, false, false},
		{"nothing after the assignment sign", "i =", nil, nil, false, false},
		{"no end value", "i = 1 to", nil, nil, false, false},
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

func TestForSplitGapMirrorsTheSourceDerivedHeaderSplit(t *testing.T) {
	tests := []struct {
		header string
		want   string
	}{
		{"i = 1 to 5", ""},
		{"i = 1 to 5 step 0", ""},
		{"i = 1 to maxSteps", ""},
		{"i = to 5", splitGapStartEmpty},
		{"total = 1 to 5", splitGapStartEmpty},
		{"stop = 1 to 5", splitGapIndexCut},
		{"stepLimit = 1 to 5", splitGapStepFirst},
		{"i = steps to 5", splitGapStepFirst},
		{"i = 1 step 2 to 3", splitGapStepFirst},
		{"i = \"a to b\" to 5", splitGapQuoted},
		{"i = \"ab\" to 5", ""},
		{"i to 5", ""},
		{"i = 5", ""},
	}
	for _, test := range tests {
		if got := forSplitGap(test.header); got != test.want {
			t.Fatalf("forSplitGap(%q) = %q, want %q", test.header, got, test.want)
		}
	}
}

func TestAdvisorySelectCaseEdges(t *testing.T) {
	// A selection whose test expression the advisory cannot parse degrades
	// to its per-stop note, and the branches are still walked; an unquoted
	// name test is parsed and checked.
	findings, notes := runAdvisory(t, "selectCase mode +\ncase 1\n    w = q\nendSelect\n")
	checkFindings(t, findings, []Finding{advisoryAt(3, "q")})
	checkNotes(t, notes, []string{skipNoteAt(1)})

	// A case branch whose walk dies leaves the selection without a joining
	// path, so nothing survives past it.
	findings, notes = runAdvisory(t, "selectCase mode\ncase 1\n    w = foo()\nendSelect\nz = q\n")
	checkFindings(t, findings, []Finding{advisoryAt(1, "mode")})
	checkNotes(t, notes, []string{skipNoteAt(3)})

	// A statement filed directly under the selection runs before the
	// branches, so the branches see its assignments.
	findings, notes = runAdvisory(t, "selectCase mode\nw = 1\ncase 1\n    z = w\nendSelect\n")
	checkFindings(t, findings, []Finding{advisoryAt(1, "mode")})
	checkNotes(t, notes, nil)
}

func TestAdvisorySelectCaseDegradedTest(t *testing.T) {
	// A selection without a test expression degrades to its per-stop note;
	// an opaque call in the test ends the walk where the test stands.
	findings, notes := runAdvisory(t, "selectCase\ncase 1\n    w = q\nendSelect\nz = 1\n")
	checkFindings(t, findings, []Finding{advisoryAt(3, "q")})
	checkNotes(t, notes, []string{skipNoteAt(1)})

	findings, notes = runAdvisory(t, "selectCase foo()\ncase 1\n    w = q\nendSelect\nz = 1\n")
	checkFindings(t, findings, nil)
	checkNotes(t, notes, []string{skipNoteAt(1)})
}
