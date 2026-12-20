package syntax

import (
	"fmt"
	"testing"
)

// The grammar's goto section: a jump line is `goto` followed by exactly
// one destination token, any run of characters with no blank, kept as
// label text.
func TestParseGotoTargets(t *testing.T) {
	tests := []struct {
		name   string
		source string
		label  string
		degrad bool
	}{
		{name: "word destination", source: "goto packDone\n", label: "packDone"},
		{name: "numbered destination", source: "goto 200\n", label: "200"},
		{name: "two destinations degrade", source: "goto pack done\n", degrad: true},
		{name: "punctuated destination", source: "goto pack,done\n", label: "pack,done"},
		{name: "quoted destination", source: `goto "packDone"` + "\n", label: `"packDone"`},
		{name: "a quoted blank splits the destination", source: `goto "pack done"` + "\n", degrad: true},
		{name: "no destination degrades", source: "goto \n", degrad: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			tree, diags := Parse(test.source)
			stmt := tree.Stmts[0]
			if stmt.Kind != Goto {
				t.Fatalf("kind: got %s, want %s", stmt.Kind, Goto)
			}
			if stmt.Label != test.label {
				t.Fatalf("label: got %q, want %q", stmt.Label, test.label)
			}
			if stmt.Degraded != test.degrad {
				t.Fatalf("degraded: got %v, want %v (diags %+v)", stmt.Degraded, test.degrad, diags)
			}
		})
	}
}

