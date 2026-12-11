package lint

import "testing"

func TestAnalyzeSortsFindingsIntoLineOrder(t *testing.T) {
	// The block check reports at the next line, the assignment check at the
	// earlier line; the sort must reorder across the check append order.
	source := "for i = 1 to 2\n1a = 3\nnext j\n"
	findings, notes := Analyze(source, Options{})
	checkFindings(t, findings, []Finding{
		{2, Error, "The assignment target 1a is not a valid parameter name; parameter names cannot start with a digit. Rename the target."},
		{3, Error, "Expected index i after next to match this for block."},
	})
	checkNotes(t, notes, nil)
}

func TestAnalyzeKeepsSameLineFindingsInCheckOrder(t *testing.T) {
	// One line hit by two checks keeps the checks' append order: the
	// digit-leading error before the quoted-Boolean warning.
	findings, _ := Analyze("1x = \"true\"\n", Options{})
	checkFindings(t, findings, []Finding{
		{1, Error, "The assignment target 1x is not a valid parameter name; parameter names cannot start with a digit. Rename the target."},
		{1, Warning, "The parameter holds the text \"true\", not a Boolean. Use true or false without quotes."},
	})
}

func TestAnalyzeRunsExtraWarningsOnlyWhenRequested(t *testing.T) {
	source := "a = 1\nA = 2\n2**3**2\n"
	findings, notes := Analyze(source, Options{})
	checkFindings(t, findings, nil)
	checkNotes(t, notes, nil)

	findings, notes = Analyze(source, Options{ExtraWarnings: true})
	checkFindings(t, findings, []Finding{
		{2, Warning, "A defines a separate parameter from a; PCM names are case-sensitive."},
		{3, Warning, powerGroupingMessage},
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
	findings, notes := Analyze("x = y\ngoto somewhere\n", Options{ExternalParams: true})
	checkFindings(t, findings, []Finding{{1, Advisory, "This script may read y before assigning it. Check that a value is available when this line runs."}})
	checkNotes(t, notes, nil)
}

// The whole-file goto skip is gone at the flip: the advisory walks the
// pending-marker pass's executed statements, and a statement the walk never
// executes is skipped without a note. The shapes below are pinned through
// Analyze's advisory notes in external_params_test.go.
