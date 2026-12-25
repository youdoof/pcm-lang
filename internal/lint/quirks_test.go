package lint

import (
	"slices"
	"testing"
)

// The structural quirk findings, one table per Grammar-document quirk the
// flip activates: 3 (elseif), 11 (branch after caseElse), 14 (caseElse
// trailing text, case with no matches), 15 (selection with no case), 16
// (statement outside a case branch), 17 (stray or wrong-kind closer or
// branch), 21 (goto without exactly one destination), 10 (a next with no
// open for), and 37 (a value slot the parser could not read as one
// expression).
func TestQuirkFindings(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{
			// Quirk 37: the parser degrades the value slot at the parse seam,
			// but until this rule no finding consumed the degradation, so the
			// blatantly broken line passed with exit 0.
			name:   "an assignment whose value does not parse is quirk 37's error",
			source: "total = if ready then 2.\n",
			want:   []Finding{{1, Error, valueNotExpressionMessage, CheckMalformedValue}},
		},
		{
			name:   "an assignment with no value after the = is quirk 37's error",
			source: "total =\n",
			want:   []Finding{{1, Error, valueMissingMessage, CheckMalformedValue}},
		},
		{
			name:   "a command line that forms no expression is quirk 37's error",
			source: "probe offset\n",
			want:   []Finding{{1, Error, commandNotExpressionMessage, CheckMalformedValue}},
		},
		{
			name:   "a lone == forms no expression either",
			source: "==\n",
			want:   []Finding{{1, Error, commandNotExpressionMessage, CheckMalformedValue}},
		},
		{
			name:   "degraded value slots report in line order, one per line",
			source: "first =\nsecond = if a then b.\nprobe offset\n",
			want: []Finding{
				{1, Error, valueMissingMessage, CheckMalformedValue},
				{2, Error, valueNotExpressionMessage, CheckMalformedValue},
				{3, Error, commandNotExpressionMessage, CheckMalformedValue},
			},
		},
		{
			// A repeat line's tail is dropped text, never an assignment, so
			// its empty value slot is not quirk 37's: quirk 49 reports the
			// tail itself.
			name:   "an empty value slot in a repeat line's tail is quirk 49's alone",
			source: "repeat total = until ready\nuntil ready\n",
			want:   []Finding{{1, Error, repeatTailMessage, CheckTextAfterBlockWord}},
		},
		{
			// A bare command word is one expression as written — a name — so
			// the line is syntactically valid and stays silent by design.
			// Whether the word names a built-in function is catalog
			// validation, a next-spec candidate (docs/grammar.md, "What this
			// document does not state").
			name:   "a bare command word stays silent",
			source: "gadget\n",
		},
		{
			// A value spelled as one keyword-shaped token reads as an
			// ordinary name (quirk 36's recorded silence), so the slot
			// parses and the line stays silent here too.
			name:   "a value that is only a keyword-shaped token stays silent",
			source: "total = then\n",
		},
		{
			// Composition: an unbalanced line keeps the group checks'
			// findings, so the value slot draws nothing at this seam.
			name:   "an unclosed group's slot failure stays with the group checks",
			source: "total = (ready + 3\n",
		},
		{
			name:   "a surplus closer's slot failure stays with the group checks",
			source: "total = count + 3)\n",
		},
		{
			// A rejected target stops the parse before the value slot, so
			// the target findings own the line and this check is silent.
			name:   "an invalid assignment target stays with the target checks",
			source: "2offset = 4\n",
		},
		{
			// The parse routes a quote-broken line around the value slot, so
			// the unterminated-string error owns the line alone.
			name:   "an unterminated line stays with the unterminated-string check",
			source: "message(\"ready\n",
		},
		{
			// The target-index slot's own parse failure is a recorded
			// limitation until its own dial row lands (quirk 37's row); the
			// value here parses, so the line stays silent.
			name:   "a broken target-index parse stays a recorded limitation",
			source: "offsets[b +] = 2\n",
		},
		{
			// A statement outside a case branch draws quirk 16 and the
			// value-slot error on the same line — two defects, one line.
			// The findings keep the walk's order here and sort by line in
			// Analyze; the selection also never named a case, so quirk 15
			// reports it.
			source: "selectCase x\nprobe offset\nendSelect\n",
			want: []Finding{
				{2, Error, outsideCaseMessage, CheckCaseStructure},
				{1, Error, selectNoCaseMessage, CheckCaseStructure},
				{2, Error, commandNotExpressionMessage, CheckMalformedValue},
			},
		},
		{
			name:   "an elseif line is quirk 3's error",
			source: "if a then\nelseif b then\nendif\n",
			want:   []Finding{{2, Error, elseifMessage, CheckElseifLine}},
		},
		{
			name:   "an elseif spelling is matched as the line's first word only",
			source: "elseify = 1\n",
		},
		{
			name:   "a case after caseElse is quirk 11's error",
			source: "selectCase x\ncase 1\n    a = 1\ncaseElse\n    a = 2\ncase 2\n    a = 3\nendSelect\n",
			want:   []Finding{{6, Error, caseAfterCaseElseMessage, CheckCaseStructure}},
		},
		{
			name: "a second caseElse is quirk 11's error too",
			// The selection never named a case either, so quirk 15 reports it.
			source: "selectCase x\ncaseElse\ncaseElse\nendSelect\n",
			want: []Finding{
				{3, Error, caseAfterCaseElseMessage, CheckCaseStructure},
				{1, Error, selectNoCaseMessage, CheckCaseStructure},
			},
		},
		{
			name:   "caseElse trailing text is quirk 14's error",
			source: "selectCase x\ncase 1\n    a = 1\ncaseElse extra\nendSelect\n",
			want:   []Finding{{4, Error, caseElseTrailingTextMessage, CheckCaseStructure}},
		},
		{
			name:   "a case with no match list is quirk 14's error",
			source: "selectCase x\ncase\n    a = 1\nendSelect\n",
			want:   []Finding{{2, Error, caseNoMatchMessage, CheckCaseStructure}},
		},
		{
			name:   "a selection with no case is quirk 15's error",
			source: "selectCase x\ncaseElse\n    a = 1\nendSelect\n",
			want:   []Finding{{1, Error, selectNoCaseMessage, CheckCaseStructure}},
		},
		{
			name: "an empty closed selection is quirk 15's error too",
			// The selection closed with its own endSelect and never named a
			// branch, so nothing inside it can run.
			source: "selectCase x\nendSelect\n",
			want:   []Finding{{1, Error, selectNoCaseMessage, CheckCaseStructure}},
		},
		{
			name:   "an unclosed selection stays with the missing-terminator error",
			source: "selectCase x\n",
		},
		{
			name: "a statement outside a case branch is quirk 16's error",
			// The second selection never named a case, so quirk 15 reports it
			// too; the findings keep the walk's order here and sort by line in
			// Analyze.
			source: "selectCase x\ncase 1\n    a = 1\nendSelect\nb = 2\nselectCase y\nb = 3\nendSelect\n",
			want: []Finding{
				{7, Error, outsideCaseMessage, CheckCaseStructure},
				{6, Error, selectNoCaseMessage, CheckCaseStructure},
			},
		},
		{
			name: "a nested block under a selection is quirk 16's error as well",
			// The endif at line 3 closes the if it belongs to; only the
			// selection's missing case and the misplaced if report.
			source: "selectCase x\nif a then\nendif\nendSelect\n",
			want: []Finding{
				{2, Error, outsideCaseMessage, CheckCaseStructure},
				{1, Error, selectNoCaseMessage, CheckCaseStructure},
			},
		},
		{
			name:   "a stray endif is quirk 17's error",
			source: "if a then\nendif\nendif\n",
			want:   []Finding{{3, Error, "This endif closes no open block. Remove it or add the block it should close.", CheckStrayCloser}},
		},
		{
			name:   "a stray until is quirk 17's error",
			source: "until a\n",
			want:   []Finding{{1, Error, "This until closes no open block. Remove it or add the block it should close.", CheckStrayCloser}},
		},
		{
			name: "a wrong-kind closer is quirk 17's error, named from the tree",
			// The flow pass's pairings are reported first, the walk's findings
			// after; Analyze sorts both into line order.
			source: "if a then\nfor b = 1 to 2\nendif\nnext b\n",
			want: []Finding{
				{3, Error, "This endif closes the for block opened at line 2. Close each block with its own closing keyword.", CheckStrayCloser},
				{4, Error, "This next closes no open for loop. Remove it or add the loop it should close.", CheckNextWithoutFor},
			},
		},
		{
			// The crossed-closer shapes ticket 10's port left unpinned: a
			// selection closed by another block's closer, and the mirror.
			// The pairing names both sides from the tree, so the findings
			// cannot be lost silently.
			name:   "a selection closed by the wrong block's closer is quirk 17's error",
			source: "selectCase x\ncase 1\na = 1\nendif\n",
			want:   []Finding{{4, Error, "This endif closes the selectCase block opened at line 1. Close each block with its own closing keyword.", CheckStrayCloser}},
		},
		{
			name:   "an if closed by endSelect is the mirror error",
			source: "if a then\na = 1\nendSelect\n",
			want:   []Finding{{3, Error, "This endSelect closes the if block opened at line 1. Close each block with its own closing keyword.", CheckStrayCloser}},
		},
		{
			name:   "a second else is quirk 17's error",
			source: "if a then\nelse\nelse\nendif\n",
			want:   []Finding{{3, Error, "The if at line 1 already has an else. Remove the second else.", CheckStrayCloser}},
		},
		{
			name:   "an else with no open if is quirk 17's error",
			source: "else\n",
			want:   []Finding{{1, Error, noOpenIfMessage, CheckStrayCloser}},
		},
		{
			name:   "an else inside a for block is quirk 17's error",
			source: "for i = 1 to 2\nelse\nnext i\n",
			want:   []Finding{{2, Error, noOpenIfMessage, CheckStrayCloser}},
		},
		{
			name:   "a stray case is quirk 17's error",
			source: "case 1\n",
			want:   []Finding{{1, Error, "This case has no open selectCase. Remove it or add the selectCase it belongs to.", CheckStrayCloser}},
		},
		{
			// Quirk 10: a next with no open for, bare or with a tail, is
			// reported; a name that only starts with next is not a closer,
			// and a well-formed next closer pairs its loop quietly.
			name:   "next closers outside a loop are quirk 10's error",
			source: "next\nnext i\nnextstep=0\nfor i = 1 to 2\nnextbin\nnext i\n",
			want:   []Finding{{1, Error, strayNextMessage, CheckNextWithoutFor}, {2, Error, strayNextMessage, CheckNextWithoutFor}},
		},
		{
			name:   "a stray caseElse outside a selection is quirk 17's error",
			source: "caseElse\n",
			want:   []Finding{{1, Error, "This caseElse has no open selectCase. Remove it or add the selectCase it belongs to.", CheckStrayCloser}},
		},
		{
			name:   "a stray endSelect is quirk 17's error",
			source: "endSelect\n",
			want:   []Finding{{1, Error, "This endSelect closes no open block. Remove it or add the block it should close.", CheckStrayCloser}},
		},
		{
			// A closing word followed by = with no block of its own kind open
			// is an assignment, not a stray closer (SRC-CLS-15): the reading
			// quirk 17 judges belongs to the block, not the word.
			name:   "closing words assigned at the top level are names, not stray closers",
			source: "until = 3\ncase = 1\ncaseElse = 1\nelse = 1\nendif = 1\nthen = 1\nendSelect = 1\nx = until + case\n",
		},
		{
			name:   "a closing word assigned inside a block of another kind is a name",
			source: "if a then\nuntil = 3\ncase = 1\nendif\nfor i = 1 to 2\nelse = 1\nendSelect = 2\nnext i\n",
		},
		{
			// Inside a block of its own kind the word keeps its closer
			// reading, so the shape still pairs and its findings still come
			// from the statement it closes.
			// The pairing is sound; the closer's = 3 condition is not one
			// expression, so quirk 67 reports it (ticket 65).
			name:   "an until assigned inside its repeat still closes it",
			source: "repeat\nx = 1\nuntil = 3\ny = 2\n",
			want:   []Finding{{3, Error, "The condition of this until line, = 3, is not one expression. Write the condition as one expression, such as count > 0. Inside a repeat this line closes the loop; to assign a value, use a name other than until.", CheckMalformedCondition}},
		},
		{
			name: "a crossed until assigned under an if inside a repeat is quirk 17's error",
			// Quirk 67 also reads the crossed closer's condition, as it does
			// for a crossed until a a.
			source: "repeat\nif a then\nuntil = 3\n",
			want: []Finding{
				{3, Error, "This until closes the if block opened at line 2. Close each block with its own closing keyword.", CheckStrayCloser},
				{3, Error, "The condition of this until line, = 3, is not one expression. Write the condition as one expression, such as count > 0. Inside a repeat this line closes the loop; to assign a value, use a name other than until.", CheckMalformedCondition},
			},
		},
		{
			name:   "a goto without a destination is quirk 21's warning",
			source: "goto\n",
			want:   []Finding{{1, Warning, gotoTargetMessage, CheckMalformedGoto}},
		},
		{
			name:   "a goto with more than one destination token is quirk 21's warning",
			source: "goto a b\n",
			want:   []Finding{{1, Warning, gotoTargetMessage, CheckMalformedGoto}},
		},
		{
			name:   "a goto with one destination stays quiet",
			source: "goto done\ndone:\n",
		},
		{
			name:   "a reversed to range is quirk 12's error",
			source: "selectCase x\ncase 6 to 3\n    a = 1\nendSelect\n",
			want:   []Finding{{2, Error, "This case range 6 to 3 runs from the higher value to the lower one; ranges are written from lower to higher. Swap the two values.", CheckReversedCaseRange}},
		},
		{
			name:   "a well-ordered range stays quiet",
			source: "selectCase x\ncase 3 to 6\n    a = 1\nendSelect\n",
		},
		{
			name:   "a range with a non-literal end stays quiet",
			source: "selectCase x\ncase low to 3\n    a = 1\nendSelect\n",
		},
		{
			name:   "a duplicate literal case value is quirk 13's warning",
			source: "selectCase x\ncase 1, 2\n    a = 1\ncase 2, 3\n    a = 2\nendSelect\n",
			want:   []Finding{{4, Warning, "The case value 2 is already matched by an earlier case in this selection, and only the first match runs. Remove the duplicate.", CheckDuplicateCaseValue}},
		},
		{
			name:   "duplicate case values report once per case line",
			source: "selectCase x\ncase 1\n    a = 1\ncase 1, 1\n    a = 2\nendSelect\n",
			want:   []Finding{{4, Warning, "The case value 1 is already matched by an earlier case in this selection, and only the first match runs. Remove the duplicate.", CheckDuplicateCaseValue}},
		},
		{
			name:   "the same literal in a nested selection is not a duplicate",
			source: "selectCase x\ncase 1\n    selectCase y\n    case 1\n        a = 1\n    endSelect\nendSelect\n",
		},
		{
			name:   "distinct string values stay quiet and case matters",
			source: "selectCase x\ncase \"a\"\n    a = 1\ncase \"A\"\n    a = 2\nendSelect\n",
		},
		{
			name:   "is-comparisons and names are not literal values",
			source: "selectCase x\ncase is > 5\n    a = 1\ncase is > 5\n    a = 2\nendSelect\n",
		},
		{
			name:   "well-formed structures stay quiet",
			source: "selectCase x\ncase 1\n    a = 1\ncaseElse\n    a = 2\nendSelect\nif a then\nelse\nendif\nrepeat\nuntil a\nfor i = 1 to 2\nnext i\n",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			parsed := parseSource(t, test.source)
			checkFindings(t, quirkFindings(parsed, newFlow(parsed)), test.want)
		})
	}
}