func TestParseGotoDiagnostics(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []Diagnostic
	}{
		{
			name:   "two destinations",
			source: "goto pack done\n",
			want:   []Diagnostic{{1, "malformed goto target"}},
		},
		{
			name:   "a punctuated destination is one token",
			source: "goto pack,done\n",
			want:   nil,
		},
		{
			name:   "no destination",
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

// The grammar's for section: the header is
// `for index = start to end [step increment]`; quirk 20 records the
// degradation for trailing text, a second `step`, and blank parts.
func TestParseForHeaderParts(t *testing.T) {
	tests := []struct {
		name    string
		source  string
		index   string
		start   string
		end     string
		step    string
		hasStep bool
		degrad  bool
	}{
		{
			name:   "expression parts",
			source: "for i = 1 to protList.size step n / 2\nnext i\n",
			index:  "i", start: "1", end: "protList.size", step: "n / 2", hasStep: true,
		},
		{
			name:   "negative bounds",
			source: "for i = -2 to -8 step -1\nnext i\n",
			index:  "i", start: "-2", end: "-8", step: "-1", hasStep: true,
		},
		{
			name:   "trailing text after the end mangles the header",
			source: "for i = 1 to 5 junk\nnext i\n",
			index:  "i", start: "1", end: "5 junk", degrad: true,
		},
		{
			name:   "a second step mangles the header",
			source: "for i = 1 to 5 step 1 step 2\nnext i\n",
			index:  "i", start: "1", end: "5", step: "1 step 2", hasStep: true, degrad: true,
		},
		{
			name:   "blank start value mangles the header",
			source: "for i = to 3\nnext i\n",
			index:  "i", start: "", end: "3", degrad: true,
		},
		{
			name:   "blank step value mangles the header",
			source: "for i = 1 to 3 step\nnext i\n",
			index:  "i", start: "1", end: "3", step: "", hasStep: true, degrad: true,
		},
		{
			name:   "a name containing step splits early",
			source: "for i = 1 to stepMax\nnext i\n",
			index:  "i", start: "1", end: "", step: "Max", hasStep: true, degrad: true,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			tree, diags := Parse(test.source)
			stmt := tree.Stmts[0]
			if stmt.Kind != For {
				t.Fatalf("kind: got %s, want %s", stmt.Kind, For)
			}
			if stmt.Index != test.index || stmt.Start != test.start || stmt.End != test.end ||
				stmt.Step != test.step || stmt.HasStep != test.hasStep || stmt.Degraded != test.degrad {
				t.Fatalf("header\n got: index %q start %q end %q step %q hasStep %v degraded %v\nwant: index %q start %q end %q step %q hasStep %v degraded %v",
					stmt.Index, stmt.Start, stmt.End, stmt.Step, stmt.HasStep, stmt.Degraded,
					test.index, test.start, test.end, test.step, test.hasStep, test.degrad)
			}
			if test.degrad {
				checkDiags(t, diags, []Diagnostic{{1, "malformed for header"}})
			}
		})
	}
}

// The grammar's for/next section: the closer is the word `next` followed
// by the loop's index name. Quirk 7 decides bare and non-name tails; the
// mismatch itself (quirk 6) stays with the rule layer, which compares the
// two extracted names. Quirk 10: a `next` with no open `for`, bare or
// named, closes nothing.
func TestParseNextClosers(t *testing.T) {
	tests := []struct {
		name    string
		source  string
		index   string
		degrad  bool
		diagMsg string
	}{
		{
			name:   "closer with the loop index",
			source: "for i = 1 to 3\nnext i\n",
			index:  "i",
		},
		{
			name:   "mismatched index classifies clean; the rule layer compares",
			source: "for bin = 1 to 3\nnext otherIndex\n",
			index:  "otherIndex",
		},
		{
			name:    "number tail is not an index name",
			source:  "for i = 1 to 3\nnext 5\n",
			index:   "5",
			degrad:  true,
			diagMsg: "malformed next closer",
		},
		{
			name:    "operator tail is not an index name",
			source:  "for i = 1 to 3\nnext i+1\n",
			index:   "i+1",
			degrad:  true,
			diagMsg: "malformed next closer",
		},
		{
			name:    "digit-leading tail is not an index name",
			source:  "for i = 1 to 3\nnext 2offset\n",
			index:   "2offset",
			degrad:  true,
			diagMsg: "malformed next closer",
		},
		{
			name:    "bare next outside any loop closes nothing",
			source:  "next\n",
			index:   "",
			degrad:  true,
			diagMsg: "next closes no open for",
		},
		{
			name:   "glued closer text is a command line, so the for is left open",
			source: "for i = 1 to 3\nnextstep=0\n",
			index:  "",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			tree, diags := Parse(test.source)
			flat := flatten(tree.Stmts)
			var closer *Stmt
			var assign *Stmt
			for i := range flat {
				switch flat[i].Kind {
				case Next:
					closer = &flat[i]
				case Assignment:
					assign = &flat[i]
				}
			}
			if test.index == "" && closer == nil && test.diagMsg == "" {
				// No next statement at all is a valid outcome for the
				// glued-closer case; check the assignment instead.
				if assign == nil || assign.Degraded {
					t.Fatalf("glued closer line: got %+v, want a clean assignment", assign)
				}
				return
			}
			if closer == nil {
				t.Fatalf("no next statement found in %+v", flat)
			}
			if closer.Index != test.index {
				t.Fatalf("index: got %q, want %q", closer.Index, test.index)
			}
			if closer.Degraded != test.degrad {
				t.Fatalf("degraded: got %v, want %v (diags %+v)", closer.Degraded, test.degrad, diags)
			}
			var want []Diagnostic
			if test.diagMsg != "" {
				want = []Diagnostic{{closer.Line, test.diagMsg}}
			}
			checkDiags(t, diags, want)
		})
	}
}

// Quirk 11: a case line following the block's caseElse can never run,
// because caseElse runs when no case matched. The parser sees the
// structure and records the degradation.
func TestParseCaseAfterCaseElse(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []Diagnostic
	}{
		{
			name: "case after caseElse",
			source: "selectCase x\n" +
				"case 1\n" +
				"a = 1\n" +
				"caseElse\n" +
				"b = 2\n" +
				"case 3\n" +
				"endSelect\n",
			want: []Diagnostic{{6, "case after caseElse"}},
		},
		{
			name: "a second caseElse",
			source: "selectCase x\n" +
				"case 1\n" +
				"caseElse\n" +
				"caseElse\n" +
				"endSelect\n",
			want: []Diagnostic{{4, "caseElse after caseElse"}},
		},
		{
			name: "caseElse still terminates the branch list",
			source: "selectCase x\n" +
				"case 1\n" +
				"a = 1\n" +
				"caseElse\n" +
				"b = 2\n" +
				"endSelect\n",
			want: nil,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, diags := Parse(test.source)
			checkDiags(t, diags, test.want)
		})
	}
}

