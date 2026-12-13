package syntax

import "testing"

// wantStmt pins one statement of the flattened tree: its kind, its source
// line, and whether the parse degraded it.
type wantStmt struct {
	kind     Kind
	line     int
	degraded bool
}

// flatten walks the tree in document order so tables can pin the whole
// recognized shape of a source without reaching into tree internals.
func flatten(stmts []*Stmt) []Stmt {
	var out []Stmt
	var walk func(stmts []*Stmt)
	walk = func(stmts []*Stmt) {
		for _, stmt := range stmts {
			out = append(out, *stmt)
			walk(stmt.Body)
			walk(stmt.ElseBody)
		}
	}
	walk(stmts)
	return out
}

func checkStmts(t *testing.T, got []Stmt, want []wantStmt) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("statement count: got %d, want %d\n got: %+v", len(got), len(want), got)
	}
	for i, w := range want {
		g := got[i]
		if g.Kind != w.kind || g.Line != w.line || g.Degraded != w.degraded {
			t.Fatalf("statement %d\n got: {kind %s, line %d, degraded %v}\nwant: {kind %s, line %d, degraded %v}",
				i, g.Kind, g.Line, g.Degraded, w.kind, w.line, w.degraded)
		}
	}
}

func checkDiags(t *testing.T, got, want []Diagnostic) {
	t.Helper()
	if len(got) == 0 {
		got = nil
	}
	if len(want) == 0 {
		want = nil
	}
	if len(got) != len(want) {
		t.Fatalf("diagnostics\n got: %+v\nwant: %+v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("diagnostic %d\n got: %+v\nwant: %+v", i, got[i], want[i])
		}
	}
}

func parseStmts(t *testing.T, source string) []Stmt {
	t.Helper()
	tree, _ := Parse(source)
	return flatten(tree.Stmts)
}

func TestParseCommandLines(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []wantStmt
	}{
		{
			name:   "assignment",
			source: "pieces = 4\n",
			want:   []wantStmt{{Assignment, 1, false}},
		},
		{
			name:   "assignment to an indexed target",
			source: "counts[slot] = 1\n",
			want:   []wantStmt{{Assignment, 1, false}},
		},
		{
			name:   "call statement",
			source: "display(\"Ready\")\n",
			want:   []wantStmt{{Expression, 1, false}},
		},
		{
			name:   "bare expression statement",
			source: "a + b\n",
			want:   []wantStmt{{Expression, 1, false}},
		},
		{
			name:   "blank and comment-only lines are skipped",
			source: "\n// only a comment\n   \npieces = 4\n",
			want:   []wantStmt{{Assignment, 4, false}},
		},
		{
			name:   "comment after code is cut before parsing",
			source: "pieces = 4 // the count\n",
			want:   []wantStmt{{Assignment, 1, false}},
		},
		{
			name:   "two-name target degrades",
			source: "alpha beta = 1\n",
			want:   []wantStmt{{Expression, 1, true}},
		},
		{
			name:   "digit-leading target degrades",
			source: "5 KM=K*10\n",
			want:   []wantStmt{{Expression, 1, true}},
		},
		{
			name:   "assignment without a value degrades",
			source: "pieces =\n",
			want:   []wantStmt{{Expression, 1, true}},
		},
		{
			name:   "lone = outside assignment shape degrades",
			source: "a + = b\n",
			want:   []wantStmt{{Expression, 1, true}},
		},
		{
			name:   "a statement-level comparison splits at its first = into an assignment",
			source: "a == b\n",
			want:   []wantStmt{{Assignment, 1, true}},
		},
		{
			name:   "dotted attribute reads are expressions",
			source: "protTyp = getParameterNamed(dict, pType.asSymbol).asString\n",
			want:   []wantStmt{{Assignment, 1, false}},
		},
		{
			name:   "trailing junk after an expression degrades",
			source: "getActual(\"Best Fit1\").x --> X Deviation\n",
			want:   []wantStmt{{Expression, 1, true}},
		},
		{
			name:   "numbered label",
			source: "200\n",
			want:   []wantStmt{{Label, 1, false}},
		},
		{
			name:   "word label",
			source: "packDone:\n",
			want:   []wantStmt{{Label, 1, false}},
		},
		{
			name:   "goto with a target",
			source: "goto packDone\n",
			want:   []wantStmt{{Goto, 1, false}},
		},
		{
			name:   "goto without a target degrades",
			source: "goto \n",
			want:   []wantStmt{{Goto, 1, true}},
		},
		{
			name:   "goto with a multi-word target degrades",
			source: "goto pack done\n",
			want:   []wantStmt{{Goto, 1, true}},
		},
		{
			name:   "unterminated string degrades",
			source: "label = \"Trial plate\n",
			want:   []wantStmt{{Expression, 1, true}},
		},
		{
			name:   "a // inside a string starts a comment, so the line degrades",
			source: "label = \"A//B\"\n",
			want:   []wantStmt{{Expression, 1, true}},
		},
		{
			name:   "doubled quotes inside a string stay terminated",
			source: "label = \"Plate \"\"A\"\"\"\n",
			want:   []wantStmt{{Assignment, 1, false}},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			checkStmts(t, parseStmts(t, test.source), test.want)
		})
	}
}

