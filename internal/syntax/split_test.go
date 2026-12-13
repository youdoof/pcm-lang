package syntax

import (
	"strings"
	"testing"
)

func TestParseFirstEqualsSplit(t *testing.T) {
	tests := []struct {
		source string
		split  SplitKind
		text   string
		kind   Kind
		target string
	}{
		{"a == b\n", SplitComparison, "a", Assignment, "a"},
		{"a[i] == b\n", SplitComparison, "a[i]", Assignment, "a"},
		{"a + 1 == b\n", SplitComparison, "a + 1", Expression, ""},
		{"2x == b\n", SplitComparison, "2x", Expression, ""},
		{"x >= 1\n", SplitOrdering, "x >", Expression, ""},
		{"x<=1\n", SplitOrdering, "x<", Expression, ""},
		{"a = b = c\n", SplitChained, "b = c", Assignment, "a"},
		{"count(x) = 1\n", SplitGuarded, "", Expression, ""},
		{"a[\"1\"] = 2\n", SplitGuarded, "", Expression, ""},
		{"a = 1\n", SplitPlain, "", Assignment, "a"},
		{"flag = a == b\n", SplitPlain, "", Assignment, "flag"},
		{"count(x) == 1\n", SplitPlain, "", Expression, ""},
		{"a <> b\n", SplitPlain, "", Expression, ""},
		{"a =-1\n", SplitPlain, "", Assignment, "a"},
		{"a[1] =-1\n", SplitPlain, "", Assignment, "a"},
		{"a=-b\n", SplitPlain, "", Assignment, "a"},
		{"x = a =-1\n", SplitPlain, "", Assignment, "x"},
		{"count(x) =-1\n", SplitPlain, "", Expression, ""},
		{"=-1\n", SplitPlain, "", Expression, ""},
	}
	for _, test := range tests {
		t.Run(test.source, func(t *testing.T) {
			tree, _ := Parse(test.source)
			stmt := tree.Stmts[0]
			if stmt.Split != test.split || stmt.SplitText != test.text || stmt.Kind != test.kind || stmt.Target != test.target {
				t.Fatalf("got split %d %q, kind %s, target %q; want split %d %q, kind %s, target %q",
					stmt.Split, stmt.SplitText, stmt.Kind, stmt.Target, test.split, test.text, test.kind, test.target)
			}
			if test.split != SplitPlain && !stmt.AssignmentShaped {
				t.Fatalf("a split line is an assignment attempt")
			}
		})
	}
}

// A comparison split keeps the indexed target's parsed index, and fails the
// value slot by construction.
func TestComparisonSplitKeepsTheTargetIndex(t *testing.T) {
	tree, _ := Parse("a[i + 1] == b\n")
	stmt := tree.Stmts[0]
	if stmt.TargetIndex != "i + 1" || stmt.TargetIndexExpr == nil || stmt.Value != nil || !stmt.ValueFailed {
		t.Fatalf("got index %q expr %v value %v failed %v", stmt.TargetIndex, stmt.TargetIndexExpr, stmt.Value, stmt.ValueFailed)
	}
	tree, _ = Parse("a[i +] == b\n")
	if tree.Stmts[0].TargetIndexExpr != nil || len(tree.Stmts[0].Diags) != 2 {
		t.Fatalf("a broken index records its own diagnostic: %v", tree.Stmts[0].Diags)
	}
}

// A minus glued to the first = is the value's sign: a =-1 parses exactly as
// a = -1, with no diagnostic.
func TestGluedSignIsThePlainAssignment(t *testing.T) {
	for _, source := range []string{"a =-1\n", "a[1] =-1\n", "a=-b*2\n"} {
		t.Run(source, func(t *testing.T) {
			tree, _ := Parse(source)
			stmt := tree.Stmts[0]
			if stmt.Kind != Assignment || len(stmt.Diags) != 0 || stmt.Value == nil {
				t.Fatalf("got kind %s, diags %v, value %v", stmt.Kind, stmt.Diags, stmt.Value)
			}
			spacedTree, _ := Parse(strings.Replace(source, "=", "= ", 1))
			if got, want := stmt.Value.String(), spacedTree.Stmts[0].Value.String(); got != want {
				t.Fatalf("value %s, want %s as with a space", got, want)
			}
		})
	}
}

// A plus glued to the first = reads exactly as the spaced a = +1, whatever
// the value slot then makes of a leading plus; the split adds no finding of
// its own.
func TestGluedPlusReadsAsTheSpacedForm(t *testing.T) {
	glued, _ := Parse("a =+1\n")
	spaced, _ := Parse("a = +1\n")
	g, s := glued.Stmts[0], spaced.Stmts[0]
	if g.Kind != s.Kind || g.Target != s.Target || len(g.Diags) != len(s.Diags) || g.ValueFailed != s.ValueFailed {
		t.Fatalf("glued %s %q %v, spaced %s %q %v", g.Kind, g.Target, g.Diags, s.Kind, s.Target, s.Diags)
	}
}
