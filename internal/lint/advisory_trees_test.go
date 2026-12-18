package lint

import "testing"

// advisoryCase is one end-to-end case of the read advisory: the source, the
// advisories it reports in walk order, and its per-stop notes by line.
type advisoryCase struct {
	name   string
	source string
	want   []Finding
	notes  []int
}

func runAdvisoryCases(t *testing.T, tests []advisoryCase) {
	t.Helper()
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			findings, notes := runAdvisory(t, test.source)
			checkFindings(t, findings, test.want)
			var want []string
			for _, line := range test.notes {
				want = append(want, skipNoteAt(line))
			}
			checkNotes(t, notes, want)
		})
	}
}

// TestAdvisoryProvenComparison pins which if conditions let both branches'
// assignments survive the join: a comparison of two numeric literals, the
// whole condition, where a signed operand keeps its sign in its own group.
// Any other condition may skip both bodies, so x is not assigned at line 6.
func TestAdvisoryProvenComparison(t *testing.T) {
	branches := func(condition string) string {
		return "if " + condition + " then\nx = 1\nelse\nx = 2\nendif\ny = x\n"
	}
	unproven := []Finding{advisoryAt(6, "x")}
	runAdvisoryCases(t, []advisoryCase{
		{name: "a literal comparison", source: branches("1 < 2")},
		{name: "an equality comparison", source: branches("1 == 1")},
		{name: "every comparison operator", source: branches("1 <> 2") + branches("1 >= 2") + branches("1 <= 2") + branches("1 > 2")},
		{name: "a grouped comparison", source: branches("(1 < 2)")},
		{name: "a doubly grouped comparison", source: branches("((1 < 2))")},
		{name: "a grouped left operand", source: branches("(1) < 2")},
		{name: "a signed left operand in its own group", source: branches("(-1) < 2")},
		{name: "a signed right operand in its own group", source: branches("1 < (-2)")},
		{name: "a grouped plain right operand", source: branches("1 < (2)")},
		{name: "fractional literals", source: branches("1.5 < 2.")},
		{name: "an exponent literal", source: branches("1e5 < 2")},
		{name: "a signed left operand sharing the comparison group", source: branches("(-1 < 2)"), want: unproven},
		{name: "a signed left operand without its own group", source: branches("-1 < 2"), want: unproven},
		{name: "a signed right operand without its own group", source: branches("1 < -2"), want: unproven},
		{name: "a sign outside a grouped literal", source: branches("(-(1)) < 2"), want: unproven},
		{name: "arithmetic on the right", source: branches("1 < 2 + 3"), want: unproven},
		{name: "arithmetic on the left", source: branches("1 + 1 < 3"), want: unproven},
		{name: "two comparisons joined", source: branches("1 < 2 and 3 < 4"), want: unproven},
		{name: "a chained comparison", source: branches("1 < 2 < 3"), want: unproven},
		{name: "string literals", source: branches(`"a" < "b"`), want: unproven},
		{name: "a lone literal", source: branches("1"), want: unproven},
		{name: "a name comparison", source: branches("c == 1"), want: []Finding{advisoryAt(1, "c"), advisoryAt(6, "x")}},
		{name: "a lone = is no condition", source: branches("c = 1"), want: unproven, notes: []int{1}},
		{name: "an unclosed group is no condition", source: branches("1 < (2"), want: unproven, notes: []int{1}},
	})
}

