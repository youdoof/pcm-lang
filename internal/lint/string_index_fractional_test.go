package lint

import (
	"strings"
	"testing"
)

// Quirk 35: an indexed access whose bracket content is a fractional number
// literal, a default warning.
func TestFractionalIndexFindings(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{
			name:   "a fractional literal target index is quirk 35's warning",
			source: "PX[4.9] = 1\n",
			want:   []Finding{{1, Warning, "The index is the fractional number 4.9; use an integer literal or a parameter with an integer value for the index.", CheckFractionalIndex}},
		},
		{
			name:   "a fractional index in a read is quirk 35's warning",
			source: "x = PX[2.5]\n",
			want:   []Finding{{1, Warning, "The index is the fractional number 2.5; use an integer literal or a parameter with an integer value for the index.", CheckFractionalIndex}},
		},
		{
			name:   "a fractional index inside a condition takes the scan path",
			source: "if a[4.9] == 1 then\nendif\n",
			want:   []Finding{{1, Warning, "The index is the fractional number 4.9; use an integer literal or a parameter with an integer value for the index.", CheckFractionalIndex}},
		},
		{
			name:   "an integer index stays quiet",
			source: "PX[4] = 1\nx = PX[i]\n",
		},
		{
			name:   "a fractional number outside brackets stays quiet",
			source: "x = 4.9\n",
		},
		{
			name:   "a fractional index reports once per line",
			source: "repeat x = PX[1.5] until y = PX[2.5]\n",
			want:   []Finding{{1, Warning, "The index is the fractional number 1.5; use an integer literal or a parameter with an integer value for the index.", CheckFractionalIndex}},
		},
		{
			name:   "unreliable quoting stays silent",
			source: "x = PX[4.9\n",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			checkFindings(t, fractionalIndexFindings(parseSource(t, test.source)), test.want)
		})
	}
}

func TestFractionalIndexNestedPositions(t *testing.T) {
	// The walk reaches fractional indexes nested in call arguments and
	// inside other indexed accesses.
	tests := []struct {
		name   string
		source string
		want   string
	}{
		{"a call argument", "x = f(PX[1.5])", "1.5"},
		{"a nested index", "x = a[PX[2.5]]", "2.5"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			parsed := parseSource(t, test.source+"\n")
			findings := fractionalIndexFindings(parsed)
			if len(findings) != 1 || !strings.Contains(findings[0].Message, test.want) {
				t.Fatalf("fractionalIndexFindings(%q) = %v, want one finding naming %s", test.source, findings, test.want)
			}
		})
	}
}

// An assignment target's brackets are read from their trees, so a number the
// line scan cannot spell, such as .5, is named there as it is in a read.
func TestFractionalTargetIndex(t *testing.T) {
	fractional := func(index string) Finding {
		return Finding{1, Warning, "The index is the fractional number " + index + "; use an integer literal or a parameter with an integer value for the index.", CheckFractionalIndex}
	}
	malformed := Finding{1, Error, "The value after the = is not a well-formed PCM expression, so nothing is assigned. Write the value as one expression.", CheckMalformedValue}
	secondIndex := Finding{1, Error, "The name y has a second bracket pair, so it is not a two-level element: a name takes one index in square brackets. Write the element with one index.", CheckSecondIndex}
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{"an integer target index is silent", "y[5] = 1", nil},
		{"a negated fractional target index is silent", "y[-.5] = 1", nil},
		{"the target index is named before one in the value", "y[.5] = z[1.5]", []Finding{fractional(".5")}},
		{"a target index beside a malformed value", "y[.5] = 2 +", []Finding{malformed, fractional(".5")}},
		{"a target's second bracket pair", "y[1][.5] = 1", []Finding{fractional(".5"), secondIndex}},
		{"an access nested in a target's second bracket pair", "y[1][a[.5]] = 1", []Finding{fractional(".5"), secondIndex}},
		{"a target's first fractional pair is the one named", "y[.5][2.5] = 1", []Finding{fractional(".5"), secondIndex}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, _ := Analyze(test.source, Options{})
			checkFindings(t, got, test.want)
		})
	}
}
