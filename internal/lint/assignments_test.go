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

func TestInvalidTargetMessage(t *testing.T) {
	tests := []struct {
		name    string
		target  string
		message string
		want    bool
	}{
		{"one plain name is valid", "offset", "", false},
		{"one indexed name with a plain base is valid", "offset[2]", "", false},
		{"digit-leading name keeps its message", "2offset",
			"The assignment target 2offset is not a valid parameter name; parameter names cannot start with a digit. Rename the target.", true},
		{"digit-leading indexed base keeps its message", "2offset[1]",
			"The assignment target 2offset is not a valid parameter name; parameter names cannot start with a digit. Rename the target.", true},
		{"two plain names keep their message", "probe offset",
			"Two names appear where one assignment target belongs, so nothing is assigned. Use a single name as the target.", true},
		{"statement keyword first stays silent", "if x", "", false},
		{"folded statement keyword first stays silent", "FOR x", "", false},
		{"digit-leading first token with more tokens", "5 KM",
			"The assignment target 5 KM is not a valid parameter name, so nothing is assigned. Use a single name as the target.", true},
		{"spaced digit token with a name", "2 offset",
			"The assignment target 2 offset is not a valid parameter name, so nothing is assigned. Use a single name as the target.", true},
		{"digit-leading first token with an indexed rest", "5 KM[2]",
			"The assignment target 5 KM[2] is not a valid parameter name, so nothing is assigned. Use a single name as the target.", true},
		{"three tokens led by a digit", "5 KM K2",
			"The assignment target 5 KM K2 is not a valid parameter name, so nothing is assigned. Use a single name as the target.", true},
		{"a valid name leading more tokens stays silent", "KM 5x", "", false},
		{"a digit-led token with punctuation takes the digit message", "2x?",
			"The assignment target 2x? is not a valid parameter name; parameter names cannot start with a digit. Rename the target.", true},
		{"a minus inside the name", "a-b", "The assignment target a-b contains -, which an expression always reads as an operator, so no line can read a parameter by that name. Use a name of letters, digits, and underscores.", true},
		{"a plus inside the name", "a+b", "The assignment target a+b contains +, which an expression always reads as an operator, so no line can read a parameter by that name. Use a name of letters, digits, and underscores.", true},
		{"a leading minus", "-a", "The assignment target -a contains -, which an expression always reads as an operator, so no line can read a parameter by that name. Use a name of letters, digits, and underscores.", true},
		{"a sign after the index", "x[1]-y", "The assignment target x[1]-y contains -, which an expression always reads as an operator, so no line can read a parameter by that name. Use a name of letters, digits, and underscores.", true},
		{"a spaced minus between names", "a - b", "The assignment target a - b contains -, which an expression always reads as an operator, so no line can read a parameter by that name. Use a name of letters, digits, and underscores.", true},
		{"a digit-leading spaced target keeps its message", "5 KM-1",
			"The assignment target 5 KM-1 is not a valid parameter name, so nothing is assigned. Use a single name as the target.", true},
		{"a minus inside the index stays silent", "a[i-1]", "", false},
		{"a signed index stays silent", "a[-1]", "", false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			message, _, invalid := invalidTargetMessage(test.target)
			if invalid != test.want || message != test.message {
				t.Fatalf("invalidTargetMessage(%q) = (%q, %v), want (%q, %v)",
					test.target, message, invalid, test.message, test.want)
			}
		})
	}
}

func TestTargetSign(t *testing.T) {
	tests := []struct {
		name   string
		target string
		sign   byte
		found  bool
	}{
		{"plain name", "offset", 0, false},
		{"minus in the name", "a-b", '-', true},
		{"plus in the name", "a+b", '+', true},
		{"first sign wins", "a+b-c", '+', true},
		{"sign inside the index", "a[i-1]", 0, false},
		{"sign inside a nested index", "a[b[i+1]]", 0, false},
		{"sign after the index", "a[1]-b", '-', true},
		{"stray closer does not go negative", "a]-b", '-', true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			sign, found := targetSign(test.target)
			if sign != test.sign || found != test.found {
				t.Fatalf("targetSign(%q) = (%q, %v), want (%q, %v)",
					test.target, sign, found, test.sign, test.found)
			}
		})
	}
}