// Quirk 37 yields the line to the group checks: a slot failure on an
// unbalanced line is that group shape or arrives with it, so the line
// keeps the unbalanced error by default and quirk 30's surplus-closer
// warning behind --extra-warnings, and the value-slot finding adds
// nothing there. A balanced broken value is quirk 37's alone.
func TestValueSlotFindingYieldsToTheGroupChecks(t *testing.T) {
	findings, _ := Analyze("total = (if ready = then 2.\n", Options{})
	checkFindings(t, findings, []Finding{{1, Error, unbalancedParenthesesMessage, CheckUnbalancedGroup}})

	findings, _ = Analyze("total = if ready = then 2)\n", Options{})
	checkFindings(t, findings, nil)

	findings, _ = Analyze("total = if ready = then 2)\n", Options{ExtraWarnings: true})
	checkFindings(t, findings, []Finding{{1, Warning, surplusCloserMessage, CheckSurplusCloser}})
}

// A to or step glued to a number, a quote, a bracket or a sign is the keyword
// the header writes, so the split lands on it. Glued to a letter it is part of
// a name, and one inside an index name, brackets or quoted text is no keyword.
func TestForHeaderSplitOnAGluedKeyword(t *testing.T) {
	for header, warns := range map[string]bool{
		"i=1to5step2":           false,
		"i = 1to 5":             false,
		"i = 1 to5":             false,
		"i = 1 to 5step2":       false,
		"i = 1 to 5 step2":      false,
		"i=1TO5STEP2":           false,
		"i=1.5to2.5step.5":      false,
		"i=1e5to2e5":            false,
		"i=1e-5to1e-3":          false,
		"i=-1to5":               false,
		"i=-1 to5step-1":        false,
		"i=(1)to5step(2)":       false,
		"i=a[1]to5":             false,
		"i=\"a\"to5":            false,
		"i=n to5":               false,
		"i=n+1to5":              false,
		"i=(1to5":               false,
		"i=(1 to5":              false,
		"i=1to(5step2":          false,
		"i=1to5 to 6step2":      false,
		"i==1to5":               false,
		"i=1)to5":               false,
		"i=1to5)":               false,
		"i = and to5":           false,
		"i=1ton":                true,
		"i=nto5":                true,
		"i=a1to5":               true,
		"i=1ato5":               true,
		"i=1to5stepSize":        true,
		"i=1to a5step2":         true,
		"i=1to maxSteps":        true,
		"i=1 to step2":          true,
		"i=to5 to 8":            true,
		"i=a+to5 to 8":          true,
		"i=a[1to5] to 8":        true,
		"i=\"1to5\" to 8":       true,
		"i=auto to 5":           true,
		"to5 = 1 to 3":          true,
		"total = 1to3":          true,
		"i=1 to limits[1step2]": true,
		"i=1 to (step2":         true,
		"i=(1ton":               true,
		"i==nto5":               true,
		"i=x and to5 to 8":      true,
		"i=not to5 to 8":        true,
		"i=x.to5 to 8":          true,
		"i=a[1to5]to8":          true,
		"i=a[1to5] to 8 x":      true,
		"i=(a[1to5] to 8":       true,
		"1to5":                  true,
	} {
		t.Run(header, func(t *testing.T) {
			findings, _ := Analyze("for "+header+"\nnext i\n", Options{})
			warned := slices.ContainsFunc(findings, func(f Finding) bool { return f.Check == CheckForHeaderSplit })
			if warned != warns {
				t.Errorf("findings = %v, want the split warning: %v", findings, warns)
			}
		})
	}
}

