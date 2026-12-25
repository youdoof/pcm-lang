package syntax

import (
	"fmt"
	"strings"
	"testing"
)

// parseLine parses one line and returns its statement. A case line, a closer
// or an else needs the block it belongs to, so opener lines may come first.
func parseLine(line string, openers ...string) *Stmt {
	tree, _ := Parse(strings.Join(append(openers, line), "\r\n"))
	stmts := flatten(tree.Stmts)
	return &stmts[len(stmts)-1]
}

// showTokens writes each token as text@offset, with its role when it has one.
func showTokens(tokens []Token) string {
	parts := make([]string, len(tokens))
	for i, token := range tokens {
		parts[i] = fmt.Sprintf("%s@%d", token.Text, token.Pos)
		if token.Role != "" {
			parts[i] += ":" + string(token.Role)
		}
	}
	return strings.Join(parts, " ")
}

type tokenCase struct {
	line    string
	want    string
	openers []string
}

func checkTokens(t *testing.T, tests []tokenCase) {
	t.Helper()
	for _, test := range tests {
		t.Run(test.line, func(t *testing.T) {
			stmt := parseLine(test.line, test.openers...)
			if got := showTokens(stmt.Tokens); got != test.want {
				t.Errorf("\n got %s\nwant %s", got, test.want)
			}
			for _, token := range stmt.Tokens {
				if !strings.HasPrefix(test.line[token.Pos:], token.Text) {
					t.Errorf("token %q is not at offset %d", token.Text, token.Pos)
				}
			}
		})
	}
}

func TestCommandTokens(t *testing.T) {
	checkTokens(t, []tokenCase{
		{line: "x=-12", want: "x@0 =@1:assignment -@2:sign 12@3"},
		{line: "\t x =+a // = b", want: "x@2 =@4:assignment +@5:sign a@6"},
		{line: "baz -12", want: "baz@0 -@4:operator 12@5"},
		{line: "a* -b**c/d", want: "a@0 *@1:operator -@3:sign b@4 **@5:operator c@7 /@8:operator d@9"},
		{line: "f=a==-1", want: "f@0 =@1:assignment a@2 ==@3:operator -@5:sign 1@6"},
	})
}

func TestTokenRoles(t *testing.T) {
	checkTokens(t, []tokenCase{
		{line: "a and not b OR c", want: "a@0 and@2:logical word not@6:not b@10 OR@12:logical word c@15"},
		{line: "f (a,-1, (b))", want: "f@0 (@2:call open a@3 ,@4:call comma -@5:sign 1@6 ,@7:call comma (@9:group open b@10 )@11:group close )@12:call close"},
		{line: "f()", want: "f@0 (@1:call open )@2:call close"},
		{line: "x = PX [1].y", want: "x@0 =@2:assignment PX@4 [@7:index open 1@8 ]@9:index close .@10 y@11"},
		{line: "a[i+1][2]=.5", want: "a@0 [@1:index open i@2 +@3:operator 1@4 ]@5:index close [@6:index open 2@7 ]@8:index close =@9:assignment .@10 5@11"},
		{line: "x=1e-5-2", want: "x@0 =@1:assignment 1e@2 -@4:exponent sign 5@5 -@6:operator 2@7"},
		{line: "x=1e -5", want: "x@0 =@1:assignment 1e@2 -@5:operator 5@6"},
	})
}

func TestHeaderTokens(t *testing.T) {
	inSelect := []string{"selectCase x"}
	checkTokens(t, []tokenCase{
		{line: "  if x==1then", want: "if@2:keyword x@5 ==@6:operator 1@8 then@9:keyword"},
		{line: "IF  (x) then", want: "IF@0:keyword (@4:group open x@5 )@6:group close then@8:keyword"},
		{line: "if x == strengthen", want: "if@0:keyword x@3 ==@5:operator streng@8 then@14:keyword"},
		{line: "if x", want: "if@0:keyword x@3"},
		{line: "until  f(1)", want: "until@0:keyword f@7 (@8:call open 1@9 )@10:call close"},
		{line: "selectCase\tx", want: "selectCase@0:keyword x@11"},
		{line: "for i=-1 to 1", want: "for@0:keyword i@4 =@5:assignment -@6:sign 1@7 to@9:keyword 1@12"},
		{line: "for i=1to 5", want: "for@0:keyword i@4 =@5:assignment 1@6 to@7:keyword 5@10"},
		{line: " for  i = 1 TO 5step -2 // x", want: "for@1:keyword i@6 =@8:assignment 1@10 TO@12:keyword 5@15 step@16:keyword -@21:sign 2@22"},
		{line: "else", want: "else@0:keyword"},
		{line: " endif", want: "endif@1:keyword"},
		{line: "repeat", want: "repeat@0:keyword"},
		{line: "next  i", want: "next@0:keyword i@6"},
		{line: "next", want: "next@0:keyword"},
		{line: "endSelect", want: "endSelect@0:keyword"},
		{line: "goto  a-b", want: "goto@0:keyword a-b@6"},
		{line: " 10-a", want: "10-a@1"},
		{line: "done :", want: "done@0 :@5"},
		{line: "case a+1,\"b,c\" , 2", openers: inSelect, want: "case@0:keyword a@5 +@6:operator 1@7 ,@8:match comma \"b,c\"@9 ,@15:match comma 2@17"},
		{line: "case 1 to -2", openers: inSelect, want: "case@0:keyword 1@5 to@7:keyword -@10:sign 2@11"},
		{line: "case 3, is  >= n", openers: inSelect, want: "case@0:keyword 3@5 ,@6:match comma is@8:keyword >=@12:operator n@15"},
		{line: "caseElse", openers: inSelect, want: "caseElse@0:keyword"},
	})
}