// TestAdvisoryCommandReads pins what a command line reads, where an unknown
// call ends the path, and which lines degrade to the per-stop note.
func TestAdvisoryCommandReads(t *testing.T) {
	runAdvisoryCases(t, []advisoryCase{
		{name: "an assignment reads its value", source: "x = y + z\n", want: []Finding{advisoryAt(1, "y"), advisoryAt(1, "z")}},
		{name: "the target is no read", source: "x = 1\n"},
		{name: "a grouped value", source: "x = (1 + 2) * w\n", want: []Finding{advisoryAt(1, "w")}},
		{name: "a leading sign", source: "x = -1 + w\n", want: []Finding{advisoryAt(1, "w")}},
		{name: "a not operand", source: "x = not w\n", want: []Finding{advisoryAt(1, "w")}},
		{name: "number spellings read nothing", source: "x = 1e5 + 2.5 + 1e-5 + w\n", want: []Finding{advisoryAt(1, "w")}},
		{name: "true false and pi in any case", source: "x = TRUE + False + PI\n"},
		{name: "a name index write reads its index", source: "a[i] = w\n", want: []Finding{advisoryAt(1, "i"), advisoryAt(1, "w")}},
		{name: "a name index write registers no key", source: "a[i] = 1\nx = a[1]\n", want: []Finding{advisoryAt(1, "i"), advisoryAt(2, "a[1]")}},
		{name: "a literal index write registers its key", source: "a[1] = 1\nx = a[1]\n"},
		{name: "an expression index reads its names only", source: "x = PX[i + 1]\n", want: []Finding{advisoryAt(1, "i")}},
		{name: "a literal index read joins the reads in order", source: "x = PX[9] + c\n", want: []Finding{advisoryAt(1, "PX[9]"), advisoryAt(1, "c")}},
		{name: "a signed literal index", source: "x = PX[-2]\n", want: []Finding{advisoryAt(1, "PX[-2]")}},
		{name: "an exponent literal index keys as written", source: "PX[1e5] = 1\nx = PX[1e5] + PY[1e-5]\n", want: []Finding{advisoryAt(2, "PY[1e-5]")}},
		{name: "a message call reads its arguments", source: "message(w)\nx = message(y) + z\n", want: []Finding{advisoryAt(1, "w"), advisoryAt(2, "y"), advisoryAt(2, "z")}},
		{name: "an unknown call statement ends the path", source: "foo(w)\nx = v\n", want: []Finding{advisoryAt(1, "w")}, notes: []int{1}},
		{name: "a read after an unknown call is unreached", source: "x = foo(y) + z\n", want: []Finding{advisoryAt(1, "y")}, notes: []int{1}},
		{name: "reads before an unknown call are kept", source: "x = y + foo(z)\n", want: []Finding{advisoryAt(1, "y"), advisoryAt(1, "z")}, notes: []int{1}},
		{name: "an inner unknown call hides later arguments", source: "x = f(g(y), z)\n", want: []Finding{advisoryAt(1, "y")}, notes: []int{1}},
		{name: "an unknown call inside message", source: "x = message(foo())\n", notes: []int{1}},
		{name: "an unknown call in an index", source: "x = PX[foo()]\n", notes: []int{1}},
		{name: "a chained index", source: "x = a[1][2]\ny = w\n", want: []Finding{advisoryAt(2, "w")}, notes: []int{1}},
		{name: "a chained index target", source: "m[1][2] = w\n", notes: []int{1}},
		{name: "trailing text", source: "x = w extra\n", notes: []int{1}},
		{name: "an empty value", source: "x =\n", notes: []int{1}},
		{name: "a comparison line", source: "x == w\n", notes: []int{1}},
		{name: "a number target", source: "1 = w\n", notes: []int{1}},
		{name: "an operator word as an operand", source: "x = and + w\n", notes: []int{1}},
		{name: "a not with no operand", source: "x = not\n", notes: []int{1}},
		{name: "a bare name line", source: "foo\n", notes: []int{1}},
		{name: "a bare expression line", source: "w + 1\n", notes: []int{1}},
		{name: "a trailing comma in arguments", source: "foo(w,)\n", notes: []int{1}},
		{name: "an attribute", source: "x = a.b\n", notes: []int{1}},
		{name: "an index on a call", source: "x = f(1)[2]\n", notes: []int{1}},
		{name: "a chained assignment", source: "x = y = w\n", notes: []int{1}},
		{name: "a call on a group", source: "x = (f)(w)\n", notes: []int{1}},
		{name: "an attribute in an argument", source: "foo(a.b, w)\n", notes: []int{1}},
		{name: "a digit-led name", source: "x = 2abc + w\n", notes: []int{1}},
		{name: "a negative signed exponent index keys as written", source: "PX[-1e-5] = 1\nx = PX[-1e-5] + PY[-1e-5]\n", want: []Finding{advisoryAt(2, "PY[-1e-5]")}},
	})
}

// TestAdvisoryForHeaderReads pins the for header's reads: start, end, then
// step, for a header the strict reading takes and the split does not shift.
func TestAdvisoryForHeaderReads(t *testing.T) {
	loop := func(header string) string { return "for " + header + "\nnext i\n" }
	runAdvisoryCases(t, []advisoryCase{
		{name: "all three fields", source: loop("i = n to m step s"), want: []Finding{advisoryAt(1, "n"), advisoryAt(1, "m"), advisoryAt(1, "s")}},
		{name: "folded keywords", source: loop("i = n TO m STEP s"), want: []Finding{advisoryAt(1, "n"), advisoryAt(1, "m"), advisoryAt(1, "s")}},
		{name: "an expression index in the end", source: loop("i = 1 to PX[j]"), want: []Finding{advisoryAt(1, "j")}},
		{name: "the index is no read", source: loop("i = 1 to 5")},
		{name: "an unknown call ends the path", source: loop("i = foo() to n") + "x = w\n", notes: []int{1}},
		{name: "trailing text after the step", source: loop("i = 1 to n step 2 extra"), notes: []int{1}},
		{name: "a missing step value", source: loop("i = 1 to n step"), notes: []int{1}},
		{name: "a missing end value", source: loop("i = 1 to"), notes: []int{1}},
		{name: "a digit-led index name", source: loop("1e = 1 to n"), notes: []int{1}},
		{name: "a step inside the end name shifts the split", source: loop("i = 1 to maxSteps"), notes: []int{1}},
		{name: "a whole-word step in an index shifts the split", source: loop("i = 1 to limits[step]"), notes: []int{1}},
	})
}

