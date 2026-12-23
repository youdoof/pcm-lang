package format

import (
	"reflect"
	"strings"
	"testing"
)

func TestTrailingWhitespace(t *testing.T) {
	for name, tc := range map[string]struct{ in, want string }{
		"spaces and tabs after a statement": {"x = 1 \t \r\n", "x = 1\r\n"},
		"after a comment":                   {"x = 1 // why  \r\n", "x = 1 // why\r\n"},
		"on a blank line":                   {"x = 1\r\n \t\r\ny = 2\r\n", "x = 1\r\n\r\ny = 2\r\n"},
		"after a case":                      {"selectCase x\r\ncase a+1  \r\nendSelect\r\n", "selectCase x\r\n    case a+1\r\nendSelect\r\n"},
		"after a jump label":                {"5 \r\n", "5\r\n"},
		"on a last line with no line end":   {"x = 1  ", "x = 1"},
		"with carriage returns alone":       {"x = 1 \ry = 2 \r", "x = 1\ry = 2\r"},
		"mixed line ends":                   {"x = 1 \ry = 2 \r\n", "x = 1\ry = 2\r\n"},
		"inside closed quotes":              {"x = \"a  \" \r\n", "x = \"a  \"\r\n"},
		"after an unclosed quote":           {"x = \"a  \r\ny = 1 \r\n", "x = \"a  \r\ny = 1\r\n"},
		"after a comment cut inside quotes": {"x = \"http://foo\"  \r\n", "x = \"http://foo\"  \r\n"},
		"stops at a no-break space":         {"x = 1 \u00a0 \r\n", "x = 1 \u00a0\r\n"},
		"every other gap stays":             {"if x==1   then //c\r\nendif\r\n", "if x==1   then //c\r\nendif\r\n"},
		"empty file":                        {"", ""},
	} {
		t.Run(name, func(t *testing.T) {
			got, notes, err := Format(tc.in, DefaultIndent)
			if err != nil || got != tc.want || notes != nil {
				t.Errorf("Format = %q, %v, %v; want %q", got, notes, err, tc.want)
			}
		})
	}
}

func TestTextNextToABareLineFeedIsLeftAlone(t *testing.T) {
	const message = "A line feed with no carriage return before it does not end a line, so the text around each one is left as written. Save the file with CR LF line ends."
	for name, tc := range map[string]struct {
		in, want string
		line     int
	}{
		"both sides of one": {"a = 1 \r\nb = 2 \nc = 3 \r\nd = 4 \r\n", "a = 1\r\nb = 2 \nc = 3 \r\nd = 4\r\n", 2},
		"one note for many": {"a = 1 \nb = 2 \nc = 3 ", "a = 1 \nb = 2 \nc = 3 ", 1},
		"after a CR LF":     {"a = 1 \r\n\nb = 2 \r\n", "a = 1\r\n\nb = 2 \r\n", 2},
	} {
		t.Run(name, func(t *testing.T) {
			got, notes, err := Format(tc.in, DefaultIndent)
			if want := []Note{{tc.line, message}}; err != nil || got != tc.want || !reflect.DeepEqual(notes, want) {
				t.Errorf("Format = %q, %v, %v; want %q, %v", got, notes, err, tc.want, want)
			}
		})
	}
}

func TestIndentation(t *testing.T) {
	for name, tc := range map[string]struct {
		in     string // lines, joined with CR LF
		indent int
		want   string
	}{
		"each block one level in":        {"if a then|repeat|x = 1|until b|else|x = 2|endif", 4, "if a then|    repeat|        x = 1|    until b|else|    x = 2|endif"},
		"another width":                  {"if a then|repeat|x = 1|until b|endif", 2, "if a then|  repeat|    x = 1|  until b|endif"},
		"tabs become spaces":             {"\tfor i = 1 to 2|\t \tx = 1|\tnext i", 4, "for i = 1 to 2|    x = 1|next i"},
		"case bodies two levels in":      {"selectCase a|case 1|x = 1|caseElse|x = 2|endSelect", 4, "selectCase a|    case 1|        x = 1|    caseElse|        x = 2|endSelect"},
		"a line before the first case":   {"selectCase a|x = 1|case 1|endSelect", 4, "selectCase a|    x = 1|    case 1|endSelect"},
		"a jump label":                   {"if a then|5|b:|endif", 4, "if a then|    5|    b:|endif"},
		"a function body":                {"defineFunctionStart(\"f\")|x = 1|defineFunctionEnd(x)|y = 1", 4, "defineFunctionStart(\"f\")|    x = 1|defineFunctionEnd(x)|y = 1"},
		"a comment in its body":          {"  // a|if a then|// b|else|// c|endif|// d", 4, "// a|if a then|    // b|else|    // c|endif|// d"},
		"comments directly above a case": {"selectCase a|case 1|// a||// b|// c|case 2|endSelect", 4, "selectCase a|    case 1|        // a||    // b|    // c|    case 2|endSelect"},
		"a blank line stays empty":       {"if a then|\t|endif", 4, "if a then||endif"},
		"an unclosed quote":              {"if a then|x = \"b  |endif", 4, "if a then|    x = \"b  |endif"},
	} {
		t.Run(name, func(t *testing.T) {
			crlf := strings.NewReplacer("|", "\r\n")
			got, notes, err := Format(crlf.Replace(tc.in), tc.indent)
			if want := crlf.Replace(tc.want); err != nil || got != want || notes != nil {
				t.Errorf("Format = %q, %v, %v; want %q", got, notes, err, want)
			}
		})
	}
	t.Run("beside a bare line feed", func(t *testing.T) {
		const in, want = "if a then\r\nx = 1\n y = 1\r\nz = 1\r\nendif", "if a then\r\nx = 1\n y = 1\r\n    z = 1\r\nendif"
		if got, _, err := Format(in, DefaultIndent); err != nil || got != want {
			t.Errorf("Format = %q, %v; want %q", got, err, want)
		}
	})
}

