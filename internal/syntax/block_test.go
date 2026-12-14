package syntax

import (
	"fmt"
	"testing"
)

func TestParseIfBlocks(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []wantStmt
	}{
		{
			name:   "if with else and endif",
			source: "if a == b then\nx = 1\nelse\ny = 2\nendif\n",
			want:   []wantStmt{{If, 1, false}, {Assignment, 2, false}, {Else, 3, false}, {Assignment, 4, false}, {EndIf, 5, false}},
		},
		{
			name:   "if without then keeps the whole rest as the condition",
			source: "if a == b\nx = 1\nendif\n",
			want:   []wantStmt{{If, 1, false}, {Assignment, 2, false}, {EndIf, 3, false}},
		},
		{
			name:   "missing endif degrades the if",
			source: "if a == b then\nx = 1\n",
			want:   []wantStmt{{If, 1, true}, {Assignment, 2, false}},
		},
		{
			name:   "stray endif degrades",
			source: "endif\n",
			want:   []wantStmt{{EndIf, 1, true}},
		},
		{
			name:   "endif closing a for degrades the closer",
			source: "for i = 1 to 3\nendif\nnext i\n",
			want:   []wantStmt{{For, 1, false}, {EndIf, 2, true}, {Next, 3, true}},
		},
		{
			name:   "else with no open if degrades",
			source: "for i = 1 to 3\nnext i\nelse\n",
			want:   []wantStmt{{For, 1, false}, {Next, 2, false}, {Else, 3, true}},
		},
		{
			name:   "second else degrades",
			source: "if a == b then\nelse\nelse\nendif\n",
			want:   []wantStmt{{If, 1, false}, {Else, 2, false}, {Else, 3, true}, {EndIf, 4, false}},
		},
		{
			name:   "elseif degrades",
			source: "if a == b then\nelseif c == d then\nendif\n",
			want:   []wantStmt{{If, 1, false}, {Expression, 2, true}, {EndIf, 3, false}},
		},
		{
			name:   "if( with no space is a command line",
			source: "if(x > 0)\n",
			want:   []wantStmt{{Expression, 1, false}},
		},
		{
			name:   "empty condition degrades",
			source: "if then\nendif\n",
			want:   []wantStmt{{If, 1, true}, {EndIf, 2, false}},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			checkStmts(t, parseStmts(t, test.source), test.want)
		})
	}
}

func TestParseIfDiagnostics(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []Diagnostic
	}{
		{
			name:   "missing endif",
			source: "if a == b then\nx = 1\n",
			want:   []Diagnostic{{1, "missing endif for the if at line 1"}},
		},
		{
			name:   "stray endif",
			source: "endif\n",
			want:   []Diagnostic{{1, "endif closes no open block"}},
		},
		{
			name:   "mismatched closer names the block it closes",
			source: "for i = 1 to 3\nendif\nnext i\n",
			want:   []Diagnostic{{2, "endif closes the for at line 1"}, {3, "next closes no open for"}},
		},
		{
			name:   "else with no open if",
			source: "else\n",
			want:   []Diagnostic{{1, "else with no open if"}},
		},
		{
			name:   "second else",
			source: "if a == b then\nelse\nelse\nendif\n",
			want:   []Diagnostic{{3, "second else for the if at line 1"}},
		},
		{
			name:   "elseif",
			source: "if a == b then\nelseif c == d then\nendif\n",
			want:   []Diagnostic{{2, "elseif is not supported; nest an if inside else"}},
		},
		{
			name:   "empty condition",
			source: "if then\nendif\n",
			want:   []Diagnostic{{1, "empty condition"}},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, diags := Parse(test.source)
			checkDiags(t, diags, test.want)
		})
	}
}

func TestParseIfConditions(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   string
	}{
		{
			name:   "condition before then",
			source: "if a == b then\nendif\n",
			want:   "a == b",
		},
		{
			name:   "condition with calls and strings",
			source: "if (len(optest) == 0) or (optest == \"\") then\nendif\n",
			want:   `(len(optest) == 0) or (optest == "")`,
		},
		{
			name:   "without then the whole rest is the condition",
			source: "if characteristicName.size == 0\nendif\n",
			want:   "characteristicName.size == 0",
		},
		{
			name:   "everything after the first then is discarded",
			source: "if a == b then x = 1\nendif\n",
			want:   "a == b",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			tree, diags := Parse(test.source)
			checkDiags(t, diags, nil)
			if got := tree.Stmts[0].Condition; got != test.want {
				t.Fatalf("condition: got %q, want %q", got, test.want)
			}
		})
	}
}

