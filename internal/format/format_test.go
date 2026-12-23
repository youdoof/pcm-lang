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
		"after a case":                      {"selectCase x\r\ncase a+1  \r\nendSelect\r\n", "selectCase x\r\ncase a+1\r\nendSelect\r\n"},
		"after a jump label":                {"5 \r\n", "5\r\n"},
		"on a last line with no line end":   {"x = 1  ", "x = 1"},
		"with carriage returns alone":       {"x = 1 \ry = 2 \r", "x = 1\ry = 2\r"},
		"mixed line ends":                   {"x = 1 \ry = 2 \r\n", "x = 1\ry = 2\r\n"},
		"inside closed quotes":              {"x = \"a  \" \r\n", "x = \"a  \"\r\n"},
		"after an unclosed quote":           {"x = \"a  \r\ny = 1 \r\n", "x = \"a  \r\ny = 1\r\n"},
		"after a comment cut inside quotes": {"x = \"http://foo\"  \r\n", "x = \"http://foo\"  \r\n"},
		"stops at a no-break space":         {"x = 1 \u00a0 \r\n", "x = 1 \u00a0\r\n"},
		"every other gap stays":             {"  if\tx==1   then //c\r\n\tendif\r\n", "  if\tx==1   then //c\r\n\tendif\r\n"},
		"empty file":                        {"", ""},
	} {
		t.Run(name, func(t *testing.T) {
			got, notes, err := Format(tc.in)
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
			got, notes, err := Format(tc.in)
			if want := []Note{{tc.line, message}}; err != nil || got != tc.want || !reflect.DeepEqual(notes, want) {
				t.Errorf("Format = %q, %v, %v; want %q, %v", got, notes, err, tc.want, want)
			}
		})
	}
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
		"indentation":                {"x = 1\r\n", "  x = 1\r\n", 1},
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
