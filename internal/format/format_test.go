package format

import (
	"reflect"
	"slices"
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
		"every other gap stays":             {"if not  x then   //c\r\nendif\r\n", "if not  x then   //c\r\nendif\r\n"},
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

// Each case is one line, alone in its script.
func TestSpacing(t *testing.T) {
	for name, tc := range map[string]struct{ in, want string }{
		"an operator with one space":       {"foobar - 12", "foobar - 12"},
		"a glued minus":                    {"baz-12", "baz - 12"},
		"a minus glued on its right":       {"baz -12", "baz - 12"},
		"a glued plus":                     {"bax+12", "bax + 12"},
		"a sign after the assignment":      {"x=-12", "x = -12"},
		"a sign after an operator":         {"baz * -12", "baz * -12"},
		"an exponent on its own":           {"1e-12", "1e-12"},
		"an exponent as a value":           {"x=1e-12", "x = 1e-12"},
		"another exponent letter":          {"x=1D+5", "x = 1D+5"},
		"an operator after an exponent":    {"x=1e-5-2", "x = 1e-5 - 2"},
		"every operator":                   {"x=a+b*c/d**e<f", "x = a + b * c / d ** e < f"},
		"every comparison of two letters":  {"f(a==b,c<>d,e<=f,g>=h)", "f(a == b, c <> d, e <= f, g >= h)"},
		"tabs and several spaces":          {"x \t=a\t \t+   b", "x = a + b"},
		"the index of a target":            {"a[i+1]=2", "a[i + 1] = 2"},
		"a second index of a target":       {"a[1][i+1]=2", "a[1][i + 1] = 2"},
		"operators inside brackets":        {"f( a+b , (c-d ) )", "f(a + b, (c - d))"},
		"a no-break space in quotes":       {"x=\"a\u00a0b\"+c", "x = \"a\u00a0b\" + c"},
		"an operator in quotes":            {"x=\"a-b\"+c", "x = \"a-b\" + c"},
		"spaces around a word":             {"x=a   and  b  OR   c", "x = a and b OR c"},
		"a glued word":                     {"x=(a)and(b)", "x = (a)and(b)"},
		"a word glued on its left":         {"x=(a)and   b", "x = (a)and   b"},
		"a word glued on its right":        {"x=a   and(b)", "x = a   and(b)"},
		"a tab before a word":              {"x=a \t and  b", "x = a \t and  b"},
		"a tab after a word":               {"x=a  or\tb", "x = a  or\tb"},
		"a word before a not":              {"x=a  and   not b", "x = a and   not b"},
		"a word before a sign":             {"x=a  and   -b", "x = a  and   -b"},
		"the gap before a comment":         {"  x=1   // a-b", "x = 1   // a-b"},
		"an operator before a glued sign":  {"x=a==-1", "x = a==-1"},
		"a power before a sign":            {"x=2  **-3", "x = 2  **-3"},
		"an operator before a spaced sign": {"x=a*  - b", "x = a*  - b"},
		"a sign and a blank":               {"x=-  b", "x = -  b"},
		"a sign in a bracket":              {"x=(-5 )+f( -b)", "x = (-5 ) + f( -b)"},
		"an exponent in a bracket":         {"x=( 1e-5 )", "x = ( 1e-5 )"},
		"a not at the start":               {"x=not  b", "x = not  b"},
		"a not after an operator":          {"x=a==not b", "x = a ==not b"},
		"a digit-led name and a sign":      {"x=1e -5", "x = 1e -5"},
		"a digit-led name and a plus":      {"x=2.5d+ b", "x = 2.5d+ b"},
		"a minus after a whole exponent":   {"x=1e5-2", "x = 1e5 - 2"},
		"a digit-led name and a minus":     {"x=5foo-3", "x = 5foo - 3"},
		"a name of one exponent letter":    {"x=d-5", "x = d - 5"},
		"a digit-led name and a product":   {"x=1e*5", "x = 1e * 5"},
		"a blank before an index":          {"x=PX [1]", "x = PX [1]"},
		"blanks around a dot":              {"x=a . b-c", "x = a . b - c"},
		"a number that starts with a dot":  {"x=.5+1", "x = .5 + 1"},
		"an operator before such a number": {"x=a-.5", "x = a-.5"},

		"no space before a comma, one after": {"f(a ,b \t, c,  d,\te)", "f(a, b, c, d, e)"},
		"a comma before a sign":              {"f(a,-b ,  -c)", "f(a, -b, -c)"},
		"a comma before a not":               {"f(a,not b)", "f(a, not b)"},
		"a comma beside a signed exponent":   {"f( 1e-5 ,1e-5 )", "f( 1e-5 , 1e-5 )"},
		"a comma glued to a signed exponent": {"f(1e-5,  1e-5)", "f(1e-5, 1e-5)"},
		"a padded first argument":            {"max( 1e-5 ,2 )", "max( 1e-5 , 2)"},
		"a padded last argument":             {"max( 2 ,-5 )", "max(2, -5 )"},
		"a padded argument in the middle":    {"max( a ,  .5\t,b )", "max(a, .5\t, b)"},
		"a spaced exponent as an argument":   {"f( 1e -5 ,a )", "f( 1e -5 , a)"},
		"an argument that starts signed":     {"f( -5+a ,b )", "f( -5 + a, b)"},
		"a padded argument in a nested call": {"f( g( -5 ) ,a )", "f(g( -5 ), a)"},
		"a comma before a leading dot":       {"f(a,.5)", "f(a, .5)"},
		"a comma in a nested call":           {"f(g(a,b),c)", "f(g(a, b), c)"},
		"a comma in quotes":                  {"f(\"a ,b\" ,c)", "f(\"a ,b\", c)"},

		"padding in a group":                {"x=(\ta+b  )", "x = (a + b)"},
		"padding in nested groups":          {"x=( ( a ) )", "x = ((a))"},
		"padding in a call":                 {"f( a )", "f(a)"},
		"padding in a call of nothing":      {"f(  )", "f()"},
		"padding in an index":               {"x=a[ i ]", "x = a[i]"},
		"padding in the index of a target":  {"a[ i ] [ j ]=2", "a[i] [j] = 2"},
		"padding around quotes":             {"f( \" a \" )", "f(\" a \")"},
		"padding around a plain number":     {"x=( 5 )+( 1e5 )", "x = (5) + (1e5)"},
		"padding beside a not":              {"x=( not a )", "x = ( not a)"},
		"padding beside a not in a call":    {"f( NOT a )", "f( NOT a)"},
		"padding beside a sign":             {"x=( -a )", "x = ( -a)"},
		"padding beside a sign in an index": {"x=a[ -i ]", "x = a[ -i]"},
		"padding before a glued and":        {"x=( and(b) )", "x = ( and(b))"},

		"a signed exponent in a group":            {"x=( 1e-5 )", "x = ( 1e-5 )"},
		"a signed exponent in a call":             {"f( 1D+5 )", "f( 1D+5 )"},
		"a signed exponent in an index":           {"x=a[ 2.5e-5 ]", "x = a[ 2.5e-5 ]"},
		"a spaced exponent in a group":            {"x=( 1e -5 )", "x = ( 1e -5 )"},
		"a signed exponent and more":              {"x=( 1e-5*2 )", "x = (1e-5 * 2)"},
		"a sign and a number in a group":          {"x=(-5 )", "x = (-5 )"},
		"a sign and a number in a call":           {"f(+2.5 )", "f(+2.5 )"},
		"a sign and a number in an index":         {"x=a[- 5 ]", "x = a[- 5 ]"},
		"a sign and an exponent":                  {"x=(-1e-5 )", "x = (-1e-5 )"},
		"a sign and a sum":                        {"x=(-5+a )", "x = (-5 + a)"},
		"a leading dot in a group":                {"x=( .5 )+(.5 )", "x = ( .5 ) + (.5 )"},
		"a leading dot and more":                  {"x=( .5+a )", "x = ( .5 + a)"},
		"brackets that hold brackets of a number": {"x=( (-5 ) )", "x = ((-5 ))"},

		"a gap after a function name":    {"x=max \t(a)", "x = max(a)"},
		"a gap after a name with digits": {"f_1 (a)", "f_1(a)"},
		"a function definition":          {"defineFunctionStart (\"f\")\r\ndefineFunctionEnd (a)", "defineFunctionStart(\"f\")\r\ndefineFunctionEnd(a)"},
		"a gap after an attribute":       {"x=a.b (c)", "x = a.b (c)"},
		"a gap after a bracket":          {"x=(a) (b)", "x = (a) (b)"},
		"a gap after a call":             {"x=f (a) (b)", "x = f(a) (b)"},
		"a gap after quotes":             {"x=\"a\" (b)", "x = \"a\" (b)"},
		"a gap after a digit-led name":   {"x=5a (b)", "x = 5a (b)"},
		"a gap after a word":             {"x=a and  (b)", "x = a and (b)"},
		"a gap after a word that calls":  {"x=And (b)", "x = And (b)"},
		"a gap after not":                {"x=not (b)", "x = not (b)"},
	} {
		t.Run(name, func(t *testing.T) {
			got, notes, err := Format(tc.in, DefaultIndent)
			if err != nil || got != tc.want || notes != nil {
				t.Errorf("Format = %q, %v, %v; want %q", got, notes, err, tc.want)
			}
		})
	}
}

// Each case is one block header. Its block is closed around it.
func TestHeaderSpacing(t *testing.T) {
	for name, tc := range map[string]struct{ in, want string }{
		"then after a number":                 {"if x==1then", "if x == 1 then"},
		"then after a decimal":                {"if x>1.5then", "if x > 1.5 then"},
		"then after an exponent":              {"if x>1e-5then", "if x > 1e-5 then"},
		"then after a whole exponent":         {"if x>1e5then", "if x > 1e5 then"},
		"then after a quote":                  {"if x==\"a\"then", "if x == \"a\" then"},
		"then after a bracket":                {"if (x)then", "if (x) then"},
		"then after an index":                 {"if x[1]then", "if x[1] then"},
		"then inside a name":                  {"if x==strengthen", "if x == strengthen"},
		"then inside a name with a digit":     {"if x==a1then", "if x == a1then"},
		"then after a digit-led name":         {"if x==1athen", "if x == 1athen"},
		"several spaces and tabs before then": {"if x \t then", "if x then"},
		"no then":                             {"if   x==1", "if x == 1"},
		"several spaces after if":             {"if  \t x then", "if x then"},
		"a sign after if":                     {"if   -x>1 then", "if -x > 1 then"},
		"a not after if":                      {"if   not  x then", "if not  x then"},
		"words in an if":                      {"if a>1  and   b<2 then", "if a > 1 and b < 2 then"},
		"a comment after an if":               {"if x==1then   // y=1", "if x == 1 then   // y=1"},
		"until":                               {"until \t x>=1", "until x >= 1"},
		"selectCase":                          {"selectCase   x+1", "selectCase x + 1"},
		"a for":                               {"for i=1 to 5", "for i = 1 to 5"},
		"operators in a for":                  {"for   i=a+1   to\tb*2   step   c-1", "for i = a + 1 to b * 2 step c - 1"},
		"words in capitals":                   {"FOR i=1  TO  5  STEP  2", "FOR i = 1 TO 5 STEP 2"},
		"a signed end and step":               {"for i=5   to   -1   step   -1", "for i = 5 to -1 step -1"},
		"a signed start":                      {"for i=-1   to 1", "for i=-1 to 1"},
		"a signed start after a space":        {"for i  =  +1+a to 1", "for i  =  +1 + a to 1"},
		"a not as a start":                    {"for i=not a to 1", "for i=not a to 1"},
		"a start that begins with a dot":      {"for i=.5 to 1", "for i=.5 to 1"},
		"a signed exponent as a start":        {"for i=1e-5 to 1", "for i=1e-5 to 1"},
		"a spaced exponent as a start":        {"for i=1e -5 to 1", "for i=1e -5 to 1"},
		"a sum that starts with an exponent":  {"for i=1e-5+a to 1", "for i = 1e-5 + a to 1"},
		"a whole exponent as a start":         {"for i=1e5 to 1", "for i = 1e5 to 1"},
		"to and step glued to brackets":       {"for i=(1)to(5)step(2)", "for i = (1) to (5) step (2)"},
		"to and step glued on one side":       {"for i=(1)to   5   step(2)", "for i = (1) to 5 step (2)"},
		"to and step glued to numbers":        {"for i=1to5step2", "for i = 1 to 5 step 2"},
		"to and step after numbers":           {"for i=1.5to n+2step c", "for i = 1.5 to n + 2 step c"},
		"to and step before numbers":          {"for i=a to5 step2", "for i = a to 5 step 2"},
		"to and step glued to exponents":      {"for i=1e5to1e-3step1e-5", "for i = 1e5 to 1e-3 step 1e-5"},
		"to before a number with no digit":    {"for i=1to.5", "for i = 1 to .5"},
		"to and step glued to an index":       {"for i=a[1]to b[2]step c", "for i = a[1] to b[2] step c"},
		"to and step glued to calls":          {"for i=f(1)TO(5)+a STEP(2)", "for i = f(1) TO (5) + a STEP (2)"},
		"to and step glued to quotes":         {"for i=\"a\"to\"b\"step\"c\"", "for i = \"a\" to \"b\" step \"c\""},
		"to between a bracket and a sign":     {"for i=(1)to-1", "for i = (1) to -1"},
		"a signed start in brackets":          {"for i=-(1)to(5)", "for i=-(1) to (5)"},
		"a signed start before a glued to":    {"for i=-1to5", "for i=-1 to 5"},
		"an exponent start before a glued to": {"for i=1e-5to1", "for i=1e-5 to 1"},
		"to and step glued to a sign":         {"for i=1 to-1 step-1", "for i = 1 to -1 step -1"},

		"brackets and commas in an if":    {"if ( f (a ,b)>c[ 1 ] )then", "if (f(a, b) > c[1]) then"},
		"padding beside a not in an if":   {"if ( not a ) then", "if ( not a) then"},
		"a padded exponent in an if":      {"if x>( 1e-5 )then", "if x > ( 1e-5 ) then"},
		"a bracket after a word in an if": {"if a and  (b ) then", "if a and (b) then"},
		"brackets and commas in an until": {"until  f (a ,-b)", "until f(a, -b)"},
		"brackets in a selectCase":        {"selectCase  ( a+b )", "selectCase (a + b)"},
		"brackets in every slot of a for": {"for i=( a ) to f (b ,1)  step c[ 2 ]", "for i = (a) to f(b, 1) step c[2]"},
		"padding beside a glued to":       {"for i=( 1 )to( 5 )", "for i = (1) to (5)"},
		"a padded signed number in a for": {"for i=( -1 ) to (5 )", "for i = ( -1 ) to (5)"},
		"a signed start that calls":       {"for i=-f (a ,b) to 1", "for i=-f(a, b) to 1"},
	} {
		t.Run(name, func(t *testing.T) {
			before, after := "", "\r\nendif"
			switch strings.ToLower(tc.in[:3]) {
			case "for":
				after = "\r\nnext i"
			case "unt":
				before, after = "repeat\r\n", ""
			case "sel":
				after = "\r\nendSelect"
			}
			got, notes, err := Format(before+tc.in+after, DefaultIndent)
			if want := before + tc.want + after; err != nil || got != want || notes != nil {
				t.Errorf("Format = %q, %v, %v; want %q", got, notes, err, want)
			}
		})
	}
}

// One space goes after a next that closes a loop. The gap after a goto, and
// after a next with no loop to close, stays as written.
func TestTheGapAfterNext(t *testing.T) {
	for name, tc := range map[string]struct{ in, want string }{ // lines, joined with CR LF
		"spaces":                {"for i = 1 to 2|next   i", "for i = 1 to 2|next i"},
		"tabs":                  {"for i = 1 to 2|next\t \ti", "for i = 1 to 2|next i"},
		"one tab":               {"for i = 1 to 2|next\ti", "for i = 1 to 2|next i"},
		"in capitals":           {"for i = 1 to 2|NEXT  i   // c", "for i = 1 to 2|NEXT i   // c"},
		"a glued comment":       {"for i = 1 to 2|next  i//c", "for i = 1 to 2|next i //c"},
		"no index name":         {"for i = 1 to 2|next  //c", "for i = 1 to 2|next  //c"},
		"no open loop":          {"next   i", "next   i"},
		"a goto":                {"goto   5", "goto   5"},
		"a goto with a comment": {"goto \t5//c", "goto \t5 //c"},
	} {
		t.Run(name, func(t *testing.T) {
			crlf := strings.NewReplacer("|", "\r\n")
			got, _, err := Format(crlf.Replace(tc.in), DefaultIndent)
			if want := crlf.Replace(tc.want); err != nil || got != want {
				t.Errorf("Format = %q, %v; want %q", got, err, want)
			}
		})
	}
}

// A comment glued to a statement gets one space before it. A gap already there
// stays as written, and so does the comment.
func TestTheGapBeforeAComment(t *testing.T) {
	for name, tc := range map[string]struct{ in, want string }{ // lines, joined with CR LF
		"after a value":                 {"x=1//c", "x = 1 //c"},
		"after a lone name":             {"x//c", "x //c"},
		"after a sign and a number":     {"x=(-5 )//c", "x = (-5 ) //c"},
		"after a quote":                 {"x=\"a\"//\"b\"  +c", "x = \"a\" //\"b\"  +c"},
		"after a doubled quote":         {"x=\"a\"\"\"//c", "x = \"a\"\"\" //c"},
		"three slashes":                 {"x=1///c", "x = 1 ///c"},
		"a second comment mark":         {"x=1//a//b", "x = 1 //a//b"},
		"an empty comment":              {"x=1//  ", "x = 1 //"},
		"one space":                     {"x=1 //c", "x = 1 //c"},
		"several spaces":                {"x=1   //c", "x = 1   //c"},
		"a tab":                         {"x=1\t//c", "x = 1\t//c"},
		"a comment-only line":           {"//c", "//c"},
		"an if block":                   {"if a//c|else//c|endif//c", "if a //c|else //c|endif //c"},
		"after then":                    {"if a==1then//c|endif", "if a == 1 then //c|endif"},
		"then inside a name":            {"if a==strengthen//c|endif", "if a == strengthen //c|endif"},
		"a loop":                        {"for i=-1 to 5//c|next i//c", "for i=-1 to 5 //c|next i //c"},
		"a bare next":                   {"for i=1 to 5|next//c", "for i = 1 to 5|next //c"},
		"a repeat":                      {"repeat//c|until a//c", "repeat //c|until a //c"},
		"a selection":                   {"selectCase a//c|case 1//c|caseElse//c|endSelect//c", "selectCase a //c|    case 1//c|    caseElse //c|endSelect //c"},
		"jump labels":                   {"b://c|b2:   //c", "b: //c|b2:   //c"},
		"lines that start with a digit": {"5//c|5(a+b)//c|5x=1//c|  12//c|5:  //c", "5//c|5(a+b)//c|5x=1//c|12//c|5:  //c"},
		"a goto":                        {"goto 5//c", "goto 5 //c"},
		"a miscased word as a name":     {"if a|ELSE//c|endif", "if a|    ELSE //c|endif"},
	} {
		t.Run(name, func(t *testing.T) {
			crlf := strings.NewReplacer("|", "\r\n")
			got, _, err := Format(crlf.Replace(tc.in), DefaultIndent)
			if want := crlf.Replace(tc.want); err != nil || got != want {
				t.Errorf("Format = %q, %v; want %q", got, err, want)
			}
		})
	}
	// These lines keep every gap, and the lack of one.
	for name, script := range map[string]string{
		"a line that does not parse":      "x=a$b//c",
		"text after a closing word":       "if a|endif b//c|x = 1",
		"a goto name":                     "gotoLike=1//c",
		"a line that starts with a digit": "5( 3 )//c",
		"a tab after if":                  "if\ta//c|endif",
		"a block word as a name":          "if=1//c",
		"two signs glued to the =":        "x=--b//c",
		"a no-break space":                "x=1\u00a0//c",
		"a comment mark in quotes":        "x=\"http://foo\"",
		"a later mark after a cut quote":  "x=\"a//b\"//c",
		"beside a bare line feed":         "x=1//c\ny=1//c",
	} {
		t.Run(name, func(t *testing.T) {
			script = strings.ReplaceAll(script, "|", "\r\n")
			if got, notes, err := Format(script, DefaultIndent); err != nil || got != script || len(notes) == 0 {
				t.Errorf("Format = %q, %v, %v; want %q and a note", got, notes, err, script)
			}
		})
	}
}

// A line whose whole interior is left alone keeps every gap between its
// tokens. It is still indented and trimmed, except after an unclosed quote.
func TestLinesLeftAlone(t *testing.T) {
	const (
		kept      = " The spacing inside it is left as written."
		noParse   = "This line cannot be read in full, or a gap in it holds something other than spaces and tabs." + kept
		openQuote = "This line ends inside a quote." + kept + " So is the whitespace at its end."
		digit     = "This line starts with a digit, so without its spaces it could become a jump label." + kept
		blocks    = " The whole file keeps its indentation."
	)
	prefix := func(word string) string {
		article := "a "
		if word == "until" || word == "endSelect" {
			article = "an "
		}
		return "CALYPSO may read this line as " + article + word + " line, because it starts with " + word + "." + kept
	}
	tab := func(word, reads string) string {
		return "The tab after this " + word + " may stop the line from being a " + reads + "." + kept
	}
	glued := func(word string) string {
		return "With a space after it, the " + word + " at the start of this line could become a statement word." + kept
	}
	for name, tc := range map[string]struct {
		in, want string // lines, joined with CR LF
		notes    []Note
	}{
		"an expression that does not parse": {"if a then|x=b+c +  |endif", "if a then|    x=b+c +|endif", []Note{{2, noParse}}},
		"no form at all":                    {"a=b=c", "a=b=c", []Note{{1, noParse}}},
		"a name with a dollar sign":         {"x=a$b+1", "x=a$b+1", []Note{{1, noParse}}},
		"text after a closing word":         {"if a then|endif b+c", "if a then|endif b+c", []Note{{2, noParse}}},
		"a header that does not parse":      {"if a+ then|endif", "if a+ then|endif", []Note{{1, noParse}}},
		"two signs glued to the =":          {"x=--b", "x=--b", []Note{{1, "Two signs follow the = of this line, and with a space before them they could read as one operator." + kept}}},
		"a for with nothing after it":       {"for", "for", []Note{{1, "CALYPSO may not read this line as the for it looks like, because of what comes before or after the word." + blocks}, {1, noParse}}},
		"a for split inside a name":         {"for i=1ton|next i", "for i=1ton|next i", []Note{{1, noParse}}},
		"a step inside a name":              {"for i=1 to maxSteps|next i", "for i=1 to maxSteps|next i", []Note{{1, noParse}}},
		"text after caseElse":               {"selectCase a|caseElse b|endSelect", "selectCase a|    caseElse b|endSelect", []Note{{2, noParse}}},
		"a no-break space in a gap":         {"x=\u00a0a+b", "x=\u00a0a+b", []Note{{1, noParse}}},
		"a no-break space in a header":      {"if a\u00a0== b then|endif", "if a\u00a0== b then|endif", []Note{{1, noParse}}},
		"a no-break space at the end":       {"x=1 \u00a0 ", "x=1 \u00a0", []Note{{1, noParse}}},
		"an unclosed quote":                 {"if a then|x=b+\"c  |endif", "if a then|    x=b+\"c  |endif", []Note{{2, openQuote}}},
		"a comment cut inside quotes":       {"x=\"http://foo\"  |y=1 ", "x=\"http://foo\"  |y = 1", []Note{{1, openQuote}}},
		"a line that starts with a digit":   {"5( 3 )", "5( 3 )", []Note{{1, digit}}},
		"a sum that starts with a digit":    {"5 +a", "5 +a", []Note{{1, digit}}},
		"a goto name":                       {"gotoLike=1", "gotoLike=1", []Note{{1, prefix("goto")}}},
		"a goto name in capitals":           {"GOTOX=1", "GOTOX=1", []Note{{1, prefix("goto")}}},
		"goto itself as a name":             {"goto=1", "goto=1", []Note{{1, prefix("goto")}}},
		"a goto call":                       {"gotoLike(a+b)", "gotoLike(a+b)", []Note{{1, prefix("goto")}}},
		"a repeat name":                     {"repeatCount=1", "repeatCount=1", []Note{{1, "CALYPSO may count this line as a block line, because it starts with repeat." + blocks}, {1, prefix("repeat")}}},
		"a selectCase name":                 {"SelectCases=1", "SelectCases=1", []Note{{1, "CALYPSO may count this line as a block line, because it starts with selectCase." + blocks}, {1, prefix("selectCase")}}},
		"a next name in a for":              {"for i = 1 to 2|nextRun=1|x=1|next i", "for i = 1 to 2|nextRun=1|x = 1|next i", []Note{{2, "CALYPSO may count this line as a block line, because it starts with next." + blocks}, {2, prefix("next")}}},
		"block names when a block is open": {"untilNow=1|caseX=1|EndSelected=1|nextRun=1|endifs=1|if a then", "untilNow=1|caseX=1|EndSelected=1|nextRun=1|endifs = 1|if a then", []Note{
			{1, prefix("until")}, {2, prefix("case")}, {3, prefix("endSelect")}, {4, prefix("next")}, {6, "This if block has no endif line." + blocks}}},
		"a tab after if":     {"if\ta+b then|endif", "if\ta+b then|endif", []Note{{1, "CALYPSO may not read this line as the if it looks like, because of what comes before or after the word." + blocks}, {1, tab("if", "condition")}}},
		"a tab after for":    {"for\ti=1 to 2|next i", "for\ti=1 to 2|next i", []Note{{1, "CALYPSO may not read this line as the for it looks like, because of what comes before or after the word." + blocks}, {1, tab("for", "loop")}}},
		"if as a name":       {"if=1", "if=1", []Note{{1, glued("if")}}},
		"if before a minus":  {"IF-1", "IF-1", []Note{{1, glued("IF")}}},
		"for as a name":      {"for=1", "for=1", []Note{{1, glued("for")}}},
		"elseif as a name":   {"elseif=1", "elseif=1", []Note{{1, glued("elseif")}}},
		"else as a name":     {"if a then|else=1|endif", "if a then|    else=1|endif", []Note{{2, glued("else")}}},
		"next before a plus": {"next+1", "next+1", []Note{{1, glued("next")}}},
	} {
		t.Run(name, func(t *testing.T) {
			crlf := strings.NewReplacer("|", "\r\n")
			got, notes, err := Format(crlf.Replace(tc.in), DefaultIndent)
			if want := crlf.Replace(tc.want); err != nil || got != want || !reflect.DeepEqual(notes, tc.notes) {
				t.Errorf("Format = %q, %v, %v; want %q, %v", got, notes, err, want, tc.notes)
			}
		})
	}
	for name, script := range map[string]string{
		"a case line":             "selectCase a|    case a+b +|    case|    case\ta+b|endSelect",
		"jump labels":             "5|5(a+b)|10-a|gotoLike:|goto 5",
		"beside a bare line feed": "x=a+\ny=1",
	} {
		t.Run(name+" without a note", func(t *testing.T) {
			script = strings.ReplaceAll(script, "|", "\r\n")
			got, notes, err := Format(script, DefaultIndent)
			notes = slices.DeleteFunc(notes, func(n Note) bool { return n.Message == bareLineFeedNote })
			if err != nil || got != script || len(notes) != 0 {
				t.Errorf("Format = %q, %v, %v; want %q", got, notes, err, script)
			}
		})
	}
	t.Run("block names in a file that passes the block check", func(t *testing.T) {
		const in = "nextRun=1\r\nuntilNow=1\r\ncaseX=1\r\nendSelected=1\r\niffy=1\r\nforce=1"
		if got, notes, err := Format(in, DefaultIndent); err != nil || got != strings.ReplaceAll(in, "=", " = ") || notes != nil {
			t.Errorf("Format = %q, %v, %v", got, notes, err)
		}
	})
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

// blockNotes returns the notes of the block check. The other notes on the same
// scripts are under test in TestLinesLeftAlone.
func blockNotes(notes []Note) []Note {
	var kept []Note
	for _, note := range notes {
		if strings.HasSuffix(note.Message, "The whole file keeps its indentation.") {
			kept = append(kept, note)
		}
	}
	return kept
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
			if notes = blockNotes(notes); err != nil || got != script || !reflect.DeepEqual(notes, want) {
				t.Errorf("Format = %q, %v, %v; want %q, %v", got, notes, err, script, want)
			}
		})
	}
	for name, script := range map[string]string{
		"block names outside their blocks": "nextRun = 1|untilNow = 1|caseX = 1|endSelected = 1|endifs = 1|force = 1|iffy = 1|gotoLike = 1",
		"for and next names in an if":      "if a then|    force = 1|    nextRun = 1|    elseX = 1|endif",
		"if name in a for":                 "for i = 1 to 2|    iffy = 1|next i",
		"folded words":                     "FOR i = 1 to 2|    REPEAT|    UNTIL a|NEXT i",
		"tabs after words that need none":  "repeat\tx|until a|selectCase a|    case\t1|endSelect",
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
			unindented := strings.NewReplacer("until ", "until\t", "selectCase ", "selectCase\t").Replace(script)
			unindented = strings.ReplaceAll(unindented, "\r\n    ", "\r\n")
			unindented = strings.ReplaceAll(unindented, "\r\n    ", "\r\n")
			got, notes, err := Format(unindented, DefaultIndent)
			if notes = blockNotes(notes); err != nil || got != script || notes != nil {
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
		"closed-up digit line":        {"y = 1\r\n5( 3 )\r\n", "y = 1\r\n5(3)\r\n", 2},
		"respaced case line":          {"selectCase x\r\ncase a+1\r\nendSelect\r\n", "selectCase x\r\ncase a + 1\r\nendSelect\r\n", 2},
		"a closed-up exponent":        {"x = ( 1e-5 )\r\n", "x = (1e-5)\r\n", 1},
		"a closed-up not":             {"x = ( not a)\r\n", "x = (not a)\r\n", 1},
		"a closed-up attribute call":  {"x = a.b (c)\r\n", "x = a.b(c)\r\n", 1},
		"a padded bracket":            {"x = f(1)\r\n", "x = f( 1)\r\n", 1},
		"a closed-up signed argument": {"f(1e-5 , 2)\r\n", "f(1e-5, 2)\r\n", 1},
		"a comma with no space":       {"f(a, b)\r\n", "f(a,b)\r\n", 1},
		"a spaced sign":               {"x = a*  -b\r\n", "x = a * -b\r\n", 1},
		"a tab beside an operator":    {"x=1\r\n", "x\t=\t1\r\n", 1},
		"a gap closed up":             {"x = 1\r\n", "x=1\r\n", 1},
		"a name changed at a gap":     {"x=1\r\n", "y = 1\r\n", 1},
		"a split logical word":        {"x = (a)and(b)\r\n", "x = (a) and (b)\r\n", 1},
		"a split name in an if line":  {"if a == strengthen\r\nendif\r\n", "if a == streng then\r\nendif\r\n", 1},
		"a closed-up then":            {"if a == 1 then\r\nendif\r\n", "if a == 1then\r\nendif\r\n", 1},
		"a split name in a for line":  {"for i = 1 to maxSteps\r\nnext i\r\n", "for i = 1 to max Steps\r\nnext i\r\n", 1},
		"a closed-up to":              {"for i = 1 to 5\r\nnext i\r\n", "for i = 1to 5\r\nnext i\r\n", 1},
		"a spaced signed start":       {"for i=-1 to 5\r\nnext i\r\n", "for i = -1 to 5\r\nnext i\r\n", 1},
		"a tab before a comment":      {"x = 1//c\r\n", "x = 1\t//c\r\n", 1},
		"a wider comment gap":         {"x = 1 //c\r\n", "x = 1  //c\r\n", 1},
		"a respaced comment tab":      {"x = 1\t//c\r\n", "x = 1 //c\r\n", 1},
		"a closed-up comment":         {"x = 1 //c\r\n", "x = 1//c\r\n", 1},
		"a space inside a comment":    {"x = 1//c\r\n", "x = 1 // c\r\n", 1},
		"a comment gap after a case":  {"selectCase x\r\ncase 1//c\r\nendSelect\r\n", "selectCase x\r\ncase 1 //c\r\nendSelect\r\n", 2},
		"a comment gap after a digit": {"5x=1//c\r\n", "5x=1 //c\r\n", 1},
		"a comment gap in quotes":     {"x = \"a//b\"\r\n", "x = \"a //b\"\r\n", 1},
		"an indent of another space":  {"x = 1\r\n", "\u00a0x = 1\r\n", 1},
		"an indented bare line feed":  {"x = 1\ny = 2\r\n", "x = 1\n    y = 2\r\n", 2},
		"a changed letter":            {"x = 1\r\n", "y = 1\r\n", 1},
		"a letter lost at the end":    {"x = ab\r\n", "x = a\r\n", 1},
		"trimmed unclosed quote":      {"x = \"a  \r\n", "x = \"a\r\n", 1},
		"trimmed beside a line feed":  {"x = 1 \ny = 2\r\n", "x = 1\ny = 2\r\n", 1},
		"a trimmed no-break space":    {"x = 1\u00a0\r\n", "x = 1\r\n", 1},
		"a lost line":                 {"x = 1\r\n\r\ny = 2\r\n", "x = 1\r\ny = 2\r\n", 2},
		"an added line":               {"x = 1\r\n", "x = 1\r\n\r\n", 2},
		"another line end":            {"x = 1\r\n", "x = 1\n", 1},
		"trailing whitespace added":   {"x = 1\r\n", "x = 1 \r\n", 1},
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
