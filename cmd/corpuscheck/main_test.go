package main

import (
	"strings"
	"testing"
)

func TestParseFragment(t *testing.T) {
	tests := []struct {
		name       string
		data       string
		wantFlags  []string
		wantExpect []expectation
		wantNone   bool
		wantErrs   []string
	}{
		{
			name: "expectations and shorthand flags",
			data: fragmentHeader + "\n" +
				"// flags: -x -e\n" +
				"for i = 1 to 2\n" +
				"// expect: 3: error: A: b: c\n",
			wantFlags:  []string{"--external-params", "--extra-warnings"},
			wantExpect: []expectation{{Line: 3, Kind: "error", Message: "A: b: c"}},
		},
		{
			name:       "expect none",
			data:       fragmentHeader + "\n// expect: none\n",
			wantNone:   true,
			wantExpect: nil,
		},
		{
			name:     "missing header",
			data:     "total = 1\n// expect: none\n",
			wantNone: true,
			wantErrs: []string{"missing header"},
		},
		{
			name:     "missing expectation",
			data:     fragmentHeader + "\ntotal = 1\n",
			wantErrs: []string{"no expectation"},
		},
		{
			name:     "none combined with a finding",
			data:     fragmentHeader + "\n// expect: none\n// expect: 2: warning: m\n",
			wantErrs: []string{"cannot be combined"},
		},
		{
			name:     "bad line number",
			data:     fragmentHeader + "\n// expect: x: error: m\n",
			wantErrs: []string{"not a positive integer"},
		},
		{
			name:     "bad kind",
			data:     fragmentHeader + "\n// expect: 2: note: m\n",
			wantErrs: []string{"is not error, warning, or advisory"},
		},
		{
			name:     "empty message",
			data:     fragmentHeader + "\n// expect: 2: error: \n",
			wantErrs: []string{"message is empty"},
		},
		{
			name:     "missing space after colon",
			data:     fragmentHeader + "\n// expect:2: error: m\n",
			wantErrs: []string{"malformed annotation"},
		},
		{
			name:     "indented annotation",
			data:     fragmentHeader + "\n  // expect: 2: error: m\n",
			wantErrs: []string{"annotations must start at column 1"},
		},
		{
			name: "lines that end in a lone CR",
			data: fragmentHeader + "\r" +
				"// flags: -x\r" +
				"next\r" +
				"// expect: 3: error: m\r",
			wantFlags:  []string{"--extra-warnings"},
			wantExpect: []expectation{{Line: 3, Kind: "error", Message: "m"}},
		},
		{
			name:     "a problem's line counts a lone CR as a line end",
			data:     fragmentHeader + "\r\ntotal = 1\r  // expect: 3: error: m\n",
			wantErrs: []string{"line 3: annotations must start at column 1"},
		},
		{
			name:     "unknown flag",
			data:     fragmentHeader + "\n// flags: -v\n// expect: none\n",
			wantErrs: []string{"unknown flag"},
		},
		{
			name:     "empty flags",
			data:     fragmentHeader + "\n// flags: \n// expect: none\n",
			wantErrs: []string{"names no flags"},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			frag, problems := parseFragment("job.pcm", test.data)
			if len(test.wantErrs) > 0 {
				for _, want := range test.wantErrs {
					if !containsSubstring(problems, want) {
						t.Fatalf("problems %q do not contain %q", problems, want)
					}
				}
				return
			}
			if len(problems) > 0 {
				t.Fatalf("unexpected problems: %q", problems)
			}
			if strings.Join(frag.flags, " ") != strings.Join(test.wantFlags, " ") {
				t.Errorf("flags = %q, want %q", frag.flags, test.wantFlags)
			}
			if frag.expectNone != test.wantNone {
				t.Errorf("expectNone = %v, want %v", frag.expectNone, test.wantNone)
			}
			if len(frag.expect) != len(test.wantExpect) {
				t.Fatalf("expectations = %#v, want %#v", frag.expect, test.wantExpect)
			}
			for i := range frag.expect {
				if frag.expect[i] != test.wantExpect[i] {
					t.Errorf("expectation %d = %#v, want %#v", i, frag.expect[i], test.wantExpect[i])
				}
			}
		})
	}
}

func TestParseFindings(t *testing.T) {
	tests := []struct {
		name       string
		stdout     string
		want       []finding
		wantErrors []string
	}{
		{
			name:   "finding lines",
			stdout: "job.pcm:2: error: Missing next for this for block.\njob.pcm:5: warning: step 0.\n",
			want: []finding{
				{Line: 2, Kind: "error", Message: "Missing next for this for block."},
				{Line: 5, Kind: "warning", Message: "step 0."},
			},
		},
		{
			name:       "wrong path",
			stdout:     "other.pcm:2: error: m\n",
			wantErrors: []string{"unrecognized output line"},
		},
		{
			name:       "note line",
			stdout:     "job.pcm:2: note: coverage\n",
			wantErrors: []string{"names kind"},
		},
		{
			name:       "malformed line",
			stdout:     "job.pcm:2 error: m\n",
			wantErrors: []string{"malformed finding line"},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, problems := parseFindings("job.pcm", test.stdout)
			for _, want := range test.wantErrors {
				if !containsSubstring(problems, want) {
					t.Fatalf("problems %q do not contain %q", problems, want)
				}
			}
			if len(test.wantErrors) > 0 {
				return
			}
			if len(got) != len(test.want) {
				t.Fatalf("findings = %#v, want %#v", got, test.want)
			}
			for i := range got {
				if got[i] != test.want[i] {
					t.Errorf("finding %d = %#v, want %#v", i, got[i], test.want[i])
				}
			}
		})
	}
}

