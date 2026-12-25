package lint

import (
	"slices"
	"testing"
)

// The for header is a typed node: the reference's split at the first to
// and the first step anywhere in the header, the start field cut at its
// first =, and each field parsed as one expression. A header whose split
// leaves a field that is not one expression draws the header verdict; each
// case pins one header line's full findings, -x on.
func TestForHeaderVerdict(t *testing.T) {
	const form = " Write the header as for index = start to end, with an optional step increment."
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{"trailing text after the end", "for i = 1 to 5 x\nnext i\n",
			[]Finding{{1, Error, "The end value of this for header, 5 x, is not one expression." + form, CheckMalformedForHeader}}},
		{"a second step", "for i = 1 to 5 step 1 step 2\nnext i\n",
			[]Finding{{1, Error, "The step value of this for header, 1 step 2, is not one expression." + form, CheckMalformedForHeader}}},
		{"a doubled = before the start", "for i == 1 to 5\nnext i\n",
			[]Finding{{1, Error, "The start value of this for header, = 1, is not one expression." + form, CheckMalformedForHeader}}},
		{"a blank start value", "for i = to 5\nnext i\n",
			[]Finding{{1, Error, "This for header has no start value." + form, CheckMalformedForHeader}}},
		{"a blank end value", "for i = 1 to\nnext i\n",
			[]Finding{{1, Error, "This for header has no end value." + form, CheckMalformedForHeader}}},
		// The start field runs up to the first to, so the step lands in it.
		{"a step written before to lands in the start field", "for i = 1 step 2 to 5\nnext i\n",
			[]Finding{{1, Error, "The start value of this for header, 1 step 2, is not one expression." + form, CheckMalformedForHeader}}},
		{"a blank step value", "for i = 1 to 5 step\nnext i\n",
			[]Finding{{1, Error, "This for header has no step value." + form, CheckMalformedForHeader}}},
		{"no to", "for i = 1\nnext i\n",
			[]Finding{{1, Error, "This for header has no to, so it has no end value." + form, CheckMalformedForHeader}}},
		{"no index and =", "for x to 5\nnext x\n",
			[]Finding{{1, Error, "This for header does not start with an index name and =." + form, CheckMalformedForHeader}}},
		{"an index that is not a name", "for 3 = 1 to 5\nnext i\n",
			[]Finding{{1, Error, "This for header does not start with an index name and =." + form, CheckMalformedForHeader}}},
		{"a sound header", "for i = (1) to 5 step -1\nnext i\n", nil},
		{"text after a glued range", "for i=1to5 x\nnext i\n",
			[]Finding{{1, Error, "The end value of this for header, 5 x, is not one expression." + form, CheckMalformedForHeader}}},
		{"a glued to after a doubled =", "for i==1to5\nnext i\n",
			[]Finding{{1, Error, "The start value of this for header, =1, is not one expression." + form, CheckMalformedForHeader}}},
		{"a second to between a glued to and a glued step", "for i=1to5 to 6step2\nnext i\n",
			[]Finding{{1, Error, "The end value of this for header, 5 to 6, is not one expression." + form, CheckMalformedForHeader}}},
		{"an unclosed group before a glued to", "for i=(1to5\nnext i\n",
			[]Finding{{1, Error, unbalancedParenthesesMessage, CheckUnbalancedGroup}}},
		{"an unclosed group before a glued step", "for i=1to(5step2\nnext i\n",
			[]Finding{{1, Error, unbalancedParenthesesMessage, CheckUnbalancedGroup}}},
		{"a glued to with a blank end value", "for i=1to\nnext i\n",
			[]Finding{{1, Error, "This for header has no end value." + form, CheckMalformedForHeader}}},
		{"a glued step with a blank step value", "for i=1 to 5step\nnext i\n",
			[]Finding{{1, Error, "This for header has no step value." + form, CheckMalformedForHeader}}},
		// A split that lands inside a name or quoted text is quirk 5's,
		// whether or not the header reads strictly as written: its fields
		// are not the ones written.
		{"a shifted split with trailing text is quirk 5's", "for tool = 2 to 8 x\nnext tool\n",
			[]Finding{{1, Warning, forHeaderSplitMessage, CheckForHeaderSplit}}},
		{"a shifted split with no to keyword is quirk 5's", "for total = 1\nnext total\n",
			[]Finding{{1, Warning, forHeaderSplitMessage, CheckForHeaderSplit}}},
		{"a to inside quoted text with trailing text is quirk 5's", "for i = \"to\" to 5 x\nnext i\n",
			[]Finding{{1, Warning, forHeaderSplitMessage, CheckForHeaderSplit}}},
		{"a quoted step after the keyword step is not a shift", "for i = 1 to 5 step \"step\" step 2\nnext i\n",
			[]Finding{{1, Error, "The step value of this for header, \"step\" step 2, is not one expression." + form, CheckMalformedForHeader}}},
		// The verdict yields to the findings that already speak for the
		// header's text.
		{"an unclosed group keeps the unbalanced error", "for i = (1 to 5\nnext i\n",
			[]Finding{{1, Error, unbalancedParenthesesMessage, CheckUnbalancedGroup}}},
		{"a lone surplus closer keeps quirk 30", "for i = ) to 3\nnext i\n",
			[]Finding{{1, Warning, surplusCloserMessage, CheckSurplusCloser}}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			findings, _ := Analyze(test.source, Options{ExtraWarnings: true})
			checkFindings(t, findings, test.want)
		})
	}
}