// Quirk 5, a default warning: the for header is split at the first to and
// the first step anywhere in the line, case folded, so a to or step inside a
// name or quoted text shifts the split. The warning fires whenever either cut
// is not the keyword the header writes; a header the strict reading rejects
// keeps quirk 20's silence, and a broken closer never draws it.
func TestForHeaderSplitWarning(t *testing.T) {
	const split = "This for header's split at the first to and the first step anywhere in the line lands inside a name or quoted text, so the loop does not get the index, start, end and step as written. Rename the name or text that holds the keyword's spelling."
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{
			name:   "a to at the start of the index name fires",
			source: "for tool = 2 to 8\nnext tool\n",
			want:   []Finding{{1, Warning, split, CheckForHeaderSplit}},
		},
		{
			name:   "a to later in the index name fires",
			source: "for stop = 1 to 5\nnext stop\n",
			want:   []Finding{{1, Warning, split, CheckForHeaderSplit}},
		},
		{
			name:   "a to inside the start name fires",
			source: "for i = auto to 5\nnext i\n",
			want:   []Finding{{1, Warning, split, CheckForHeaderSplit}},
		},
		{
			name:   "an index named to fires",
			source: "for to = 1 to 5\nnext to\n",
			want:   []Finding{{1, Warning, split, CheckForHeaderSplit}},
		},
		{
			// The whole-header step search: the end is cut to max and the
			// step to s, both readable, so the old split-failure gate missed it.
			name:   "a step inside the end name fires",
			source: "for i = 1 to maxSteps\nnext i\n",
			want:   []Finding{{1, Warning, split, CheckForHeaderSplit}},
		},
		{
			name:   "a step at the start of the end name fires",
			source: "for i = 1 to stepCount\nnext i\n",
			want:   []Finding{{1, Warning, split, CheckForHeaderSplit}},
		},
		{
			// A step before the keyword to: the old search began after to.
			name:   "a step inside the index name fires",
			source: "for stepLimit = 1 to 5\nnext stepLimit\n",
			want:   []Finding{{1, Warning, split, CheckForHeaderSplit}},
		},
		{
			name:   "a whole-word step inside an index bracket fires",
			source: "for i = 1 to limits[step]\nnext i\n",
			want:   []Finding{{1, Warning, split, CheckForHeaderSplit}},
		},
		{
			name:   "a quoted to inside the start value fires",
			source: "for i = \"to\" to 5\nnext i\n",
			want:   []Finding{{1, Warning, split, CheckForHeaderSplit}},
		},
		{
			name:   "a degraded header in a loop that never closed still fires",
			source: "for tool = 2 to 8\ncount = tool + 1\n",
			want:   []Finding{{1, Error, "Missing next for this for block.", CheckUnclosedBlock}, {1, Warning, split, CheckForHeaderSplit}},
		},
		{
			name:   "uppercase keywords where the header writes them stay quiet",
			source: "for bin = 1 TO 5 STEP 2\nnext bin\n",
		},
		{
			name:   "a to-led name after the keyword to stays quiet",
			source: "for bin = 1 to total\nnext bin\n",
		},
		{
			name:   "a step-led name after the keyword step stays quiet",
			source: "for bin = 1 to 5 step stepSize\nnext bin\n",
		},
		{
			// Quirk 20's silence is retired: the header verdict speaks.
			name:   "a header the strict reading also rejects draws the header verdict",
			source: "for bin = low to 8 junk\nnext bin\n",
			want:   []Finding{{1, Error, "The end value of this for header, 8 junk, is not one expression. Write the header as for index = start to end, with an optional step increment.", CheckMalformedForHeader}},
		},
		{
			name:   "a blank start value draws the header verdict",
			source: "for bin = to 3\nnext bin\n",
			want:   []Finding{{1, Error, "This for header has no start value. Write the header as for index = start to end, with an optional step increment.", CheckMalformedForHeader}},
		},
		{
			name:   "a clean header in a loop that never closed draws only the missing closer",
			source: "for bin = 1 to 3\ntotal = total + bin\n",
			want:   []Finding{{1, Error, "Missing next for this for block.", CheckUnclosedBlock}},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			findings, _ := Analyze(test.source, Options{})
			checkFindings(t, findings, test.want)
		})
	}
}

