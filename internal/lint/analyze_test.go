package lint

import "testing"

func TestAnalyzeSortsFindingsIntoLineOrder(t *testing.T) {
	// The block check reports at the next line, the assignment check at the
	// earlier line; the sort must reorder across the check append order.
	source := "for i = 1 to 2\n1a = 3\nnext j\n"
	findings, notes := Analyze(source, Options{})
	checkFindings(t, findings, []Finding{
		{2, Error, "The assignment target 1a is not a valid parameter name; parameter names cannot start with a digit. Rename the target.", CheckDigitLedTarget},
		{3, Error, "Expected index i after next to match this for block.", CheckNextIndexMismatch},
	})
	checkNotes(t, notes, nil)
}

func TestAnalyzeKeepsSameLineFindingsInCheckOrder(t *testing.T) {
	// One line hit by two checks keeps the checks' append order: the
	// digit-leading error before the quoted-Boolean warning.
	findings, _ := Analyze("1x = \"true\"\n", Options{})
	checkFindings(t, findings, []Finding{
		{1, Error, "The assignment target 1x is not a valid parameter name; parameter names cannot start with a digit. Rename the target.", CheckDigitLedTarget},
		{1, Warning, "The parameter holds the text \"true\", not a Boolean. Use true or false without quotes.", CheckQuotedBoolean},
	})
}

func TestAnalyzeRunsExtraWarningsOnlyWhenRequested(t *testing.T) {
	source := "a = 1\nA = 2\nx = 2**3**2\n"
	findings, notes := Analyze(source, Options{})
	checkFindings(t, findings, nil)
	checkNotes(t, notes, nil)

	findings, notes = Analyze(source, Options{ExtraWarnings: true})
	checkFindings(t, findings, []Finding{
		{2, Warning, "A defines a separate parameter from a; PCM names are case-sensitive.", CheckCaseTwinName},
		{3, Warning, powerGroupingMessage, CheckChainedPower},
	})
	checkNotes(t, notes, nil)
}

func TestAnalyzeRunsAdvisoryOnlyWhenRequested(t *testing.T) {
	findings, notes := Analyze("x = y\n", Options{})
	checkFindings(t, findings, nil)
	checkNotes(t, notes, nil)

	findings, notes = Analyze("x = y\n", Options{ExternalParams: true})
	checkFindings(t, findings, []Finding{advisoryAt(1, "y")})
	checkNotes(t, notes, nil)
}

func TestAnalyzeWalksThePendingMarkerPass(t *testing.T) {
	// The whole-file goto skip is gone: the jump at line 2 makes the
	// statement the runtime never executes — nothing here, since the jump
	// is the last executed statement before the label — and the statements
	// around it keep their coverage.
	findings, notes := Analyze("x = y\ngoto somewhere\nsomewhere:\n", Options{ExternalParams: true})
	checkFindings(t, findings, []Finding{{1, Advisory, "This script may read y before assigning it. Check that a value is available when this line runs.", CheckExternalParameterRead}})
	checkNotes(t, notes, nil)
}

// The whole-file goto skip is gone at the flip: the advisory walks the
// pending-marker pass's executed statements, and a statement the walk never
// executes is skipped without a note. The shapes below are pinned through
// Analyze's advisory notes in external_params_test.go.

