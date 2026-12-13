package syntax

import "testing"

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
		{"a =-1\n", SplitPlain, "", Expression, ""},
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