// TestForHeaderSplitTakesTheWrittenKeywords pins quirk 5 where the keyword
// the header writes is not the first whole word: a name spelled to or step
// before the keyword.
func TestForHeaderSplitTakesTheWrittenKeywords(t *testing.T) {
	tests := []struct {
		header  string
		shifted bool
	}{
		{"i = to to 5", true},
		{"i = 1 to step step 2", true},
		{"i = 1 to 5 step 2", false},
		{"i = (to) to 5", true},
		{"i = 1 to n", false},
		{"bin = 1 TO 5 STEP 2", false},
		{"i = 1 to limits[step]", true},
		{"i = \"to\" to 5", true},
		{"i = 1 to 5 junk", false},
		{"i = 1 to 5 step 2 to", false},
	}
	for _, test := range tests {
		if got := forHeaderSplitShifted(test.header); got != test.shifted {
			t.Errorf("forHeaderSplitShifted(%q) = %v, want %v", test.header, got, test.shifted)
		}
	}
}

// TestAdvisoryCasePartReads pins the reads of a case line's match parts:
// the reference evaluates every part as an expression (SRC-EXP-33), before
// any branch runs, so each part reads against the state the selection
// starts with. A line with a part that does not parse degrades to the
// per-stop note, and its branch is still walked.
func TestAdvisoryCasePartReads(t *testing.T) {
	runAdvisoryCases(t, []advisoryCase{
		{name: "an is part reads its operand", source: "selectCase 1\ncase is > limit\nendSelect\n", want: []Finding{advisoryAt(2, "limit")}},
		{name: "a range reads both bounds", source: "selectCase 1\ncase lo to hi\nendSelect\n", want: []Finding{advisoryAt(2, "lo"), advisoryAt(2, "hi")}},
		{name: "an exact value reads its names", source: "selectCase 1\ncase 1, k + 1\nendSelect\n", want: []Finding{advisoryAt(2, "k")}},
		{name: "the test expression reads before the parts", source: "selectCase m\ncase k\nendSelect\n", want: []Finding{advisoryAt(1, "m"), advisoryAt(2, "k")}},
		{name: "an assignment before the selection covers a part", source: "limit = 1\nselectCase 1\ncase is > limit\nendSelect\n"},
		{name: "a branch assignment does not cover a later part", source: "selectCase 1\ncase 1\n    limit = 2\ncase is > limit\nendSelect\n", want: []Finding{advisoryAt(4, "limit")}},
		{name: "a statement filed under the selection covers a part", source: "selectCase 1\nlimit = 2\ncase is > limit\nendSelect\n"},
		{name: "a literal index part keys like any read", source: "PX[2] = 1\nselectCase 1\ncase PX[2], PX[3]\nendSelect\n", want: []Finding{advisoryAt(3, "PX[3]")}},
		{name: "a message call in a part", source: "selectCase 1\ncase message(k)\nendSelect\nz = 1\n", want: []Finding{advisoryAt(2, "k")}},
		{name: "an unknown call in a part ends the path", source: "selectCase 1\ncase foo(k), j\n    w = q\nendSelect\nz = r\n", want: []Finding{advisoryAt(2, "k")}, notes: []int{2}},
		{name: "an unparsed part degrades the line", source: "selectCase 1\ncase k, is j\n    w = q\nendSelect\n", want: []Finding{advisoryAt(3, "q")}, notes: []int{2}},
		{name: "caseElse reads nothing", source: "selectCase 1\ncase 1\ncaseElse\n    w = q\nendSelect\n", want: []Finding{advisoryAt(4, "q")}},
	})
}

// TestAdvisoryValueWithoutATree pins the stop where the parser builds no
// tree for a value the old reader took: a number written with its point
// first. The target is not registered.
func TestAdvisoryValueWithoutATree(t *testing.T) {
	runAdvisoryCases(t, []advisoryCase{
		{name: "a point-first number", source: "x = .5\ny = x\n", want: []Finding{advisoryAt(2, "x")}, notes: []int{1}},
	})
}

// TestAdvisoryLeadingPlusReadsTheTree pins a leading plus as a sign the
// parser builds a tree for: the value registers its target, and a field
// after a signed start is read.
func TestAdvisoryLeadingPlusReadsTheTree(t *testing.T) {
	runAdvisoryCases(t, []advisoryCase{
		{name: "a leading plus value registers its target", source: "x = +1\ny = x\n"},
		{name: "a leading plus on a name reads the name", source: "x = +n\n", want: []Finding{advisoryAt(1, "n")}},
		{name: "a leading plus in a for start reads the end", source: "for i = +1 to n\nnext i\n", want: []Finding{advisoryAt(1, "n")}},
	})
}