// A goto that runs inside a branch or loop body acts on the whole script: the
// rest of its body is skipped, the next label with its text in that body or
// an enclosing list catches it, and a label inside a block that is not running
// never does. The advisory follows each jump to its label and joins the jump's
// assignments with the path that falls through to the label.
func TestAnalyzeFollowsJumpsInsideBlocks(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []Finding
		notes  []string
	}{
		{
			name:   "the conditional exit of a top/done loop reaches the reads after done",
			source: "n = 0\ntop:\nn = n + 1\nif n > 3 then\ngoto done\nendif\ngoto top\ndone:\nx = q + n\n",
			want:   []Finding{advisoryAt(9, "q")},
		},
		{
			name:   "a forward jump inside one branch skips the rest of that branch up to its label",
			source: "if 1 == 1 then\ngoto skip\nw = 1\nskip:\nx = w\nendif\n",
			want:   []Finding{advisoryAt(5, "w")},
		},
		{
			name:   "a jump out of a for body lands on the later top-level label",
			source: "for i = 1 to 3\ngoto out\nnext i\nh = 2\nout:\nx = h + i\n",
			want:   []Finding{advisoryAt(6, "h")},
		},
		{
			name:   "a jump past an assignment leaves it unassigned at the label",
			source: "if 1 == 1 then\ngoto L\nendif\nw = 1\nL:\nx = w\n",
			want:   []Finding{advisoryAt(6, "w")},
		},
		{
			name: "a label inside a branch that is not running never catches the jump",
			// Were the else branch's label to catch the jump, the jump's
			// path, which never assigns w, would join there.
			source: "if 1 == 1 then\ngoto inner\nelse\nw = 1\ninner:\nx = w\nendif\n",
			want: []Finding{
				{2, Warning, "The label inner at line 5 is inside the else branch of the if at line 1, so this goto cannot reach it: a jump finds a label after it in its own block or an enclosing one, or at the top level. Move the label to the top level, or put the jump before it in the same block.", CheckGotoIntoBlock},
			},
		},
		{
			name:   "a label reached only by a backward jump carries the jump's assignments",
			source: "goto B\nA:\nx = q\ngoto C\nB:\nq = 1\ngoto A\nC:\n",
		},
		{
			name:   "a goto without one destination sets no pending marker",
			source: "if 1 == 1 then\ngoto a b\nx = q\nendif\n",
			want: []Finding{
				{2, Warning, "A goto needs exactly one destination: a label name or a number. Write the destination after goto.", CheckMalformedGoto},
				advisoryAt(3, "q"),
			},
		},
		{
			name:   "a jump in a loop body the header split cannot read keeps the zero-pass path",
			source: "for i = 1 to 2 extra\ngoto out\nnext i\nx = q\nout:\n",
			want: []Finding{
				{1, Error, "The end value of this for header, 2 extra, is not one expression. Write the header as for index = start to end, with an optional step increment.", CheckMalformedForHeader},
				advisoryAt(4, "q"),
			},
			notes: []string{skipNoteAt(1)},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			findings, notes := Analyze(test.source, Options{ExternalParams: true})
			checkFindings(t, findings, test.want)
			checkNotes(t, notes, test.notes)
		})
	}
}

func TestAnalyzeAdvisoryKeysALiteralIndexByItsValue(t *testing.T) {
	// The advisory keys an element written or read with a literal number
	// index, optionally negated, by that number rounded down (SRC-EXP-30,
	// source-read only), and a miss names the indexed text as written. An
	// index that is an expression keeps no key.
	fractional := func(line int, index string) Finding {
		return Finding{line, Warning, "The index is the fractional number " + index + "; use an integer literal or a parameter with an integer value for the index.", CheckFractionalIndex}
	}
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{
			name:   "a write under 2.0 is the element a read of 2 finds",
			source: "PX[2.0] = 1\na = PX[2]\n",
			want:   []Finding{fractional(1, "2.0")},
		},
		{
			name:   "a leading zero names the same element",
			source: "PX[02] = 1\na = PX[2]\n",
		},
		{
			name:   "a read under 2.9 rounds down to the written element",
			source: "PX[2] = 1\na = PX[2.9]\n",
			want:   []Finding{fractional(2, "2.9")},
		},
		{
			name:   "a negative fraction rounds down to the next lower integer",
			source: "PX[-1] = 1\na = PX[-0.5]\n",
		},
		{
			name:   "a negative fraction does not round toward zero",
			source: "PX[0] = 1\na = PX[-0.5]\n",
			want:   []Finding{advisoryAt(2, "PX[-0.5]")},
		},
		{
			name:   "a negated zero is element 0",
			source: "PX[-0.0] = 1\na = PX[0]\n",
		},
		{
			name:   "a miss names the indexed text as written",
			source: "PX[2] = 1\na = PX[3.0]\n",
			want:   []Finding{fractional(2, "3.0"), advisoryAt(2, "PX[3.0]")},
		},
		{
			name:   "a key keeps its base's case",
			source: "PX[2.0] = 1\na = px[2]\n",
			want:   []Finding{fractional(1, "2.0"), advisoryAt(2, "px[2]")},
		},
		{
			name:   "an exponent literal keys as written",
			source: "PX[2e0] = 1\na = PX[2]\nb = PX[2e0]\n",
			want:   []Finding{advisoryAt(2, "PX[2]")},
		},
		{
			name:   "an expression-index write registers no key",
			source: "PX[1 + 1] = 1\na = PX[2]\n",
			want:   []Finding{advisoryAt(2, "PX[2]")},
		},
		{
			name:   "an expression-index read is not reported",
			source: "a = PX[1 + 1]\n",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			findings, notes := Analyze(test.source, Options{ExternalParams: true})
			checkFindings(t, findings, test.want)
			checkNotes(t, notes, nil)
		})
	}
}