// The documented closers stand alone: `else` on its own line, a closing
// `endif`, a closing `endSelect`. Text after the keyword is a mis-shape
// the parse reports; the caseElse sibling is quirk 14's error.
func TestParseTrailingTextAfterClosers(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []Diagnostic
	}{
		{
			name:   "else with trailing text",
			source: "if a == b then\nelse x = 1\nendif\n",
			want:   []Diagnostic{{2, "else with trailing text"}},
		},
		{
			name:   "endif with trailing text",
			source: "if a == b then\nendif done\n",
			want:   []Diagnostic{{2, "endif with trailing text"}},
		},
		{
			name:   "endSelect with trailing text",
			source: "selectCase x\ncase 1\nendSelect done\n",
			want:   []Diagnostic{{3, "endSelect with trailing text"}},
		},
		{
			name:   "a clean else and endif stay silent",
			source: "if a == b then\nelse\nendif\n",
			want:   nil,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, diags := Parse(test.source)
			checkDiags(t, diags, test.want)
		})
	}
}

// The grammar's grouping tokens: the parser pairs each line's (…) and […]
// groups, and quirks 29 and 30 make an unclosed group and a surplus
// closer recognizable shapes. The diagnostics come from the expression
// parser; this table pins the seam from the statement side.
// The assignment-shape record: a command line whose classification matched
// the assignment form — a target (or any operand before a lone =) followed
// by = — carries AssignmentShaped even when the parser then rejected a part
// of the assignment; a line that matched no PCM form does not. The coverage
// notes read it as the parser's own recognition of an assignment attempt.
func TestParseAssignmentShaped(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   bool
	}{
		{name: "clean assignment", source: "total = count + 1\n", want: true},
		{name: "indexed assignment", source: "offsets[i] = 1\n", want: true},
		{name: "an invalid target keeps the shape", source: "5 KM = K * 10\n", want: true},
		{name: "a digit-led target keeps the shape", source: "2offset = 12\n", want: true},
		{name: "a two-name target keeps the shape", source: "total count = 3\n", want: true},
		{name: "an empty value keeps the shape", source: "x =\n", want: true},
		{name: "a broken index keeps the shape", source: "a[b[]] = 2\n", want: true},
		{name: "an unclosed bracket keeps the shape", source: "offsets[i = 1\n", want: true},
		{name: "a clean expression matches no assignment", source: "message(ready)\n", want: false},
		{name: "a bare string expression matches no assignment", source: `"just a string"` + "\n", want: false},
		{name: "a statement-level comparison splits at its first = into the assignment form", source: "x == y\n", want: true},
		{name: "a comparison after a quote or ( is one expression", source: "count(x) == 1\n", want: false},
		{name: "unparseable text matches no form", source: "Dear colleague,\n", want: false},
		{name: "an unterminated line never classifies", source: "message(\"unclosed\n", want: false},
		{name: "the elseif form is a keyword, not an assignment", source: "elseif x then\n", want: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			tree, _ := Parse(test.source)
			stmt := tree.Stmts[0]
			if stmt.AssignmentShaped != test.want {
				t.Fatalf("AssignmentShaped: got %v, want %v (kind %s, degraded %v, diags %+v)",
					stmt.AssignmentShaped, test.want, stmt.Kind, stmt.Degraded, stmt.Diags)
			}
		})
	}
}

// The value slot's structured verdict: ValueFailed reports that the slot
// did not parse into one expression — empty, or rejected tokens — while a
// rejected target, an elseif line, and an unterminated line stop before or
// around the slot and never set it. A group shape in the slot (a surplus
// closer) fails the slot too; the lint side yields that line to the group
// checks.
func TestParseValueFailed(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   bool
	}{
		{name: "a clean value parses", source: "total = count + 1\n", want: false},
		{name: "a clean command expression parses", source: "message(ready)\n", want: false},
		{name: "a value that is not one expression fails", source: "total = if ready = then 2.\n", want: true},
		{name: "an empty value fails", source: "total =\n", want: true},
		{name: "a command line that forms no expression fails", source: "probe offset\n", want: true},
		{name: "a group shape in the slot fails the slot too", source: "total = count + 3)\n", want: true},
		{name: "a rejected target stops before the slot", source: "2offset = 4\n", want: false},
		{name: "an elseif line never classifies a slot", source: "elseif x then\n", want: false},
		{name: "an unterminated line never classifies", source: "message(\"unclosed\n", want: false},
		{name: "a broken index leaves the value verdict clean", source: "offsets[b +] = 2\n", want: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			tree, diags := Parse(test.source)
			stmt := tree.Stmts[0]
			if stmt.ValueFailed != test.want {
				t.Fatalf("ValueFailed: got %v, want %v (kind %s, diags %+v)",
					stmt.ValueFailed, test.want, stmt.Kind, diags)
			}
		})
	}
}

