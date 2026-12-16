package lint

import (
	"fmt"
	"testing"
)

func TestCasePartsAnalyze(t *testing.T) {
	missingIs := func(line int, part, fix string) Finding {
		return Finding{line, Error, fmt.Sprintf("This case match %s starts with a comparison operator but has no is, so it is not written as a comparison. Write it as %s.", part, fix), CheckCaseComparisonWithoutIs}
	}
	quotedComma := func(line int, literal string) Finding {
		return Finding{line, Warning, fmt.Sprintf("The quoted text %s in this case's match list holds a comma, which separates two matches when quoted characters are counted. Put the text in a parameter before the selectCase, as in text = %s, and match the parameter.", literal, literal), CheckQuotedCommaInCase}
	}
	selection := func(caseLine string) string {
		return "selectCase x\n" + caseLine + "\ny = 1\nendSelect"
	}
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{"a comparison without is", selection("case >= 5"), []Finding{missingIs(2, ">= 5", "is >= 5")}},
		{"a lone = is fixed to ==", selection("case = 3"), []Finding{missingIs(2, "= 3", "is == 3")}},
		{"a == keeps its spelling", selection("case == 3"), []Finding{missingIs(2, "== 3", "is == 3")}},
		{"a later part", selection("case 1, >5"), []Finding{missingIs(2, ">5", "is >5")}},
		{"one finding per case line", selection("case > 1, < 9"), []Finding{missingIs(2, "> 1", "is > 1")}},
		{"an is comparison", selection("case is >= 5"), nil},
		{"an is comparison in capitals", selection("case IS <> 0"), nil},
		{"a quoted operator", selection(`case "<5"`), nil},
		{"a merged pair keeps quirk 44", selection("case >< 3"), []Finding{
			{2, Error, "The operator characters >< are written together, and PCM has no >< operator. To test that two values differ, write <>.", CheckMergedOperator},
		}},
		{"a quoted comma", selection(`case "a,b"`), []Finding{quotedComma(2, `"a,b"`)}},
		{"a quoted comma in a later part", selection(`case 1, "a,b"`), []Finding{quotedComma(2, `"a,b"`)}},
		{"one quoted comma per case line", selection(`case "a,b", "c,d"`), []Finding{quotedComma(2, `"a,b"`)}},
		{"a doubled quote stays in the literal", selection(`case "say ""a,b"""`), []Finding{quotedComma(2, `"say ""a,b"""`)}},
		{"a quoted comma inside a call", selection(`case len("a,b")`), []Finding{quotedComma(2, `"a,b"`)}},
		{"quoted matches without a comma", selection(`case "a", "b"`), nil},
		{"a quoted comma beside a missing is", selection(`case "a,b", >= 5`), []Finding{
			missingIs(2, ">= 5", "is >= 5"),
			quotedComma(2, `"a,b"`),
		}},
		{"a quoted comma outside a selection", `label = "a,b"`, nil},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, _ := Analyze(test.source, Options{})
			checkFindings(t, got, test.want)
		})
	}
}
