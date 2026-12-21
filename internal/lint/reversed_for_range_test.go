package lint

import "testing"

// reversedForRangeAt spells quirk 86's default-step message out in full,
// so the table pins the wording the guide documents.
func reversedForRangeAt(line int, start, end string) Finding {
	return Finding{line, Warning, "This for range " + start + " to " + end + " starts above its end and has no step, so the index counts up and the loop body never runs. Swap the start and end values, or count down with a negative step.", CheckReversedForRange}
}

// reversedForStepAt spells quirk 86's message for a written positive step,
// which names the defect without the unverified outcome.
func reversedForStepAt(line int, start, end, step string) Finding {
	return Finding{line, Warning, "This for range " + start + " to " + end + " starts above its end, and its step " + step + " counts up, so the loop body never runs. Swap the start and end values, or count down with a negative step.", CheckReversedForRange}
}

// TestReversedForRangeFindings runs the whole default analysis, so each
// case pins the header's complete output, including the quirks that share
// it.
func TestReversedForRangeFindings(t *testing.T) {
	stepZero := Finding{1, Warning, "step 0 adds nothing to the index. Use a nonzero step.", CheckZeroStep}
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		// A plain start above a plain end, counting up, runs no pass.
		{"the default step", "for i = 5 to 1\nnext i", []Finding{reversedForRangeAt(1, "5", "1")}},
		{"a plain positive step", "for i = 10 to 2 step 2\nnext i", []Finding{reversedForStepAt(1, "10", "2", "2")}},
		{"a fractional positive step", "for i = 3 to 1 step 0.5\nnext i", []Finding{reversedForStepAt(1, "3", "1", "0.5")}},
		{"a fractional start", "for i = 2.5 to 1\nnext i", []Finding{reversedForRangeAt(1, "2.5", "1")}},
		{"the fields as written", "for i = 05 to 1.0\nnext i", []Finding{reversedForRangeAt(1, "05", "1.0")}},
		{"tight spacing", "for i=5 to 1\nnext i", []Finding{reversedForRangeAt(1, "5", "1")}},
		{"folded keywords", "FOR i = 5 TO 1 STEP 1\nnext i", []Finding{reversedForStepAt(1, "5", "1", "1")}},
		{"a negated end", "for i = 1 to -1\nnext i", []Finding{reversedForRangeAt(1, "1", "-1")}},
		{"both negated", "for i = -1 to -5\nnext i", []Finding{reversedForRangeAt(1, "-1", "-5")}},
		{"inside a block", "if ready then\nfor i = 3 to 0\nnext i\nendif", []Finding{reversedForRangeAt(2, "3", "0")}},
		{"a loop with no next keeps both", "for i = 5 to 1", []Finding{
			{1, Error, "Missing next for this for block.", CheckUnclosedBlock},
			reversedForRangeAt(1, "5", "1")}},
		// A range that runs, or one the shape cannot judge, is silent.
		{"a negative step counts down", "for i = 5 to 1 step -1\nnext i", nil},
		{"a forward range", "for i = 1 to 5\nnext i", nil},
		{"an equal start and end run one pass", "for i = 3 to 3\nnext i", nil},
		{"equal by value", "for i = 1.0 to 1\nnext i", nil},
		{"a name end", "for i = 5 to limit\nnext i", nil},
		{"a name start", "for i = first to 1\nnext i", nil},
		{"a name step", "for i = 5 to 1 step stride\nnext i", nil},
		{"a computed end", "for i = 5 to 1 + 0\nnext i", nil},
		{"a grouped start", "for i = (5) to 1\nnext i", nil},
		{"a doubly negated end", "for i = 5 to --1\nnext i", []Finding{
			{1, Error, "The operator characters -- are written together, and PCM has no -- operator. Put the signed operand in parentheses, as in a * (-1).", CheckMergedOperator}}},
		// A zero step is quirk 9's alone, a faulted header quirk 20's, and
		// a shifted one quirk 5's.
		{"step 0 keeps quirk 9 alone", "for i = 5 to 1 step 0\nnext i", []Finding{stepZero}},
		{"a plus-signed step counts up", "for i = 5 to 1 step +1\nnext i", []Finding{reversedForStepAt(1, "5", "1", "+1")}},
		{"a plus-signed start", "for i = +5 to 1\nnext i", []Finding{reversedForRangeAt(1, "+5", "1")}},
		{"a plus-signed end runs", "for i = 1 to +5\nnext i", nil},
		{"a shifted header keeps quirk 5 alone", "for stepLimit = 5 to 1\nnext stepLimit", []Finding{
			{1, Warning, "This for header's split at the first to and the first step anywhere in the line lands inside a name or quoted text, so the loop does not get the index, start, end and step as written. Rename the name or text that holds the keyword's spelling.", CheckForHeaderSplit}}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, _ := Analyze(test.source, Options{})
			checkFindings(t, got, test.want)
		})
	}
}