// A script passes the block check when its blocks pair, and pair the same way
// when CALYPSO counts every line that starts with a block word. Each case here
// is unindented, so a script that fails comes back as it was written.
func TestTheBlockCheck(t *testing.T) {
	const (
		countsAs = "CALYPSO may count this line as a block line, because it starts with "
		looksOff = "CALYPSO may not read this line as the %s it looks like, because of what comes before or after the word."
		misfit   = " line does not fit the blocks around it."
		upper    = "This if is not in lower case, so no endif closes it."
		noStart  = "This defineFunctionEnd has no defineFunctionStart before it in the same block."
		noEnd    = "This defineFunctionStart has no defineFunctionEnd after it in the same block."
		unread   = "This line holds %s, but the call cannot be read."
		lineFeed = "This block line follows a line feed with no carriage return before it, so it does not start a line of its own."
	)
	unclosed := func(block, closer string) string { return "This " + block + " block has no " + closer + " line." }
	off := func(word string) string { return strings.Replace(looksOff, "%s", word, 1) }
	for name, tc := range map[string]struct {
		in      string // lines, joined with CR LF
		line    int
		message string
	}{
		"no endif":                       {"x = 1|if a then|x = 2", 2, unclosed("if", "endif")},
		"no endif after else":            {"if a then|else", 1, unclosed("if", "endif")},
		"no endif after an else body":    {"if a then|else|x = 1", 1, unclosed("if", "endif")},
		"no next":                        {"for i = 1 to 2", 1, unclosed("for", "next")},
		"no until":                       {"repeat|x = 1", 1, unclosed("repeat", "until")},
		"no endSelect":                   {"selectCase a|case 1|x = 1", 1, unclosed("selectCase", "endSelect")},
		"two open blocks":                {"if a then|repeat|x = 1", 1, unclosed("if", "endif")},
		"stray endif":                    {"x = 1|endif", 2, "This endif" + misfit},
		"stray next":                     {"if a then|next i|endif", 2, "This next" + misfit},
		"stray case":                     {"case 1", 1, "This case" + misfit},
		"stray else":                     {"else", 1, "This else" + misfit},
		"crossed closers":                {"if a then|for i = 1 to 2|endif|next i", 3, "This endif" + misfit},
		"else inside a loop in an if":    {"if a then|repeat|else|until b|endif", 3, "This else" + misfit},
		"second else":                    {"if a then|else|else|endif", 3, "This else" + misfit},
		"case inside an if in a case":    {"selectCase a|case 1|if b then|case 2|endif|endSelect", 4, "This case" + misfit},
		"case after caseElse":            {"selectCase a|case 1|caseElse|case 2|endSelect", 4, "This case" + misfit},
		"second caseElse":                {"selectCase a|caseElse|caseElse|endSelect", 3, "This caseElse" + misfit},
		"next name in a for":             {"for i = 1 to 2|nextRun = 1|next i", 2, countsAs + "next."},
		"next name deeper in a for":      {"for i = 1 to 2|if a then|NextRun = 1|endif|next i", 3, countsAs + "next."},
		"next label in a for":            {"for i = 1 to 2|nextOne:|next i", 2, countsAs + "next."},
		"for name in a for":              {"for i = 1 to 2|force = 1|next i", 2, countsAs + "for."},
		"if name in an if":               {"if a then|iffy = 1|endif", 2, countsAs + "if."},
		"if call in an if":               {"if a then|if(b) then|endif|endif", 2, countsAs + "if."},
		"endif name in an if":            {"if a then|endifs = 1|endif", 2, countsAs + "endif."},
		"until name in a repeat":         {"repeat|untilNow = 1|until a", 2, countsAs + "until."},
		"case name in a selection":       {"selectCase a|case 1|caseX = 1|endSelect", 3, countsAs + "case."},
		"caseElse name in a selection":   {"selectCase a|case 1|caseElseX = 1|endSelect", 3, countsAs + "caseElse."},
		"endSelect name in a selection":  {"selectCase a|case 1|endSelected = 1|endSelect", 3, countsAs + "endSelect."},
		"repeat name anywhere":           {"repeatCount = 1", 1, countsAs + "repeat."},
		"selectCase name anywhere":       {"selectCases = 1", 1, countsAs + "selectCase."},
		"unclosed quote in an if header": {"if a == \"b then", 1, countsAs + "if."},
		"unclosed quote after else":      {"if a then|else x = \"b|endif", 2, countsAs + "else."},
		"if in capitals":                 {"IF a then|x = 1|endif", 1, upper},
		"if and a tab":                   {"if\ta then|endif", 1, off("if")},
		"if and a tab in an if":          {"if a then|if\tb then|endif|endif", 2, off("if")},
		"for and a tab":                  {"for\ti = 1 to 2|next i", 1, off("for")},
		"else and a tab":                 {"if a then|else\tx = 1|endif", 2, off("else")},
		"no-break space before endif":    {"if a then|\u00a0endif", 2, off("endif")},
		"next name after a form feed":    {"for i = 1 to 2|\fnextRun = 1|next i", 2, countsAs + "next."},
		"if name after a wide space":     {"if a then|\u3000iffy = 1|endif", 2, countsAs + "if."},
		"for name after an em space":     {"for i = 1 to 2|\u2003force = 1|next i", 2, countsAs + "for."},
		"definition end cannot be read":  {"defineFunctionStart(\"f\")|defineFunctionEnd(\"f\"|x = 1", 2, strings.Replace(unread, "%s", "defineFunctionEnd", 1)},
		"definition cannot be read":      {"defineFunctionStart(\"f\"|x = 1", 1, strings.Replace(unread, "%s", "defineFunctionStart", 1)},
		"definition with an open quote":  {"defineFunctionStart(\"f)|x = 1", 1, strings.Replace(unread, "%s", "defineFunctionStart", 1)},
		"definition with no end":         {"defineFunctionStart(\"f\")|x = 1", 1, noEnd},
		"end with no definition":         {"x = 1|defineFunctionEnd(x)", 2, noStart},
		"definition ends in a block":     {"defineFunctionStart(\"f\")|if a then|defineFunctionEnd(x)|endif", 3, noStart},
		"definition starts in a block":   {"if a then|defineFunctionStart(\"f\")|endif|defineFunctionEnd(x)", 4, noStart},
		"definition ends in the else":    {"if a then|defineFunctionStart(\"f\")|else|defineFunctionEnd(x)|endif", 4, noStart},
	} {
		t.Run(name, func(t *testing.T) {
			script := strings.ReplaceAll(tc.in, "|", "\r\n")
			got, notes, err := Format(script, DefaultIndent)
			want := []Note{{tc.line, tc.message + " The whole file keeps its indentation."}}
			if err != nil || got != script || !reflect.DeepEqual(notes, want) {
				t.Errorf("Format = %q, %v, %v; want %q, %v", got, notes, err, script, want)
			}
		})
	}
	for name, script := range map[string]string{
		"block names outside their blocks": "nextRun = 1|untilNow = 1|caseX = 1|endSelected = 1|endifs = 1|force = 1|iffy = 1|gotoLike = 1",
		"for and next names in an if":      "if a then|    force = 1|    nextRun = 1|    elseX = 1|endif",
		"if name in a for":                 "for i = 1 to 2|    iffy = 1|next i",
		"folded words":                     "FOR i = 1 to 2|    REPEAT|    UNTIL a|NEXT i",
		"tabs after words that need none":  "repeat\tx|until\ta|selectCase\ta|    case\t1|endSelect",
		"a closing word as a name":         "next = 1|endif = 1",
		"bare next":                        "for i = 1 to 2|next",
		"elseif stays a plain line":        "if a then|    elseif b then|endif",
		"definition named in text":         "x = \"defineFunctionStart\"|y = 1",
		"definition on one line":           "x = defineFunctionStart(\"f\") + defineFunctionEnd(1)|y = 1",
		"definition in a block":            "if a then|    defineFunctionStart(\"f\")|        x = 1|    defineFunctionEnd(x)|endif",
		"start inside a definition":        "defineFunctionStart(\"f\")|    defineFunctionStart(\"g\")|defineFunctionEnd(x)",
		"unclosed quote in a body":         "if a then|    x = \"b  |endif",
		"no-break space on its own":        "if a then|  \u00a0|endif",
	} {
		t.Run(name, func(t *testing.T) {
			script = strings.ReplaceAll(script, "|", "\r\n")
			unindented := strings.ReplaceAll(script, "\r\n    ", "\r\n")
			unindented = strings.ReplaceAll(unindented, "\r\n    ", "\r\n")
			got, notes, err := Format(unindented, DefaultIndent)
			if err != nil || got != script || notes != nil {
				t.Errorf("Format = %q, %v, %v; want %q", got, notes, err, script)
			}
		})
	}
	t.Run("a block line after a bare line feed", func(t *testing.T) {
		script := "x = 1\nif a then\r\ny = 1\r\nendif\r\n"
		got, notes, err := Format(script, DefaultIndent)
		want := []Note{{1, bareLineFeedNote}, {2, lineFeed + " The whole file keeps its indentation."}}
		if err != nil || got != script || !reflect.DeepEqual(notes, want) {
			t.Errorf("Format = %q, %v, %v; want %v", got, notes, err, want)
		}
	})
	t.Run("notes come in line order", func(t *testing.T) {
		_, notes, _ := Format("endif\r\nx = 1\ny = 1\r\n", DefaultIndent)
		if len(notes) != 2 || notes[0].Line != 1 || notes[1].Line != 2 {
			t.Errorf("notes = %v", notes)
		}
	})
	t.Run("a definition after a bare line feed", func(t *testing.T) {
		_, notes, _ := Format("x = 1\ndefineFunctionStart(\"f\")\r\ny = 1\r\ndefineFunctionEnd(y)\r\n", DefaultIndent)
		if len(notes) != 2 || notes[1].Line != 2 || !strings.HasPrefix(notes[1].Message, lineFeed) {
			t.Errorf("notes = %v", notes)
		}
	})
}