func TestParseForBlocks(t *testing.T) {
	tests := []struct {
		name           string
		source         string
		index          string
		start          string
		end            string
		step           string
		hasStep        bool
		headerDegraded bool
	}{
		{
			name:    "full header with step",
			source:  "for bin = 2 to 8 step 3\nnext bin\n",
			index:   "bin",
			start:   "2",
			end:     "8",
			step:    "3",
			hasStep: true,
		},
		{
			name:   "header without step",
			source: "for i = 1 to 3\nnext i\n",
			index:  "i",
			start:  "1",
			end:    "3",
		},
		{
			name:   "tight spacing",
			source: "for i=1 to protList.size\nnext i\n",
			index:  "i",
			start:  "1",
			end:    "protList.size",
		},
		{
			// The split cuts at the to inside total: the start field is
			// empty, so there is no index, and the end field runs from that
			// to onward, as the reference cuts it.
			name:           "an index containing to mangles the header",
			source:         "for total = 1 to 5\nnext total\n",
			index:          "",
			start:          "",
			end:            "tal = 1 to 5",
			headerDegraded: true,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			tree, _ := Parse(test.source)
			stmt := tree.Stmts[0]
			if stmt.Kind != For {
				t.Fatalf("kind: got %s, want %s", stmt.Kind, For)
			}
			if stmt.Index != test.index || stmt.Start != test.start || stmt.End != test.end ||
				stmt.Step != test.step || stmt.HasStep != test.hasStep || stmt.Degraded != test.headerDegraded {
				t.Fatalf("header\n got: index %q start %q end %q step %q hasStep %v degraded %v\nwant: index %q start %q end %q step %q hasStep %v degraded %v",
					stmt.Index, stmt.Start, stmt.End, stmt.Step, stmt.HasStep, stmt.Degraded,
					test.index, test.start, test.end, test.step, test.hasStep, test.headerDegraded)
			}
		})
	}
}

func TestParseForDiagnostics(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []Diagnostic
	}{
		{
			name:   "missing next",
			source: "for i = 1 to 3\nx = 1\n",
			want:   []Diagnostic{{1, "missing next for the for at line 1"}},
		},
		{
			name:   "bare next closing a loop degrades",
			source: "for i = 1 to 3\nnext\n",
			want:   []Diagnostic{{2, "next without an index name"}},
		},
		{
			name:   "stray next degrades",
			source: "next i\n",
			want:   []Diagnostic{{1, "next closes no open for"}},
		},
		{
			name:   "malformed for header",
			source: "for i 1 to 3\nnext i\n",
			want:   []Diagnostic{{1, "malformed for header"}},
		},
		{
			name:   "multi-word next tail degrades",
			source: "for i = 1 to 3\nnext in dex\n",
			want:   []Diagnostic{{2, "malformed next closer"}},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, diags := Parse(test.source)
			checkDiags(t, diags, test.want)
		})
	}
}

func TestParseRepeatBlocks(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []wantStmt
	}{
		{
			name:   "repeat with until",
			source: "repeat\nx = 1\nuntil x >= 3\n",
			want:   []wantStmt{{Repeat, 1, false}, {Assignment, 2, false}, {Until, 3, false}},
		},
		{
			// There is no one-line form: the until on the repeat line is
			// dropped tail text, and the loop never closes.
			name:   "an until on the repeat line closes nothing",
			source: "repeat f(1) until a == b\ny = 1\n",
			want:   []wantStmt{{Repeat, 1, true}, {Assignment, 2, false}},
		},
		{
			name:   "a later until closes a repeat whose line carries one",
			source: "repeat f(1) until a == b\ny = 1\nuntil y > 2\n",
			want:   []wantStmt{{Repeat, 1, true}, {Assignment, 2, false}, {Until, 3, false}},
		},
		{
			name:   "missing until degrades the repeat",
			source: "repeat\nx = 1\n",
			want:   []wantStmt{{Repeat, 1, true}, {Assignment, 2, false}},
		},
		{
			name:   "until without a condition degrades",
			source: "repeat\nx = 1\nuntil \n",
			want:   []wantStmt{{Repeat, 1, false}, {Assignment, 2, false}, {Until, 3, true}},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			checkStmts(t, parseStmts(t, test.source), test.want)
		})
	}
}

func TestParseRepeatConditions(t *testing.T) {
	tree, diags := Parse("repeat\nx = 1\nuntil checkStr\n")
	checkDiags(t, diags, nil)
	if got := tree.Stmts[0].Body[1].Condition; got != "checkStr" {
		t.Fatalf("until condition: got %q, want %q", got, "checkStr")
	}
	// The condition comes from the later until line, never from the
	// opener's own tail, and the opener's tail is no body statement.
	tree, diags = Parse("repeat f(1) until a == b\ny = 1\nuntil y > 2\n")
	checkDiags(t, diags, []Diagnostic{{Line: 1, Message: "malformed repeat header"}})
	repeat := tree.Stmts[0]
	if repeat.Condition != "" {
		t.Fatalf("repeat header condition: got %q, want none", repeat.Condition)
	}
	if got := repeat.Body[len(repeat.Body)-1].Condition; got != "y > 2" {
		t.Fatalf("until condition: got %q, want %q", got, "y > 2")
	}
	if len(repeat.Body) != 2 || repeat.Body[0].Line != 2 {
		t.Fatalf("repeat body: got %d statements, want line 2 and the until", len(repeat.Body))
	}
}