// The extra-warning quirks: quirks 8 and 25, each behind
// --extra-warnings because the shape can fire on a correct script.
func TestExtraQuirkFindings(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{
			name:   "a target starting with a keyword's spelling is quirk 8's warning",
			source: "nextRun = 1\n",
			want:   []Finding{{1, Warning, "The name nextRun starts with the spelling of the keyword next. Rename it if the overlap was not intended.", CheckKeywordPrefixName}},
		},
		{
			name:   "an indexed target is judged by its base name",
			source: "gotoLike[1] = 1\n",
			want:   []Finding{{1, Warning, "The name gotoLike starts with the spelling of the keyword goto. Rename it if the overlap was not intended.", CheckKeywordPrefixName}},
		},
		{
			name:   "a name that overlaps two keywords reports the longer one",
			source: "caseElseThing = 1\n",
			want:   []Finding{{1, Warning, "The name caseElseThing starts with the spelling of the keyword caseElse. Rename it if the overlap was not intended.", CheckKeywordPrefixName}},
		},
		{
			name:   "a name that only contains a keyword stays quiet",
			source: "toolbox = 1\noutput = 2\n",
		},
		{
			name:   "a digit-led target is not quirk 8's shape",
			source: "2offset = 1\n",
		},
		{
			name:   "a statement keyword followed by = is quirk 25's statement warning",
			source: "goto = 1\n",
			want:   []Finding{{1, Warning, "This line is read as the goto statement, not an assignment to a name. Use a name that is not spelled like a keyword.", CheckKeywordAsName}},
		},
		{
			// Outside its own block a closing word followed by = is an
			// assignment, so the warning names the block where the same
			// line would turn into the keyword.
			name:   "case assigned at the top level is quirk 25's name warning",
			source: "case = 1\n",
			want:   []Finding{{1, Warning, "The name case is spelled like the keyword case; inside an open selectCase block this line would be read as that keyword, not an assignment. Use a name that is not spelled like a keyword.", CheckKeywordAsName}},
		},
		{
			name:   "until assigned inside an if is quirk 25's name warning",
			source: "if a > 1 then\nuntil = 3\nendif\n",
			want:   []Finding{{2, Warning, "The name until is spelled like the keyword until; inside an open repeat block this line would be read as that keyword, not an assignment. Use a name that is not spelled like a keyword.", CheckKeywordAsName}},
		},
		{
			name:   "the name warning keeps the spelling as written",
			source: "EndSelect = 1\n",
			want:   []Finding{{1, Warning, "The name EndSelect is spelled like the keyword endSelect; inside an open selectCase block this line would be read as that keyword, not an assignment. Use a name that is not spelled like a keyword.", CheckKeywordAsName}},
		},
		{
			// The if family is read only in lower case, so ENDIF and Else
			// are never the keyword, inside an if or out (quirk 68): the
			// keyword-as-name warning claims nothing, and the softer
			// keyword-prefix warning names the overlap.
			name:   "a miscased if-family name is never read as the keyword",
			source: "ENDIF = 1\nif a then\nElse = 2\nendif\n",
			want: []Finding{
				{1, Warning, "The name ENDIF starts with the spelling of the keyword endif. Rename it if the overlap was not intended.", CheckKeywordPrefixName},
				{3, Warning, "The name Else starts with the spelling of the keyword else. Rename it if the overlap was not intended.", CheckKeywordPrefixName},
			},
		},
		{
			name:   "a closing word with an empty value is still a name",
			source: "endSelect =\n",
			want:   []Finding{{1, Warning, "The name endSelect is spelled like the keyword endSelect; inside an open selectCase block this line would be read as that keyword, not an assignment. Use a name that is not spelled like a keyword.", CheckKeywordAsName}},
		},
		{
			name:   "until followed by = inside its repeat is quirk 25's statement warning",
			source: "repeat\nx = 1\nuntil = 3\n",
			want:   []Finding{{3, Warning, "This line is read as the until statement, not an assignment to a name. Use a name that is not spelled like a keyword.", CheckKeywordAsName}},
		},
		{
			name:   "then followed by = is not a statement word and stays quiet",
			source: "then = 1\n",
		},
		{
			name:   "a keyword without = stays quiet",
			source: "case 1, 2\n",
		},
		{
			// Quirk 8's shape: the name starts with the keyword's spelling,
			// and the name is legal, so only the coincidence is flagged.
			name:   "a keyword-prefixed name is quirk 8's warning",
			source: "nextstep = 0\n",
			want:   []Finding{{1, Warning, "The name nextstep starts with the spelling of the keyword next. Rename it if the overlap was not intended.", CheckKeywordPrefixName}},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			checkFindings(t, extraQuirkFindings(parseSource(t, test.source)), test.want)
		})
	}
}

