package lint

import "testing"

// Quirk 10: a next with no open for closes nothing. Each case pins the
// line's full findings.
func TestStrayNextAnalyze(t *testing.T) {
	strayNext := func(line int) Finding {
		return Finding{line, Error, "This next closes no open for loop. Remove it or add the loop it should close.", CheckNextWithoutFor}
	}
	tests := []struct {
		name    string
		source  string
		options Options
		want    []Finding
	}{
		{"a bare next at the top level", "a = 1\nnext", Options{}, []Finding{strayNext(2)}},
		{"a next inside an if with no loop leaves the endif to its block", "if a == 1 then\n    next\nendif", Options{}, []Finding{strayNext(2)}},
		{"next = 1 with no for open is an assignment", "next = 1\nx = next", Options{}, nil},
		{"next = 1 with no for open names the for block under -x", "next = 1", Options{ExtraWarnings: true}, []Finding{
			{1, Warning, "The name next is spelled like the keyword next; inside an open for block this line would be read as that keyword, not an assignment. Use a name that is not spelled like a keyword.", CheckKeywordAsName},
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, _ := Analyze(tt.source, tt.options)
			checkFindings(t, got, tt.want)
		})
	}
}