// The for header's structured verdict: HeaderFailed reports that the
// header's own split failed — no to, no =, or a part that is not a
// well-formed expression — while a missing or glued closer degrades the
// statement without failing the header.
func TestParseHeaderFailed(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   bool
	}{
		{name: "a clean header parses", source: "for bin = 1 to 3\nnext bin\n", want: false},
		{name: "a header with no to fails", source: "for bin 1 3\nnext bin\n", want: true},
		{name: "a header with no = fails", source: "for bin to 3\nnext bin\n", want: true},
		{name: "a blank start value fails", source: "for bin = to 3\nnext bin\n", want: true},
		{name: "a part that is not an expression fails", source: "for bin = 1 to 8 junk\nnext bin\n", want: true},
		{name: "a quoted to inside the start value fails", source: "for i = \"to\" to 5\nnext i\n", want: true},
		{name: "a missing closer never fails the header", source: "for bin = 1 to 3\ntotal = total + bin\n", want: false},
		{name: "a glued closer never fails the header", source: "for i = 1 to 2\ntotal = total + i\nnextstep=0\n", want: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			tree, diags := Parse(test.source)
			stmt := tree.Stmts[0]
			if stmt.HeaderFailed != test.want {
				t.Fatalf("HeaderFailed: got %v, want %v (kind %s, diags %+v)",
					stmt.HeaderFailed, test.want, stmt.Kind, diags)
			}
		})
	}
}

// The distinction the verdict exists for: a broken closer degrades the for
// statement through the missing-closer diagnostic without failing the
// header, so Degraded alone cannot gate the header checks.
func TestParseHeaderFailedDistinctFromDegraded(t *testing.T) {
	tree, _ := Parse("for bin = 1 to 3\ntotal = total + bin\n")
	stmt := tree.Stmts[0]
	if !stmt.Degraded {
		t.Fatalf("Degraded: got false, want true (diags %+v)", stmt.Diags)
	}
	if stmt.HeaderFailed {
		t.Fatalf("HeaderFailed: got true, want false (diags %+v)", stmt.Diags)
	}
}

func TestParseGroupBalance(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []Diagnostic
	}{
		{
			name:   "unclosed parenthesis",
			source: "total = (count + 2 * 3\n",
			want:   []Diagnostic{{1, "unclosed group"}},
		},
		{
			name:   "an unclosed bracket in the target defeats the assignment match",
			source: "offsets[i = 1\n",
			want:   []Diagnostic{{1, "invalid assignment target"}},
		},
		{
			name:   "surplus closer",
			source: "total = count + 3)\n",
			want:   []Diagnostic{{1, "surplus closer"}},
		},
		{
			name:   "surplus bracket closer",
			source: "total = offsets[0]]\n",
			want:   []Diagnostic{{1, "surplus closer"}},
		},
		{
			name:   "paired groups stay clean",
			source: "total = (count + 2) * offsets[i + 1]\n",
			want:   nil,
		},
		{
			name:   "brackets inside a string are not groups",
			source: `s = "a(b]c"` + "\n",
			want:   nil,
		},
		{
			name:   "a fractional literal index parses clean at the seam",
			source: "PX[4.9] = 1\n",
			want:   nil,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, diags := Parse(test.source)
			checkDiags(t, diags, test.want)
		})
	}
}