// A sound header's checks read the node's field trees, and the findings
// stay those the masked line scan produced: each case pins one header
// line's full findings, -x on.
func TestForHeaderTreesKeepFindings(t *testing.T) {
	const (
		stringIndex  = "The index is a string literal, not a number; this access reports an internal evaluation error. Use the number without quotes."
		fractional15 = "The index is the fractional number 1.5; use an integer literal or a parameter with an integer value for the index."
		twinReady    = "Ready defines a separate parameter from ready; PCM names are case-sensitive."
		unknownFoo   = "foo is not a PCM function name. Call a function from the documented catalog, spelled exactly as documented."
		miscasedAbs  = "Abs is not a PCM function name, and PCM names are case-sensitive. Write the function as abs."
	)
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{"string index in the start", "for i = a[\"x\"] to 5\nnext i\n", []Finding{{1, Error, stringIndex, CheckStringIndex}}},
		{"string index in the step", "for i = 1 to 5 step a[\"x\"]\nnext i\n", []Finding{{1, Error, stringIndex, CheckStringIndex}}},
		{"fractional index in the end", "for i = 1 to a[1.5]\nnext i\n", []Finding{{1, Warning, fractional15, CheckFractionalIndex}}},
		{"comparison mixed with + in the end", "for i = 1 to a < b + 1\nnext i\n", []Finding{truthGroupingAt(1, "+", "<")}},
		{"and and or share a group in the start", "for i = (a or b and c) to 5\nnext i\n", []Finding{{1, Warning, andOrGroupingMessage, CheckMixedAndOr}}},
		{"chained power in the end", "for i = 1 to 2**3**2\nnext i\n", []Finding{{1, Warning, powerGroupingMessage, CheckChainedPower}}},
		{"case twin in the end", "ready = 1\nfor i = 1 to Ready\nnext i\n", []Finding{{2, Warning, twinReady, CheckCaseTwinName}}},
		{"case twin of the index", "Ready = 1\nfor ready = 1 to 5\nnext ready\n",
			[]Finding{{2, Warning, "ready defines a separate parameter from Ready; PCM names are case-sensitive.", CheckCaseTwinName}}},
		{"unknown call in the end", "for i = 1 to foo(2)\nnext i\n", []Finding{{1, Error, unknownFoo, CheckUnknownFunction}}},
		{"miscased call in the step", "for i = 1 to 5 step Abs(2)\nnext i\n", []Finding{{1, Error, miscasedAbs, CheckMiscasedFunction}}},
		{"step zero", "for i = 1 to 5 step 0\nnext i\n", []Finding{{1, Warning, stepZeroMessage, CheckZeroStep}}},
		{"a clean header", "for i = -1 to a + 1 step (2 * b)\nnext i\n", nil},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			findings, _ := Analyze(test.source, Options{ExtraWarnings: true})
			checkFindings(t, findings, test.want)
		})
	}
}

// A header quirk 5 flags does not get the fields it writes, so quirk 5
// speaks for it alone: the header's own checks yield, whichever field the
// shape sits in. Each case pins the header line's full findings, -x on.
func TestForHeaderShiftYields(t *testing.T) {
	shifted := []Finding{{1, Warning, forHeaderSplitMessage, CheckForHeaderSplit}}
	tests := []struct {
		name   string
		source string
	}{
		{"string index", "for tool = a[\"x\"] to 8\nnext tool\n"},
		{"fractional index", "for i = a[1.5] to maxSteps\nnext i\n"},
		{"comparison mixed with +", "for i = 1 to maxSteps < b + 1\nnext i\n"},
		{"and and or", "for stop = (a or b and c) to 5\nnext stop\n"},
		{"unknown call", "for i = foo(1) to maxSteps\nnext i\n"},
		{"step zero", "for stepLimit = 1 to 5 step 0\nnext stepLimit\n"},
		{"merged operator characters", "for i = 2*-1 to maxSteps\nnext i\n"},
		{"decimal comma", "for i = 1,5 to maxSteps\nnext i\n"},
		{"quoted bracket", "for i = f(\"a)\") to maxSteps\nnext i\n"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			findings, _ := Analyze(test.source, Options{ExtraWarnings: true})
			checkFindings(t, findings, shifted)
		})
	}
}

// A header with a glued to or step and a fault of its own draws the findings
// and notes of the same header written with spaces, whatever closes the loop.
func TestFaultyGluedForHeaderReadsLikeTheSpacedOne(t *testing.T) {
	type place struct {
		line  int
		check Check
	}
	read := func(header, closer string) (places []place, notes []string) {
		findings, notes := Analyze("for "+header+"\n    x = i\n"+closer+"\n", Options{ExtraWarnings: true, ExternalParams: true})
		for _, finding := range findings {
			places = append(places, place{finding.Line, finding.Check})
		}
		return places, notes
	}
	for glued, spaced := range map[string]string{
		"i=(1to5":          "i = (1 to 5",
		"i=1to(5step2":     "i = 1 to (5 step 2",
		"i=1to5 to 6step2": "i = 1 to 5 to 6 step 2",
		"i==1to5":          "i == 1 to 5",
	} {
		for _, closer := range []string{"next i", "next j", "x = 2"} {
			t.Run(glued+"/"+closer, func(t *testing.T) {
				got, gotNotes := read(glued, closer)
				want, wantNotes := read(spaced, closer)
				if len(want) == 0 || !slices.Equal(got, want) || !slices.Equal(gotNotes, wantNotes) {
					t.Errorf("got %v %q, want %v %q", got, gotNotes, want, wantNotes)
				}
			})
		}
	}
}
