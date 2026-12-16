package lint

import (
	"testing"
)

func TestMalformedCloserFindingsReportABareNextCloser(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{
			name:   "a bare next closing an open for block is reported",
			source: "for i = 1 to 2\nnext\n",
			want: []Finding{
				{2, Error, "A bare next closes this for block, so the loop variable is lost and the run aborts. Name the loop index after next.", CheckMalformedNext},
			},
		},
		{
			name:   "a bare next with no open for block stays silent",
			source: "next\n",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, got, _ := runTreeBlocks(t, test.source)
			checkFindings(t, got, test.want)
		})
	}
}

func TestMalformedCloserFindingsReportAGluedOrExtraCloserTail(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{
			name:   "a glued assignment prefix closing an open for block is reported",
			source: "for i = 1 to 2\nnextstep=0\n",
			want: []Finding{
				{2, Error, gluedNextCloserMessage, CheckMalformedNext},
			},
		},
		{
			name:   "a digit-leading tail closing an open for block is reported",
			source: "for i = 1 to 2\nnext 2bin\n",
			want: []Finding{
				{2, Error, gluedNextCloserMessage, CheckMalformedNext},
			},
		},
		{
			name:   "an extra-name tail closing an open for block is reported",
			source: "for i = 1 to 2\nnext i j\n",
			want: []Finding{
				{2, Error, gluedNextCloserMessage, CheckMalformedNext},
			},
		},
		{
			name:   "a quoted tail closing an open for block is reported",
			source: "for i = 1 to 2\nnext \"i\"\n",
			want: []Finding{
				{2, Error, gluedNextCloserMessage, CheckMalformedNext},
			},
		},
		{
			name:   "a glued prefix with no open for block stays silent",
			source: "nextstep=0\n",
		},
		{
			name:   "an extra-name tail with no open for block stays silent",
			source: "next i j\n",
		},
		{
			name:   "a glued prefix inside an if block stays silent",
			source: "if a then\nnextstep=0\nendif\n",
		},
		{
			name:   "a glued prefix after the for block closed stays silent",
			source: "for i = 1 to 2\nnext i\nnextstep=0\n",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, got, _ := runTreeBlocks(t, test.source)
			checkFindings(t, got, test.want)
		})
	}
}

func TestMalformedCloserDegradesDownstreamAnalysisOnce(t *testing.T) {
	// The malformed closer pairs through the uncertain-block path, so the
	// affected for blocks drop once and no per-line cascade follows: the
	// body lines keep their ordinary checks, and a later named closer is
	// reported only when no for is left for it to close.
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{
			// The bare next closes the loop, so the later named closer has
			// no for left to close: quirk 10 reports it, and the body line
			// keeps its ordinary checks.
			name:   "a bare closer drops its loop once",
			source: "for i = 1 to 2\nnext\nx = i\nnext i\n",
			want: []Finding{
				{2, Error, bareNextCloserMessage, CheckMalformedNext},
				{4, Error, strayNextMessage, CheckNextWithoutFor},
			},
		},
		{
			name:   "a bare closer silences the outer loop's mismatch too",
			source: "for a = 1 to 2\nfor b = 1 to 2\nnext\nnext a\n",
			want: []Finding{
				{3, Error, bareNextCloserMessage, CheckMalformedNext},
			},
		},
		{
			name:   "a glued closer silences only its own line",
			source: "for i = 1 to 2\nnextstep=0\nx = i\nnext i\n",
			want: []Finding{
				{2, Error, gluedNextCloserMessage, CheckMalformedNext},
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			checkFindings(t, mustFindings(test.source), test.want)
		})
	}
}

func mustFindings(source string) []Finding {
	findings, _ := Analyze(source, Options{})
	return findings
}