// The function-definition block (`defineFunctionStart(Name)` …
// `defineFunctionEnd(Value)`) reads as ordinary command lines in the
// parser; the lint pass pairs the definition (quirks 47 and 48).
func TestParseFunctionDefinitionBlock(t *testing.T) {
	source := "defineFunctionStart(MyAverage)\n" +
		"result = (a + b) / 2\n" +
		"defineFunctionEnd(result)\n"
	tree, diags := Parse(source)
	checkDiags(t, diags, nil)
	kinds := []Kind{Expression, Assignment, Expression}
	for i, want := range kinds {
		if tree.Stmts[i].Kind != want {
			t.Fatalf("statement %d: got %s, want %s", i, tree.Stmts[i].Kind, want)
		}
	}
}

// Quirk 8: keyword-prefix names are legal names, so the lines are
// ordinary assignments. Quirk 25: a statement keyword used as a name is
// read as that statement, not an assignment.
func TestParseKeywordNameShapes(t *testing.T) {
	tests := []struct {
		name   string
		source string
		kind   Kind
	}{
		{name: "nextRun", source: "nextRun = 1\n", kind: Assignment},
		{name: "iffy", source: "iffy = 1\n", kind: Assignment},
		{name: "gotoLike", source: "gotoLike = 1\n", kind: Assignment},
		{name: "untilized", source: "untilized = 2\n", kind: Assignment},
		{name: "then is never a statement word", source: "then = 1\n", kind: Assignment},
		{name: "a statement keyword stays its statement", source: "goto = 1\n", kind: Goto},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			tree, diags := Parse(test.source)
			if tree.Stmts[0].Kind != test.kind {
				t.Fatalf("kind: got %s, want %s", tree.Stmts[0].Kind, test.kind)
			}
			if test.kind == Assignment {
				checkDiags(t, diags, nil)
			}
		})
	}
}

// The closing and branch words are not statement words (Linter-only): a
// line that leads with one followed by a lone = is a command line unless a
// block of the word's own kind is open, so at the top level, or inside a
// block of another kind, it assigns the parameter it names. Inside its own
// block the word keeps its closer or branch reading, and every other shape
// of the word — bare, or with a condition or match list — keeps the
// keyword reading and quirk 17's stray-closer diagnostics.
func TestParseClosingWordsAsNames(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []wantStmt
		diags  []Diagnostic
	}{
		{name: "until at the top level", source: "until = 3\n", want: []wantStmt{{Assignment, 1, false}}},
		{name: "case at the top level", source: "case = 1\n", want: []wantStmt{{Assignment, 1, false}}},
		{name: "caseElse at the top level", source: "caseElse = 1\n", want: []wantStmt{{Assignment, 1, false}}},
		{name: "else at the top level", source: "else = 1\n", want: []wantStmt{{Assignment, 1, false}}},
		{name: "endif at the top level", source: "endif = 1\n", want: []wantStmt{{Assignment, 1, false}}},
		{name: "endSelect at the top level", source: "endSelect = 1\n", want: []wantStmt{{Assignment, 1, false}}},
		{name: "the fold matches every casing", source: "ENDIF = 1\n", want: []wantStmt{{Assignment, 1, false}}},
		{name: "no space before the =", source: "until=3\n", want: []wantStmt{{Assignment, 1, false}}},
		{
			name:   "until inside an if is a name",
			source: "if a > 1 then\nuntil = 3\nendif\n",
			want:   []wantStmt{{If, 1, false}, {Assignment, 2, false}, {EndIf, 3, false}},
		},
		{
			name:   "else inside a for is a name",
			source: "for i = 1 to 2\nelse = 1\nnext i\n",
			want:   []wantStmt{{For, 1, false}, {Assignment, 2, false}, {Next, 3, false}},
		},
		{
			name:   "until inside its repeat is the closer",
			source: "repeat\nx = 1\nuntil = 3\n",
			want:   []wantStmt{{Repeat, 1, false}, {Assignment, 2, false}, {Until, 3, false}},
		},
		{
			name:   "until under an if inside a repeat is the closer",
			source: "repeat\nif a > 1 then\nuntil = 3\n",
			// A repeat is open, so the word keeps its closer reading; the
			// crossed closer consumes the if and leaves the repeat open.
			want: []wantStmt{{Repeat, 1, true}, {If, 2, false}, {Until, 3, true}},
			diags: []Diagnostic{
				{1, "missing until for the repeat at line 1"},
				{3, "until closes the if at line 2"},
			},
		},
		{
			name:   "case inside its selection is a branch",
			source: "selectCase k\ncase = 1\nx = 2\nendSelect\n",
			want:   []wantStmt{{SelectCase, 1, false}, {Case, 2, false}, {Assignment, 3, false}, {EndSelect, 4, false}},
		},
		{
			name:   "else inside its if is the branch word",
			source: "if a > 1 then\nelse = 1\nendif\n",
			want:   []wantStmt{{If, 1, false}, {Else, 2, true}, {EndIf, 3, false}},
			diags:  []Diagnostic{{2, "else with trailing text"}},
		},
		{
			name:   "a comparison is not a lone =",
			source: "until == 3\n",
			want:   []wantStmt{{Until, 1, true}},
			diags:  []Diagnostic{{1, "until closes no open block"}},
		},
		{
			name:   "a bare stray endif keeps the keyword reading",
			source: "endif\n",
			want:   []wantStmt{{EndIf, 1, true}},
			diags:  []Diagnostic{{1, "endif closes no open block"}},
		},
		{
			name:   "a stray case with a match list keeps the keyword reading",
			source: "case 1\n",
			want:   []wantStmt{{Case, 1, true}},
			diags:  []Diagnostic{{1, "case with no open selectCase"}},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			tree, diags := Parse(test.source)
			checkStmts(t, flatten(tree.Stmts), test.want)
			checkDiags(t, diags, test.diags)
		})
	}
}