// A formatter with a fault must be caught before anything is written. Each
// case is the output such a formatter would give.
func TestTheGuaranteeRefusesABrokenLayout(t *testing.T) {
	for name, tc := range map[string]struct {
		in, out string
		line    int
	}{
		"closed-up digit line":       {"y = 1\r\n5( 3 )\r\n", "y = 1\r\n5(3)\r\n", 2},
		"respaced case line":         {"selectCase x\r\ncase a+1\r\nendSelect\r\n", "selectCase x\r\ncase a + 1\r\nendSelect\r\n", 2},
		"a gap no rule lists":        {"x=1\r\n", "x = 1\r\n", 1},
		"an indent of another space": {"x = 1\r\n", "\u00a0x = 1\r\n", 1},
		"an indented bare line feed": {"x = 1\ny = 2\r\n", "x = 1\n    y = 2\r\n", 2},
		"a changed letter":           {"x = 1\r\n", "y = 1\r\n", 1},
		"a letter lost at the end":   {"x = ab\r\n", "x = a\r\n", 1},
		"trimmed unclosed quote":     {"x = \"a  \r\n", "x = \"a\r\n", 1},
		"trimmed beside a line feed": {"x = 1 \ny = 2\r\n", "x = 1\ny = 2\r\n", 1},
		"a trimmed no-break space":   {"x = 1\u00a0\r\n", "x = 1\r\n", 1},
		"a lost line":                {"x = 1\r\n\r\ny = 2\r\n", "x = 1\r\ny = 2\r\n", 2},
		"an added line":              {"x = 1\r\n", "x = 1\r\n\r\n", 2},
		"another line end":           {"x = 1\r\n", "x = 1\n", 1},
		"trailing whitespace added":  {"x = 1\r\n", "x = 1 \r\n", 1},
	} {
		t.Run(name, func(t *testing.T) {
			got, _, err := formatWith(tc.in, func(string) string { return tc.out })
			failure, ok := err.(*GuaranteeError)
			if !ok || got != "" || failure.Line != tc.line {
				t.Errorf("formatWith = %q, %v; want a failure at line %d", got, err, tc.line)
			}
		})
	}
}

func TestTheGuaranteeRefusesALayoutThatDoesNotSettle(t *testing.T) {
	trimOne := func(text string) string { return strings.Replace(text, " \r\n", "\r\n", 1) }
	_, _, err := formatWith("x = 1\r\ny = 2   \r\n", trimOne)
	const want = "Formatting line 2 could change what the script does, so nothing was written. This is a fault in pcm-fmt, not in the script."
	if err == nil || err.Error() != want {
		t.Errorf("err = %v, want %q", err, want)
	}
}
