package lint

import (
	"fmt"
	"testing"
)

// Quirk 68: the if family (if, then, else, endif) is read only in exact
// lower case, while the other block words fold case (SRC-CLS-26,
// SRC-CLS-27). A miscased word of the family is named; a miscased if
// opener never pairs. Each case pins the source's full findings.
func TestMiscasedIfWordsAnalyze(t *testing.T) {
	endifWord := func(line int, word string) Finding {
		return Finding{line, Warning, fmt.Sprintf("This %s is not read as endif: if, then, else and endif are recognized only in lower case, so it closes no block. Write endif.", word), CheckMiscasedIfWord}
	}
	elseWord := func(line int, word string) Finding {
		return Finding{line, Warning, fmt.Sprintf("This %s is not read as else: if, then, else and endif are recognized only in lower case, so it starts no else branch. Write else.", word), CheckMiscasedIfWord}
	}
	thenWord := func(line int, word string) Finding {
		return Finding{line, Warning, fmt.Sprintf("This %s is not read as then: if, then, else and endif are recognized only in lower case, so the condition runs on to the end of the line. Write then.", word), CheckMiscasedIfWord}
	}
	miscasedIf := func(line int, word string) Finding {
		return Finding{line, Error, fmt.Sprintf("Missing endif for this %s block: an if pairs only when written in lower case, so no endif closes it. Write if, then, else and endif in lower case.", word), CheckUnclosedBlock}
	}
	tests := []struct {
		name    string
		source  string
		options Options
		want    []Finding
	}{
		{"a miscased endif closes nothing, and the next endif closes the if", "if a then\nx = 1\nEndIf\nendif", Options{}, []Finding{
			endifWord(3, "EndIf"),
		}},
		{"a miscased if never pairs, and its ENDIF closes nothing", "IF a > 1 then\nx = 1\nENDIF", Options{}, []Finding{
			miscasedIf(1, "IF"),
			endifWord(3, "ENDIF"),
		}},
		{"a miscased else starts no branch", "if a then\nx = 1\nELSE\nx = 2\nendif", Options{}, []Finding{
			elseWord(3, "ELSE"),
		}},
		{"a miscased else with no if open is named the same way", "Else", Options{}, []Finding{
			elseWord(1, "Else"),
		}},
		{"a miscased then is swallowed by the condition", "if a > 1 Then\nx = 1\nendif", Options{}, []Finding{
			thenWord(1, "Then"),
		}},
		{"a then inside quoted text is not a word", "if a == \"THEN\"\nx = 1\nendif", Options{}, nil},
		{"a name that starts with then is not the word", "if Thenceforth\nx = 1\nendif", Options{}, nil},
		// The line is a command line, but it is a miscased block word: quirk
		// 68 speaks for it, and the value-slot verdict yields.
		{"a miscased endif with a tail keeps the casing warning alone", "if a then\nENDIF extra", Options{}, []Finding{
			{1, Error, "Missing endif for this if block.", CheckUnclosedBlock},
			endifWord(2, "ENDIF"),
		}},
		{"a miscased else with an assignment tail keeps the casing warning alone", "if a then\nElse total = 0\nendif", Options{}, []Finding{
			elseWord(2, "Else"),
		}},
		// The miscased opener is still an if header to the parser, so its
		// condition is judged like any other; only the pairing differs.
		{"a miscased if's condition is still judged", "IF a > then", Options{}, []Finding{
			{1, Error, "The condition of this if header, a >, is not one expression. Write the condition as one expression, such as count > 0.", CheckMalformedCondition},
			miscasedIf(1, "IF"),
		}},
		{"the miscased then of an IF line is not named twice", "IF a THEN\nendif", Options{}, []Finding{
			miscasedIf(1, "IF"),
			{2, Error, "This endif closes no open block. Remove it or add the block it should close.", CheckStrayCloser},
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, _ := Analyze(tt.source, tt.options)
			checkFindings(t, got, tt.want)
		})
	}
}