// Pins for the parse seam's side of the rule-layer quirks: the parser
// keeps the condition and match text as written and stays lenient where
// the quirk table hands the check to the rule layer.
func TestParseLenientConditionAndMatchExtraction(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []string
		diags  []Diagnostic
	}{
		{
			name:   "a lone = in an if condition parses clean here",
			source: "if slotsPacked = 4 then\nendif\n",
			want:   []string{"slotsPacked = 4"},
		},
		{
			name:   "a then inside a longer name cuts the condition empty (quirk 4)",
			source: "if thenX == 1 then\nendif\n",
			want:   []string{""},
			diags:  []Diagnostic{{1, "empty condition"}},
		},
		{
			name:   "a then inside a quoted string cuts the condition early (quirk 4)",
			source: `if msg == "then x" then` + "\nendif\n",
			want:   []string{`msg == "`},
		},
		{
			name:   "step 0 is a clean header here",
			source: "for bin = 2 to 8 step 0\nnext bin\n",
			want:   []string{"bin", "2", "8", "0"},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			tree, diags := Parse(test.source)
			stmt := tree.Stmts[0]
			switch stmt.Kind {
			case If, Until:
				checkDiags(t, diags, test.diags)
				if stmt.Condition != test.want[0] {
					t.Fatalf("condition: got %q, want %q", stmt.Condition, test.want[0])
				}
			case For:
				checkDiags(t, diags, test.diags)
				got := []string{stmt.Index, stmt.Start, stmt.End, stmt.Step}
				if fmt.Sprint(got) != fmt.Sprint(test.want) {
					t.Fatalf("header parts: got %v, want %v", got, test.want)
				}
			default:
				t.Fatalf("kind: got %s", stmt.Kind)
			}
		})
	}
}

func TestParseCaseMatchExtraction(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []string
	}{
		{
			name:   "reversed range text kept as written",
			source: "selectCase x\ncase 6 to 3\nendSelect\n",
			want:   []string{"6 to 3"},
		},
		{
			name:   "is comparison part",
			source: "selectCase x\ncase is >= 5\nendSelect\n",
			want:   []string{"is >= 5"},
		},
		{
			name:   "mixed list",
			source: "selectCase x\ncase 1 to 3, is >= 5, \"ready\"\nendSelect\n",
			want:   []string{"1 to 3", "is >= 5", `"ready"`},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			tree, diags := Parse(test.source)
			checkDiags(t, diags, nil)
			matches := tree.Stmts[0].Body[0].Matches
			if fmt.Sprint(matches) != fmt.Sprint(test.want) {
				t.Fatalf("matches: got %v, want %v", matches, test.want)
			}
		})
	}
}

