package lint

import "testing"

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
			want:   []Finding{{1, Warning, "The index is the fractional number 4.9; use an integer literal or a parameter with an integer value for the index."}},
		},
		{
			name:   "a fractional index in a read is quirk 35's warning",
			source: "x = PX[2.5]\n",
			want:   []Finding{{1, Warning, "The index is the fractional number 2.5; use an integer literal or a parameter with an integer value for the index."}},
		},
		{
			name:   "a fractional index inside a condition takes the scan path",
			source: "if a[4.9] == 1 then\nendif\n",
			want:   []Finding{{1, Warning, "The index is the fractional number 4.9; use an integer literal or a parameter with an integer value for the index."}},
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
			want:   []Finding{{1, Warning, "The index is the fractional number 1.5; use an integer literal or a parameter with an integer value for the index."}},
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