// Quirk 30: a closing parenthesis or bracket that closes nothing, behind
// --extra-warnings.
func TestSurplusCloserWarning(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{
			name:   "a surplus parenthesis is quirk 30's warning",
			source: "total = count + 3)\n",
			want:   []Finding{{1, Warning, surplusCloserMessage, CheckSurplusCloser}},
		},
		{
			name:   "a surplus bracket is quirk 30's warning",
			source: "total = count + 3]\n",
			want:   []Finding{{1, Warning, surplusCloserMessage, CheckSurplusCloser}},
		},
		{
			name:   "an unclosed group stays with the unbalanced error",
			source: "total = (count + 2 * 3\n",
		},
		{
			// The audit's anti-example shape: the scan's surplus-closer gate
			// must read both group counters, or an unclosed `[` — unclosed
			// parentheses 0, unclosed brackets 1 — draws a warning about a
			// closer the line does not contain.
			name:   "an unclosed bracket stays with the unbalanced error",
			source: "total = count + PX[2\n",
		},
		{
			name:   "balanced lines stay quiet",
			source: "total = (count + 3)\nx = a[1]\n",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			parsed := parseSource(t, test.source)
			checkFindings(t, extraExpressionFindings(parsed), test.want)
		})
	}
}

// Coverage for the branch arm the tables above do not reach: a caseElse
// line whose written casing the tail check must respect. The block-form
// names the messages speak live in the syntax package's own table.
func TestQuirkMessageNameHelpers(t *testing.T) {
	parsed := parseSource(t, "selectCase x\nCASEELSE extra\nendSelect\n")
	findings := quirkFindings(parsed, newFlow(parsed))
	found := false
	for _, f := range findings {
		if f.Message == caseElseTrailingTextMessage {
			found = true
		}
	}
	if !found {
		t.Fatalf("the uppercase caseElse tail is not reported: %v", findings)
	}
}