func TestParseLabelForms(t *testing.T) {
	tests := []struct {
		name    string
		source  string
		kind    Kind
		label   string
		degrad  bool
		diagMsg string
	}{
		{name: "bare number", source: "200\n", kind: Label, label: "200"},
		{name: "name colon", source: "packDone:\n", kind: Label, label: "packDone"},
		{name: "name space colon", source: "packDone :\n", kind: Label, label: "packDone"},
		{name: "a digit-led token is a numbered label whatever follows", source: "5KM=K*10\n", kind: Label, label: "5KM=K*10"},
		{name: "colon after a number is part of the numbered label", source: "200:\n", kind: Label, label: "200:"},
		{name: "digit-leading name before a colon is a numbered label", source: "2offset:\n", kind: Label, label: "2offset:"},
		{name: "one word before a final colon may hold =", source: "i=5:\n", kind: Label, label: "i=5"},
		{name: "a blank before the colon is dropped", source: "i=5 :\n", kind: Label, label: "i=5"},
		{name: "a block word before a colon is a label", source: "if:\n", kind: Label, label: "if"},
		{name: "the repeat prefix keeps the command reading", source: "repeatReady:\n", kind: Expression, degrad: true, diagMsg: "malformed expression"},
		{name: "the selectCase prefix keeps the command reading", source: "selectCaseReady:\n", kind: Expression, degrad: true, diagMsg: "malformed expression"},
		{name: "a colon that is not last is no label", source: "done: x = 1\n", kind: Expression, degrad: true, diagMsg: "invalid assignment target"},
		{name: "a ( before the colon is no label", source: "a(b):\n", kind: Expression, degrad: true, diagMsg: "malformed expression"},
		{name: "two words before the colon are no label", source: "a b:\n", kind: Expression, degrad: true, diagMsg: "malformed expression"},
		{name: "a blank after a digit-led word is no label", source: "5 KM = K * 10\n", kind: Expression, degrad: true, diagMsg: "invalid assignment target"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			tree, diags := Parse(test.source)
			stmt := tree.Stmts[0]
			if stmt.Kind != test.kind || stmt.Label != test.label || stmt.Degraded != test.degrad {
				t.Fatalf("stmt: got {kind %s, label %q, degraded %v}, want {kind %s, label %q, degraded %v}",
					stmt.Kind, stmt.Label, stmt.Degraded, test.kind, test.label, test.degrad)
			}
			var want []Diagnostic
			if test.diagMsg != "" {
				want = []Diagnostic{{1, test.diagMsg}}
			}
			checkDiags(t, diags, want)
		})
	}
}

// The condition slots carry a parsed tree: the if condition (the text the
// first-then cut leaves, when the rest of the header is that then alone or
// nothing), the until condition, and the selectCase test. A slot the
// expression parser rejects, and an if header whose cut leaves more than its
// then behind, carry no tree; their text stays in Condition.
func TestParseConditionExpr(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   string // the tree's canonical form; "" when no tree
	}{
		{name: "if condition", source: "if a + 1 > b then\nendif\n", want: "((a + 1) > b)"},
		{name: "then-less if", source: "if ready\nendif\n", want: "ready"},
		{name: "until condition", source: "repeat\nuntil n >= 3\n", want: "(n >= 3)"},
		{name: "selectCase test", source: "selectCase f(x)\ncase 1\nendSelect\n", want: "f(x)"},
		{name: "unparseable condition", source: "if ))) then\nendif\n"},
		{name: "lone = fails the parse", source: "if a = b then\nendif\n"},
		{name: "text after then", source: "if a then b = 1\nendif\n"},
		{name: "cut inside a name", source: "if athen > 1 then\nendif\n"},
		{name: "cut inside a string", source: "if a == \"then\" then\nendif\n"},
		{name: "empty condition", source: "if then\nendif\n"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			tree, _ := Parse(test.source)
			stmt := tree.Stmts[0]
			if stmt.Kind == Repeat {
				stmt = stmt.Body[0] // a closer sits in its block's body
			}
			got := ""
			if stmt.CondExpr != nil {
				got = stmt.CondExpr.String()
			}
			if got != test.want {
				t.Fatalf("CondExpr: got %q, want %q", got, test.want)
			}
		})
	}
}