func TestFullyParsed(t *testing.T) {
	tests := []struct {
		line    string
		want    bool
		openers []string
	}{
		{line: "x = f(1)", want: true},
		{line: "f(1)", want: true},
		{line: "x = 1 +"},
		{line: "x ="},
		{line: "a[1 +] = 2"},
		{line: "a[1][2 +] = 2"},
		{line: "a$b = 1"},
		{line: "x = a$b"},
		{line: "a == b"},
		{line: "a = b = c"},
		{line: "f(x) = 1"},
		{line: `x = "http://foo"`},

		// Not degraded, or not in a way that says so, but a slot has no tree.
		{line: "if x then", want: true},
		{line: "if x + then"},
		{line: "if a$b then"},
		{line: "if x == 1 then y = 2"},
		{line: `if x == "then"`},
		{line: "if then"},
		{line: "until x", want: true, openers: []string{"repeat"}},
		{line: "until x +", openers: []string{"repeat"}},
		{line: "until", openers: []string{"repeat"}},
		{line: "selectCase x", want: true},
		{line: "selectCase"},
		{line: "case a + b, 1 to 2, is > 3", want: true, openers: []string{"selectCase x"}},
		{line: "case a ++ b", openers: []string{"selectCase x"}},
		{line: "case 1, 2 to b +", openers: []string{"selectCase x"}},
		{line: "case", openers: []string{"selectCase x"}},
		{line: "case 1"},
		{line: "case 1,, 2", openers: []string{"selectCase x"}},
		{line: "case 1,", openers: []string{"selectCase x"}},
		{line: "case ,1", openers: []string{"selectCase x"}},

		// Degraded, but the line itself is fine.
		{line: "for i = 1 to 5", want: true},
		{line: "repeat", want: true},
		{line: "endif", want: true},
		{line: "next i", want: true},
		{line: "y = 1", want: true, openers: []string{"selectCase x"}},

		// A for header is judged by where its split lands, too.
		{line: "for i=-1 to 1", want: true},
		{line: "for i = 1 to 5 step 2", want: true},
		{line: "for i = auto 5"},
		{line: "for i = 1 to maxSteps"},
		{line: "for i = 1 to a$b"},
		{line: "for i = 1"},
		{line: "for i step 1 to 5"},
		{line: "for i=1to 5", want: true},
		{line: "for i=1ton"},

		// Text the statement drops.
		{line: "endif x"},
		{line: "else x"},
		{line: "endSelect x"},
		{line: "caseElse x", openers: []string{"selectCase x"}},
		{line: "repeat until x"},
		{line: "next i + 1"},
		{line: "next a$b", openers: []string{"for i = 1 to 5"}},
		{line: "goto a", want: true},
		{line: "goto a b"},
		{line: "goto"},
		{line: "elseif x"},
		{line: "10", want: true},
		{line: "aȺ", want: true}, // one byte longer in lower case

		// Only a space or a tab is a gap.
		{line: "x =\u00a0"},
		{line: "\u00a0x = 1"},
		{line: "x = 1\u00a0// note"},
		{line: "if x\u00a0then"},
		{line: "\t x = 1 \t// note", want: true},
	}
	for _, test := range tests {
		t.Run(test.line, func(t *testing.T) {
			stmt := parseLine(test.line, test.openers...)
			if stmt.FullyParsed != test.want {
				t.Errorf("got %v, want %v, tokens %s", stmt.FullyParsed, test.want, showTokens(stmt.Tokens))
			}
			if stmt.FullyParsed && stmt.Tokens == nil {
				t.Error("a fully parsed line has no tokens")
			}
		})
	}
}

// A line with a part that has no tree gives no tokens at all, so no caller
// reads half a line.
func TestNoTokensWithoutTrees(t *testing.T) {
	for _, line := range []string{"x = 1 +", "if x == 1 then y = 2", "for i = 1 to 5 +", "next i + 1", "x = 1\u00a0"} {
		if got := parseLine(line).Tokens; got != nil {
			t.Errorf("%q gives tokens %s", line, showTokens(got))
		}
	}
}

// ẞ is a byte longer than its lower case, which moves the parser's to cut
// off the written to. Such a line gives no tokens rather than wrong ones.
func TestNoTokensForAMiscutKeyword(t *testing.T) {
	for _, line := range []string{"for ẞ = 12 to(5)", "for ẞẞ = 12   to(5)", "case ẞ + 12 to(5)"} {
		if stmt := parseLine(line, "selectCase x"); stmt.Tokens != nil || stmt.FullyParsed {
			t.Errorf("%q gives tokens %s", line, showTokens(stmt.Tokens))
		}
	}
}

// The text around a case line's to, and after its is, is parsed as written: a
// no-break space there is part of a name, not a blank.
func TestCasePartKeepsANoBreakSpace(t *testing.T) {
	for line, name := range map[string]string{"case 1 to \u00a0b": "\u00a0b", "case b\u00a0to 5": "b\u00a0"} {
		part := parseLine(line, "selectCase x").Parts[0]
		if got := part.Exprs(); got[0].Text != name && got[1].Text != name {
			t.Errorf("%q reads %q and %q, want the name %q", line, got[0], got[1], name)
		}
	}
	if part := parseLine("case is \u00a0> 3", "selectCase x").Parts[0]; part.Parsed() {
		t.Error("an is with a no-break space before its operator has a tree")
	}
}