func TestDigitLeadingMultiTokenTarget(t *testing.T) {
	tests := []struct {
		name   string
		target string
		want   bool
	}{
		{"several tokens led by a digit", "5 KM", true},
		{"one token", "5KM", false},
		{"several valid names", "probe offset", false},
		{"a valid name leads", "KM 5x", false},
		{"one name", "offset", false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := digitLeadingMultiTokenTarget(test.target); got != test.want {
				t.Fatalf("digitLeadingMultiTokenTarget(%q) = %v, want %v", test.target, got, test.want)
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
				{1, Error, "The assignment target 1x is not a valid parameter name; parameter names cannot start with a digit. Rename the target.", CheckDigitLedTarget},
			},
		},
		{
			name:   "digit-leading indexed base",
			source: "1a[2] = 3\n",
			want: []Finding{
				{1, Error, "The assignment target 1a is not a valid parameter name; parameter names cannot start with a digit. Rename the target.", CheckDigitLedTarget},
			},
		},
		{
			name:   "two-name target",
			source: "a b = 1\n",
			want: []Finding{
				{1, Error, "Two names appear where one assignment target belongs, so nothing is assigned. Use a single name as the target.", CheckTwoNameTarget},
			},
		},
		{
			name:   "a target with a sign",
			source: "a-b = 3\n-a = 1\na+b = 2\n",
			want: []Finding{
				{1, Error, "The assignment target a-b contains -, which an expression always reads as an operator, so no line can read a parameter by that name. Use a name of letters, digits, and underscores.", CheckSignedTarget},
				{2, Error, "The assignment target -a contains -, which an expression always reads as an operator, so no line can read a parameter by that name. Use a name of letters, digits, and underscores.", CheckSignedTarget},
				{3, Error, "The assignment target a+b contains +, which an expression always reads as an operator, so no line can read a parameter by that name. Use a name of letters, digits, and underscores.", CheckSignedTarget},
			},
		},
		{
			name:   "a sign in the index or the value is not in the target",
			source: "a[i-1] = 2\na[-1] = 2\nc = a-b\nc =-1\n",
		},
		{
			// The first-= split (quirk 42) speaks for this line.
			name:   "a signed target in a comparison split is left to the split",
			source: "a-b == 3\n",
		},
		{
			name:   "a statement head is not two names",
			source: "if x = 1 then\nendif\n",
		},
		{
			name:   "a spaced digit-leading line is not a label",
			source: "5 = 3\n",
			want: []Finding{
				{1, Error, "The assignment target 5 is not a valid parameter name; parameter names cannot start with a digit. Rename the target.", CheckDigitLedTarget},
			},
		},
		{
			name:   "a single-token digit line is a label",
			source: "5=3\n",
		},
		{
			name:   "digit-leading multi-token target",
			source: "5 KM = K * 10\n",
			want: []Finding{
				{1, Error, "The assignment target 5 KM is not a valid parameter name, so nothing is assigned. Use a single name as the target.", CheckMultiTokenTarget},
			},
		},
		{
			name:   "digit-leading multi-token target with a spaced digit token",
			source: "2 offset = 12\n",
			want: []Finding{
				{1, Error, "The assignment target 2 offset is not a valid parameter name, so nothing is assigned. Use a single name as the target.", CheckMultiTokenTarget},
			},
		},
		{
			name:   "digit-leading multi-token indexed target",
			source: "5 KM[2] = 1\n",
			want: []Finding{
				{1, Error, "The assignment target 5 KM[2] is not a valid parameter name, so nothing is assigned. Use a single name as the target.", CheckMultiTokenTarget},
			},
		},
		{
			name:   "digit-leading multi-token target yields one finding per line",
			source: "for k = 1 to 2\n5 KM = K * 10\nnext k\nx = KM\ny = KM\n",
			want: []Finding{
				{2, Error, "The assignment target 5 KM is not a valid parameter name, so nothing is assigned. Use a single name as the target.", CheckMultiTokenTarget},
			},
		},
		{
			name:   "a multi-token target led by a valid name stays silent",
			source: "KM 5x = 1\nprobe offset[1] = 2\n",
		},
		{
			name:   "a valid indexed assignment stays quiet",
			source: "offset[2] = 5\n",
		},
		{
			name:   "quoted Boolean",
			source: "x = \"true\"\n",
			want: []Finding{
				{1, Warning, "The parameter holds the text \"true\", not a Boolean. Use true or false without quotes.", CheckQuotedBoolean},
			},
		},
		{
			name:   "quoted Boolean in other casing",
			source: "x = \"True\"\n",
			want: []Finding{
				{1, Warning, "The parameter holds the text \"True\", not a Boolean. Use true or false without quotes.", CheckQuotedBoolean},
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
				{1, Error, "The assignment target 1x is not a valid parameter name; parameter names cannot start with a digit. Rename the target.", CheckDigitLedTarget},
				{1, Warning, "The parameter holds the text \"true\", not a Boolean. Use true or false without quotes.", CheckQuotedBoolean},
			},
		},
		{
			name:   "an unreliable line stays silent",
			source: "1x = \"abc\n",
		},
		// The cases below pin the shapes the tree port keeps or adds, so the
		// flip (ticket 14) decides over each of them deliberately.
		{
			name:   "two-name target with a quoted Boolean keeps both findings",
			source: "a b = \"true\"\n",
			want: []Finding{
				{1, Error, "Two names appear where one assignment target belongs, so nothing is assigned. Use a single name as the target.", CheckTwoNameTarget},
				{1, Warning, "The parameter holds the text \"true\", not a Boolean. Use true or false without quotes.", CheckQuotedBoolean},
			},
		},
		{
			name:   "a deep == line stays silent",
			source: "a == b = c\n",
		},
		{
			name:   "an empty right side stays silent",
			source: "x =\n",
		},
		{
			name:   "an assignment with an unusable value stays silent",
			source: "x = 1 = 2\n",
		},
		{
			// A statement kind whose slots are not assignment-shaped keeps
			// the cut classification and finds nothing to cut.
			name:   "a command line without = stays silent",
			source: "message(\"ready\")\n",
		},
		{
			// The line scan cut the target at the first = character, so the
			// tail of >= landed in the target; the tree reads the line as a
			// comparison, and the flip retired the cut artifact with it.
			name:   "a comparison tail draws no assignment finding",
			source: "5 >= KM\n",
		},
		{
			// Same artifact, gone: the line is a comparison expression, not
			// an assignment, so no quoted value is read from it.
			name:   "a comparison tail draws no quoted-Boolean finding",
			source: "x >= \"true\"\n",
		},
		{
			// The first-= split cuts inside the index's >=, so the line is
			// no assignment and quirk 42 owns it.
			name:   "an indexed target with a comparison index splits inside the index",
			source: "a[i >= 1] = \"true\"\n",
		},
		{
			// There is no one-line repeat: the text after repeat is dropped,
			// never classified as a statement, so its shape draws nothing
			// here (the dropped tail is its own rule's finding).
			name:   "a repeat line's tail is not classified as an assignment",
			source: "repeat 5 = 3 until done\nx = 1\nuntil x > 0\n",
		},
		{
			name:   "a quoted Boolean in a repeat line's tail is not read",
			source: "repeat x = \"true\" until y\nx = 1\nuntil x > 0\n",
		},
		{
			name:   "a mis-shape inside an if body and its else branch is found",
			source: "if x = 1 then\na b = 2\nelse\n1c = 3\nendif\n",
			want: []Finding{
				{2, Error, "Two names appear where one assignment target belongs, so nothing is assigned. Use a single name as the target.", CheckTwoNameTarget},
				{4, Error, "The assignment target 1c is not a valid parameter name; parameter names cannot start with a digit. Rename the target.", CheckDigitLedTarget},
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			checkFindings(t, assignmentFindings(parseSource(t, test.source)), test.want)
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
			stmt := firstStatement(t, parseSource(t, test.source))
			content, ok := literalValue(stmt.Value)
			if content != test.content || ok != test.ok {
				t.Fatalf("literalValue(%q) = (%q, %v), want (%q, %v)",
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