// TestDiffUnexpectedFinding and TestDiffMissingExpectedFinding are the two
// failure modes the corpus contract names; each must fire on its own.
func TestDiffUnexpectedFinding(t *testing.T) {
	problems := diff(nil, []finding{{Line: 2, Kind: "warning", Message: "surprise"}})
	if len(problems) != 1 || !strings.Contains(problems[0], "unexpected finding: line 2: warning: surprise") {
		t.Fatalf("problems = %q, want one unexpected finding", problems)
	}
}

func TestDiffMissingExpectedFinding(t *testing.T) {
	problems := diff([]expectation{{Line: 4, Kind: "error", Message: "expected"}}, nil)
	if len(problems) != 1 || !strings.Contains(problems[0], "missing expected finding: line 4: error: expected") {
		t.Fatalf("problems = %q, want one missing expected finding", problems)
	}
}

func TestDiffMatchesMultiset(t *testing.T) {
	expected := []expectation{
		{Line: 2, Kind: "error", Message: "same"},
		{Line: 2, Kind: "error", Message: "same"},
	}
	actual := []finding{
		{Line: 2, Kind: "error", Message: "same"},
		{Line: 2, Kind: "error", Message: "same"},
	}
	if problems := diff(expected, actual); len(problems) > 0 {
		t.Fatalf("unexpected problems: %q", problems)
	}
	if problems := diff(expected, actual[:1]); len(problems) != 1 || !strings.Contains(problems[0], "missing expected finding") {
		t.Fatalf("one expected finding should be missing, got %q", problems)
	}
}

func TestRunFragment(t *testing.T) {
	frag := &fragment{
		path:   "job.pcm",
		expect: []expectation{{Line: 2, Kind: "error", Message: "broken"}},
	}
	tests := []struct {
		name     string
		result   diagnostic
		wantErrs []string
	}{
		{
			name:   "matching run",
			result: diagnostic{stdout: "job.pcm:2: error: broken\n", code: 1},
		},
		{
			name:     "missing expected finding",
			result:   diagnostic{code: 1},
			wantErrs: []string{"missing expected finding"},
		},
		{
			name:     "unexpected finding",
			result:   diagnostic{stdout: "job.pcm:2: error: other\n", code: 1},
			wantErrs: []string{"unexpected finding"},
		},
		{
			name:     "wrong exit status",
			result:   diagnostic{stdout: "job.pcm:2: error: broken\n", code: 0},
			wantErrs: []string{"exit status 0, want 1"},
		},
		{
			name:     "usage failure",
			result:   diagnostic{code: 2},
			wantErrs: []string{"exit status 2"},
		},
		{
			name:     "stderr",
			result:   diagnostic{stdout: "job.pcm:2: error: broken\n", code: 1, stderr: "warning"},
			wantErrs: []string{"unexpected stderr"},
		},
		{
			name:     "runner failure",
			result:   diagnostic{err: errTest},
			wantErrs: []string{"running"},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			problems := runFragment("pcm-lint", frag, func(string, []string) diagnostic {
				return test.result
			})
			if len(test.wantErrs) == 0 {
				if len(problems) > 0 {
					t.Fatalf("unexpected problems: %q", problems)
				}
				return
			}
			for _, want := range test.wantErrs {
				if !containsSubstring(problems, want) {
					t.Fatalf("problems %q do not contain %q", problems, want)
				}
			}
		})
	}
}

func TestRunFragmentPassesFlags(t *testing.T) {
	frag := &fragment{
		path:   "job.pcm",
		flags:  []string{"--extra-warnings"},
		expect: []expectation{{Line: 2, Kind: "warning", Message: "m"}},
	}
	var gotArgs []string
	runFragment("pcm-lint", frag, func(_ string, args []string) diagnostic {
		gotArgs = args
		return diagnostic{stdout: "job.pcm:2: warning: m\n"}
	})
	want := []string{"--extra-warnings", "job.pcm"}
	if strings.Join(gotArgs, " ") != strings.Join(want, " ") {
		t.Fatalf("args = %q, want %q", gotArgs, want)
	}
}

func TestExpectedExit(t *testing.T) {
	if got := expectedExit(nil); got != 0 {
		t.Errorf("no expectations: exit = %d, want 0", got)
	}
	if got := expectedExit([]expectation{{Kind: "warning"}, {Kind: "advisory"}}); got != 0 {
		t.Errorf("warnings and advisories: exit = %d, want 0", got)
	}
	if got := expectedExit([]expectation{{Kind: "warning"}, {Kind: "error"}}); got != 1 {
		t.Errorf("an error: exit = %d, want 1", got)
	}
}

func containsSubstring(items []string, want string) bool {
	for _, item := range items {
		if strings.Contains(item, want) {
			return true
		}
	}
	return false
}

var errTest = &testError{}

type testError struct{}

func (*testError) Error() string { return "exec failed" }
