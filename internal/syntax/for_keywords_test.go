package syntax

import "testing"

// TestForSplitShifted pins the split test, among others where the keyword the
// header writes is not the first whole word: a name spelled to or step before
// the keyword.
func TestForSplitShifted(t *testing.T) {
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
		{"i=-1 to 1", false},
		{"i=1to 5", false},
		{"i = \"a\"\"to\" to 5 +", true},
	}
	for _, test := range tests {
		if got := ForSplitShifted(test.header); got != test.shifted {
			t.Errorf("ForSplitShifted(%q) = %v, want %v", test.header, got, test.shifted)
		}
	}
}
