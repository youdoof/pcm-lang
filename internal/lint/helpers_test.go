package lint

import (
	"fmt"
	"reflect"
	"slices"
	"testing"

	"pcm-lang/internal/syntax"
)

// checkFindings fails the test unless got matches want exactly, including
// order, line numbers, kinds, message text, and check names. Every finding
// must also carry a name from the check table (ADR 0003): a finding with no
// name, or one the table does not list, fails even when want repeats it.
func checkFindings(t *testing.T, got, want []Finding) {
	t.Helper()
	for _, f := range got {
		if !slices.Contains(Checks, f.Check) {
			t.Errorf("finding at line %d has check name %q, which the check table does not list: %s", f.Line, f.Check, f.Message)
		}
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("findings\n got: %+v\nwant: %+v", got, want)
	}
}

// checkNotes fails the test unless got matches want exactly. Production
// builds its notes with make, so zero notes arrive as an empty non-nil
// slice while the tables write nil; both are normalized to plain nil so
// the comparison judges only content.
func checkNotes(t *testing.T, got, want []string) {
	t.Helper()
	if len(got) == 0 {
		got = nil
	}
	if len(want) == 0 {
		want = nil
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("notes\n got: %q\nwant: %q", got, want)
	}
}

// advisoryAt builds the advisory finding the external-parameter check
// reports for reading name at line; the message is composed inline in
// production, so the literal lives here.
func advisoryAt(line int, name string) Finding {
	return Finding{line, Advisory, fmt.Sprintf(
		"This script may read %s before assigning it. Check that a value is available when this line runs.", name), CheckExternalParameterRead}
}

func skipNoteAt(line int) string {
	return fmt.Sprintf(skipStatementNote, line)
}

func neverRunsNoteAt(line int) string {
	return fmt.Sprintf(neverRunsNote, line, splitGapStartEmpty)
}

// runAdvisory runs the external-parameter advisory over source: the parsed
// tree plus the shared document-level flow pass, the seam the advisory
// evaluates over.
func runAdvisory(t *testing.T, source string) ([]Finding, []string) {
	t.Helper()
	tree := parseSource(t, source)
	return externalParameterFindings(tree, newFlow(tree))
}

// parseSource parses source through the syntax package for the
// tree-evaluating check tables; parse diagnostics are not findings.
func parseSource(t *testing.T, source string) *syntax.Tree {
	t.Helper()
	tree, _ := syntax.Parse(source)
	return tree
}

// firstStatement returns the first statement of the tree.
func firstStatement(t *testing.T, tree *syntax.Tree) *syntax.Stmt {
	t.Helper()
	if len(tree.Stmts) == 0 {
		t.Fatalf("parsed tree has no statements")
	}
	return tree.Stmts[0]
}

// lineOf builds the masked-line view of a single source line — the comment
// cut, string mask, and quoting state the statement-level checks read
// through — the same construction statementLine performs per statement.
func lineOf(t *testing.T, text string) sourceLine {
	t.Helper()
	text = syntax.CutComment(text)
	masked, wellQuoted := maskStrings(text)
	return sourceLine{1, text, masked, wellQuoted}
}

func kindToken(kind shapeKind, text string, level int) shapeToken {
	return shapeToken{kind: kind, text: text, level: level}
}
