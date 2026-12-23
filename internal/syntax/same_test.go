package syntax

import "testing"

func TestFirstChangedStatement(t *testing.T) {
	for name, tc := range map[string]struct {
		before, after string
		line          int
	}{
		"nothing changed":                     {"x=1\r\n", "x=1\r\n", 0},
		"respaced assignment":                 {"x=1+2\r\n", "x = 1 + 2\r\n", 0},
		"respaced glued sign":                 {"x=-12\r\n", "x = -12\r\n", 0},
		"glued then split off":                {"if x==1then\r\nendif\r\n", "if x == 1 then\r\nendif\r\n", 0},
		"glued to and step split off":         {"for i=1to5step2\r\nnext i\r\n", "for i = 1 to 5 step 2\r\nnext i\r\n", 0},
		"reindented block":                    {"repeat\r\nx=1\r\nuntil x==1\r\n", "repeat\r\n    x=1\r\nuntil x==1\r\n", 0},
		"expression turned into a jump label": {"y=1\r\n5( 3 )\r\n", "y=1\r\n5(3)\r\n", 2},
		"respaced case line":                  {"selectCase x\r\ncase a+1\r\nendSelect\r\n", "selectCase x\r\ncase a + 1\r\nendSelect\r\n", 2},
		"tokens joined":                       {"x = a b\r\n", "x = ab\r\n", 1},
		"exponent closed up":                  {"x = 1e -5\r\n", "x = 1e-5\r\n", 1},
		// The header is cut inside the name either way, so the parts are the same.
		"name split where the header is cut": {"if x==strengthen\r\nendif\r\n", "if x==streng then\r\nendif\r\n", 0},
		"text after then changed":            {"if x then a b\r\nendif\r\n", "if x then ab\r\nendif\r\n", 1},
		"until condition changed":            {"repeat\r\nuntil a b\r\n", "repeat\r\nuntil ab\r\n", 2},
		"tab after if turned into nothing":   {"if\tx then\r\nendif\r\n", "ifx then\r\nendif\r\n", 1},
		"goto destination changed":           {"goto a b\r\n", "goto a  b\r\n", 1},
		"text in an unclosed quote changed":  {"x = \"a  b\r\n", "x = \"a b\r\n", 1},
		"statement lost at the end":          {"x=1\r\ny=2\r\n", "x=1\r\n", 2},
		"statement moved to another line":    {"x=1\r\n", "\r\nx=1\r\n", 1},
		"statement added":                    {"x=1\r\n", "x=1\r\ny=2\r\n", 2},
	} {
		t.Run(name, func(t *testing.T) {
			if got := FirstChangedStatement(tc.before, tc.after); got != tc.line {
				t.Errorf("FirstChangedStatement = %d, want %d", got, tc.line)
			}
		})
	}
}