func TestParseSelectBlocks(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []wantStmt
	}{
		{
			name: "full selection",
			source: "selectCase batchSize\n" +
				"case 1, 2\n" +
				"tray = \"Small\"\n" +
				"caseElse\n" +
				"tray = \"Other\"\n" +
				"endSelect\n",
			want: []wantStmt{
				{SelectCase, 1, false}, {Case, 2, false}, {Assignment, 3, false},
				{CaseElse, 4, false}, {Assignment, 5, false}, {EndSelect, 6, false},
			},
		},
		{
			name:   "selectCase without a test degrades",
			source: "selectCase\ncase 1\nendSelect\n",
			want:   []wantStmt{{SelectCase, 1, true}, {Case, 2, false}, {EndSelect, 3, false}},
		},
		{
			name:   "bare case degrades",
			source: "selectCase x\ncase\nendSelect\n",
			want:   []wantStmt{{SelectCase, 1, false}, {Case, 2, true}, {EndSelect, 3, false}},
		},
		{
			name:   "case outside a selection degrades",
			source: "case 1\n",
			want:   []wantStmt{{Case, 1, true}},
		},
		{
			name:   "missing endSelect degrades the selection",
			source: "selectCase x\ncase 1\ny = 2\n",
			want:   []wantStmt{{SelectCase, 1, true}, {Case, 2, false}, {Assignment, 3, false}},
		},
		{
			name:   "selection without a case degrades the selection",
			source: "selectCase x\nendSelect\n",
			want:   []wantStmt{{SelectCase, 1, true}, {EndSelect, 2, false}},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			checkStmts(t, parseStmts(t, test.source), test.want)
		})
	}
}

func TestParseSelectDiagnostics(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []Diagnostic
	}{
		{
			name:   "selectCase without a test",
			source: "selectCase\ncase 1\nendSelect\n",
			want:   []Diagnostic{{1, "selectCase without a test expression"}},
		},
		{
			name:   "bare case",
			source: "selectCase x\ncase\nendSelect\n",
			want:   []Diagnostic{{2, "case without a match list"}},
		},
		{
			name:   "case outside a selection",
			source: "case 1\n",
			want:   []Diagnostic{{1, "case with no open selectCase"}},
		},
		{
			name:   "missing endSelect",
			source: "selectCase x\ncase 1\n",
			want:   []Diagnostic{{1, "missing endSelect for the selectCase at line 1"}},
		},
		{
			name:   "selection without a case",
			source: "selectCase x\nendSelect\n",
			want:   []Diagnostic{{1, "selectCase without a case"}},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, diags := Parse(test.source)
			checkDiags(t, diags, test.want)
		})
	}
}

func TestParseCaseMatches(t *testing.T) {
	tree, diags := Parse("selectCase x\ncase 1, 2\nendSelect\n")
	checkDiags(t, diags, nil)
	matches := tree.Stmts[0].Body[0].Matches
	if len(matches) != 2 || matches[0] != "1" || matches[1] != "2" {
		t.Fatalf("matches: got %q, want [1 2]", matches)
	}
	tree, diags = Parse("selectCase x\ncase \"a,b\"\nendSelect\n")
	checkDiags(t, diags, nil)
	matches = tree.Stmts[0].Body[0].Matches
	if len(matches) != 1 || matches[0] != `"a,b"` {
		t.Fatalf("quoted matches: got %q, want one part", matches)
	}
}

func TestParseNesting(t *testing.T) {
	source := "for i = 1 to 3\n" +
		"if a == b then\n" +
		"x = 1\n" +
		"else\n" +
		"y = 2\n" +
		"endif\n" +
		"next i\n"
	tree, diags := Parse(source)
	checkDiags(t, diags, nil)
	if len(tree.Stmts) != 1 {
		t.Fatalf("top-level statements: got %d, want 1", len(tree.Stmts))
	}
	loop := tree.Stmts[0]
	if loop.Kind != For || len(loop.Body) != 2 {
		t.Fatalf("loop body: got %d statements, want 2", len(loop.Body))
	}
	branch := loop.Body[0]
	if branch.Kind != If || len(branch.Body) != 2 || len(branch.ElseBody) != 2 {
		t.Fatalf("branch bodies: got %d and %d, want 2 and 2", len(branch.Body), len(branch.ElseBody))
	}
	if fmt.Sprint(branch.Body[1].Kind) != fmt.Sprint(Else) {
		t.Fatalf("first branch ends with %s, want else", branch.Body[1].Kind)
	}
}