func TestParseDegradedDiagnostics(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []Diagnostic
	}{
		{
			name:   "unterminated string",
			source: "label = \"Trial plate\n",
			want:   []Diagnostic{{1, "unterminated string literal"}},
		},
		{
			name:   "two-name target",
			source: "alpha beta = 1\n",
			want:   []Diagnostic{{1, "invalid assignment target"}},
		},
		{
			name:   "assignment without a value",
			source: "pieces =\n",
			want:   []Diagnostic{{1, "malformed assignment"}},
		},
		{
			name:   "trailing junk after an expression",
			source: "getActual(\"Best Fit1\").x --> X Deviation\n",
			want:   []Diagnostic{{1, "malformed expression"}},
		},
		{
			name:   "goto without a target",
			source: "goto \n",
			want:   []Diagnostic{{1, "goto without a target"}},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, diags := Parse(test.source)
			checkDiags(t, diags, test.want)
		})
	}
}

func TestParseAssignmentParts(t *testing.T) {
	tests := []struct {
		name   string
		source string
		target string
		index  string
	}{
		{name: "plain target", source: "pieces = 4\n", target: "pieces"},
		{name: "indexed target", source: "counts[slot] = 1\n", target: "counts", index: "slot"},
		{name: "indexed target with an expression", source: "offsets[i + 1] = 2\n", target: "offsets", index: "i + 1"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			tree, diags := Parse(test.source)
			checkDiags(t, diags, nil)
			stmt := tree.Stmts[0]
			if stmt.Target != test.target || stmt.TargetIndex != test.index {
				t.Fatalf("target\n got: %q index %q\nwant: %q index %q", stmt.Target, stmt.TargetIndex, test.target, test.index)
			}
		})
	}
}

func TestParseLabelParts(t *testing.T) {
	tree, diags := Parse("goto packDone\n200\npackDone:\n")
	checkDiags(t, diags, nil)
	want := []string{"packDone", "200", "packDone"}
	for i, label := range want {
		if tree.Stmts[i].Label != label {
			t.Fatalf("label %d: got %q, want %q", i, tree.Stmts[i].Label, label)
		}
	}
}

// The block-form table the diagnostics read: every block form names itself
// and pairs with its own closer kind, whose spelling is the kind's own.
func TestBlockForms(t *testing.T) {
	tests := []struct {
		opener Kind
		name   string
		closer Kind
	}{
		{If, "if", EndIf},
		{For, "for", Next},
		{Repeat, "repeat", Until},
		{SelectCase, "selectCase", EndSelect},
	}
	for _, test := range tests {
		form, ok := BlockForms[test.opener]
		if !ok || form.Name != test.name || form.Closer != test.closer {
			t.Fatalf("BlockForms[%s] = %+v, want name %q closer %s", test.opener, form, test.name, test.closer)
		}
		if got := BlockName(test.opener); got != test.name {
			t.Fatalf("BlockName(%s) = %q, want %q", test.opener, got, test.name)
		}
		if got, ok := CloserKind(test.opener); !ok || got != test.closer {
			t.Fatalf("CloserKind(%s) = %q, %v, want %s", test.opener, got, ok, test.closer)
		}
		if got := BlockName(test.closer); got != string(test.closer) {
			t.Fatalf("BlockName(%s) = %q, want the kind's own spelling", test.closer, got)
		}
		if !IsCloser(test.closer) {
			t.Fatalf("IsCloser(%s) = false", test.closer)
		}
	}
	// A case branch is named by its own spelling and opens no block form.
	if got := BlockName(Case); got != "case" {
		t.Fatalf("BlockName(case) = %q", got)
	}
	if got := BlockName(CaseElse); got != "caseElse" {
		t.Fatalf("BlockName(caseElse) = %q", got)
	}
	if _, ok := CloserKind(Case); ok {
		t.Fatalf("CloserKind(case) reports a block form")
	}
	if IsCloser(Case) || IsCloser(If) || IsCloser(Goto) {
		t.Fatalf("IsCloser reports a non-closer kind")
	}
}

func TestCutCommentHasNoQuoteException(t *testing.T) {
	tests := []struct{ raw, want string }{
		{"x = 1 // note", "x = 1"},
		{"// whole line", ""},
		{`label = "A//B"`, `label = "A`},
		{`x = "a" // "b`, `x = "a"`},
		{"  plain  ", "plain"},
	}
	for _, test := range tests {
		if got := CutComment(test.raw); got != test.want {
			t.Errorf("CutComment(%q) = %q, want %q", test.raw, got, test.want)
		}
	}
}

func TestParseCommentInString(t *testing.T) {
	tests := []struct {
		name         string
		source       string
		unterminated bool
		inString     bool
	}{
		{"a closed string holding //", "label = \"A//B\"\n", true, true},
		{"a doubled quote before //", "label = \"A\"\"//B\"\n", true, true},
		{"a stray quote in the comment", "label = \"A//B\" // say \"hi\n", true, true},
		{"a string the author never closed", "label = \"A // note\n", true, false},
		{"a // after the closing quote", "label = \"A\" // \"B\n", false, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			stmts := parseStmts(t, test.source)
			if len(stmts) != 1 {
				t.Fatalf("got %d statements, want 1", len(stmts))
			}
			if stmts[0].Unterminated != test.unterminated || stmts[0].CommentInString != test.inString {
				t.Errorf("Unterminated, CommentInString = %v, %v; want %v, %v",
					stmts[0].Unterminated, stmts[0].CommentInString, test.unterminated, test.inString)
			}
		})
	}
}
