package lint

import (
	"reflect"
	"testing"
)

func checkFindings(t *testing.T, got, want []Finding) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("findings\n got: %+v\nwant: %+v", got, want)
	}
}

func checkNotes(t *testing.T, got, want []string) {
	t.Helper()
	if len(got) != len(want) || !reflect.DeepEqual(got, want) && len(got) > 0 {
		t.Fatalf("notes\n got: %q\nwant: %q", got, want)
	}
}

func TestAnalyzeSortsFindingsIntoLineOrder(t *testing.T) {
	// The block check reports at the next line, the assignment check at the
	// earlier line; the sort must reorder across the check append order.
	source := "for i = 1 to 2\n1a = 3\nnext j\n"
	findings, notes := Analyze(source, Options{})
	checkFindings(t, findings, []Finding{
		{2, Error, "Assignment target 1a starts with a digit."},
		{3, Error, "Expected index i after next to match this for block."},
	})
	checkNotes(t, notes, nil)
}

func TestAnalyzeKeepsSameLineFindingsInCheckOrder(t *testing.T) {
	// One line hit by two checks keeps the checks' append order: the
	// digit-leading error before the quoted-Boolean warning.
	findings, _ := Analyze("1x = \"true\"\n", Options{})
	checkFindings(t, findings, []Finding{
		{1, Error, "Assignment target 1x starts with a digit."},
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

func TestAnalyzeSkipsAdvisoryWhenScriptContainsGoto(t *testing.T) {
	source := "x = y\ngoto somewhere\n"
	findings, notes := Analyze(source, Options{ExternalParams: true})
	checkFindings(t, findings, nil)
	checkNotes(t, notes, []string{
		"External-parameter analysis was skipped because the script contains goto.",
	})
}

func TestContainsGotoNeedsLineInitialGotoFollowedByText(t *testing.T) {
	tests := []struct {
		name string
		line string
		want bool
	}{
		{"goto with target", "goto somewhere", true},
		{"folded spelling", "GOTO somewhere", true},
		{"folded without word boundary", "gotoThere", true},
		{"bare goto has no text after the prefix", "goto", false},
		{"not line initial", "x = goto", false},
		{"other word starting with goto", "gotoish = 1", true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := containsGoto(sourceLines(test.line)); got != test.want {
				t.Fatalf("containsGoto(%q) = %v, want %v", test.line, got, test.want)
			}
		})
	}
}
