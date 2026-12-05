package lint

import "testing"

func TestAssignmentTarget(t *testing.T) {
	tests := []struct {
		name       string
		maskedCode string
		target     string
		assigned   bool
	}{
		{"plain assignment", "x = 1", "x", true},
		{"indexed assignment", "a[1] = 2", "a[1]", true},
		{"comparison is not an assignment", "x == 1", "", false},
		{"empty right side", "x =", "", false},
		{"empty right side of a comparison", "x == ", "", false},
		{"only the first sign splits", "x = 1 = 2", "x", true},
		{"statement head is a target at this level", "if = 1", "if", true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			target, assigned := assignmentTarget(test.maskedCode)
			if target != test.target || assigned != test.assigned {
				t.Fatalf("assignmentTarget(%q) = (%q, %v), want (%q, %v)",
					test.maskedCode, target, assigned, test.target, test.assigned)
			}
		})
	}
}

func TestTwoNameTarget(t *testing.T) {
	tests := []struct {
		name   string
		target string
		want   bool
	}{
		{"two plain names", "a b", true},
		{"three plain names", "a b c", true},
		{"one name", "a", false},
		{"a digit field", "a 1", false},
		{"statement keyword first", "for x", false},
		{"folded statement keyword first", "FOR x", false},
		{"keyword not first", "x for", true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := twoNameTarget(test.target); got != test.want {
				t.Fatalf("twoNameTarget(%q) = %v, want %v", test.target, got, test.want)
			}
		})
	}
}

func TestIndexedTargetBase(t *testing.T) {
	tests := []struct {
		name   string
		target string
		base   string
		ok     bool
	}{
		{"indexed target", "a[1]", "a", true},
		{"spaced bracket", "a [1]", "a", true},
		{"bracket first is not a base", "[1]", "", false},
		{"no bracket", "ab", "", false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			base, ok := indexedTargetBase(test.target)
			if base != test.base || ok != test.ok {
				t.Fatalf("indexedTargetBase(%q) = (%q, %v), want (%q, %v)",
					test.target, base, ok, test.base, test.ok)
			}
		})
	}
}

func TestAssignmentFindings(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{
			name:   "digit-leading target",
			source: "1x = 5\n",
			want: []Finding{
				{1, Error, "Assignment target 1x starts with a digit."},
			},
		},
		{
			name:   "digit-leading indexed base",
			source: "1a[2] = 3\n",
			want: []Finding{
				{1, Error, "The assignment target 1a is not a valid parameter name; parameter names cannot start with a digit. Rename the target."},
			},
		},
		{
			name:   "two-name target",
			source: "a b = 1\n",
			want: []Finding{
				{1, Error, "Two names appear where one assignment target belongs, so nothing is assigned. Use a single name as the target."},
			},
		},
		{
			name:   "a statement head is not two names",
			source: "if x = 1 then\nendif\n",
		},
		{
			name:   "a spaced digit-leading line is not a label",
			source: "5 = 3\n",
			want: []Finding{
				{1, Error, "Assignment target 5 starts with a digit."},
			},
		},
		{
			name:   "a single-token digit line is a label",
			source: "5=3\n",
		},
		{
			name:   "quoted Boolean",
			source: "x = \"true\"\n",
			want: []Finding{
				{1, Warning, "The parameter holds the text \"true\", not a Boolean. Use true or false without quotes."},
			},
		},
		{
			name:   "quoted Boolean in other casing",
			source: "x = \"True\"\n",
			want: []Finding{
				{1, Warning, "The parameter holds the text \"True\", not a Boolean. Use true or false without quotes."},
			},
		},
		{
			name:   "unquoted Boolean stays quiet",
			source: "x = true\n",
		},
		{
			name:   "a longer quoted value stays quiet",
			source: "x = \"trueish\"\n",
		},
		{
			name:   "digit-leading target and quoted Boolean on one line",
			source: "1x = \"true\"\n",
			want: []Finding{
				{1, Error, "Assignment target 1x starts with a digit."},
				{1, Warning, "The parameter holds the text \"true\", not a Boolean. Use true or false without quotes."},
			},
		},
		{
			name:   "an unreliable line stays silent",
			source: "1x = \"abc\n",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			checkFindings(t, assignmentFindings(sourceLines(test.source)), test.want)
		})
	}
}

func TestAssignedLiteralUnescapesDoubledQuotes(t *testing.T) {
	tests := []struct {
		name    string
		source  string
		content string
		ok      bool
	}{
		{"plain literal", "x = \"a\"", "a", true},
		{"doubled quotes unescape", "x = \"a\"\"b\"", `a"b`, true},
		{"non-literal value", "x = 1", "", false},
		{"literal plus expression", "x = \"a\" + 1", "", false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			content, ok := assignedLiteral(sourceLines(test.source)[0])
			if content != test.content || ok != test.ok {
				t.Fatalf("assignedLiteral(%q) = (%q, %v), want (%q, %v)",
					test.source, content, ok, test.content, test.ok)
			}
		})
	}
}

func TestIsBooleanLiteral(t *testing.T) {
	for _, word := range []string{"true", "TRUE", "false", "False"} {
		if !isBooleanLiteral(word) {
			t.Fatalf("isBooleanLiteral(%q) = false, want true", word)
		}
	}
	for _, word := range []string{"tru", "trueish", ""} {
		if isBooleanLiteral(word) {
			t.Fatalf("isBooleanLiteral(%q) = true, want false", word)
		}
	}
}
