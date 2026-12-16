package lint

import "testing"

// Quirk 49: text after a block word whose documented form stands alone on
// its line — else, endif, repeat. Each case pins the line's full findings.
func TestDroppedTailAnalyze(t *testing.T) {
	elseTail := func(line int) Finding {
		return Finding{line, Error, "This else line has text after else. Move it to its own line inside the else branch.", CheckTextAfterBlockWord}
	}
	endifTail := func(line int) Finding {
		return Finding{line, Error, "This endif line has text after endif. Move it to its own line after the block, or remove it.", CheckTextAfterBlockWord}
	}
	repeatTail := func(line int) Finding {
		return Finding{line, Error, "This repeat line has text after repeat. Move it to its own line inside the loop.", CheckTextAfterBlockWord}
	}
	tests := []struct {
		name    string
		source  string
		options Options
		want    []Finding
	}{
		{"text after else", "if a then\nx = 1\nelse total = 0\nx = 2\nendif", Options{}, []Finding{elseTail(3)}},
		{"a literal after else", "if a then\nelse 3\nendif", Options{}, []Finding{elseTail(2)}},
		{"a tab after else", "if a then\nelse\ttotal = 0\nendif", Options{}, []Finding{elseTail(2)}},
		{"an = after else inside an if", "if a then\nelse = 1\nendif", Options{}, []Finding{elseTail(2)}},
		{"a bare else is silent", "if a then\nx = 1\nelse\nx = 2\nendif", Options{}, nil},
		{"a comment after else is silent", "if a then\nelse // other branch\nendif", Options{}, nil},
		{"a mixed-case Else is not the branch word; quirk 68 names it", "if a then\nElse total = 0\nendif", Options{}, []Finding{
			{2, Warning, "This Else is not read as else: if, then, else and endif are recognized only in lower case, so it starts no else branch. Write else.", CheckMiscasedIfWord},
		}},
		{"a stray else keeps the stray-closer error alone", "else total = 0", Options{}, []Finding{
			{1, Error, "This else has no open if. Remove it or add the if it belongs to.", CheckStrayCloser},
		}},
		{"text after endif", "if a then\nx = 1\nendif extra", Options{}, []Finding{endifTail(3)}},
		{"a call after endif", "if a then\nendif message(1)", Options{}, []Finding{endifTail(2)}},
		{"a comment after endif is silent", "if a then\nendif // done", Options{}, nil},
		{"a stray endif keeps the stray-closer error alone", "endif extra", Options{}, []Finding{
			{1, Error, "This endif closes no open block. Remove it or add the block it should close.", CheckStrayCloser},
		}},
		{"an endif closing a for keeps the wrong-kind error alone", "for i = 1 to 3\nendif extra", Options{}, []Finding{
			{1, Error, "Missing next for this for block.", CheckUnclosedBlock},
			{2, Error, "This endif closes the for block opened at line 1. Close each block with its own closing keyword.", CheckStrayCloser},
		}},
		{"a mixed-case ENDIF is not the closer word; quirk 68 names it", "if a then\nENDIF extra", Options{}, []Finding{
			{1, Error, "Missing endif for this if block.", CheckUnclosedBlock},
			{2, Warning, "This ENDIF is not read as endif: if, then, else and endif are recognized only in lower case, so it closes no block. Write endif.", CheckMiscasedIfWord},
		}},
		{"text after repeat", "repeat total = 1\nx = x + 1\nuntil x > 3", Options{}, []Finding{repeatTail(1)}},
		{"a repeat matches in any case", "Repeat total = 1\nuntil x > 3", Options{}, []Finding{repeatTail(1)}},
		{"an until on the repeat line is text after repeat", "repeat x = 0 until x >= 3\nmessage(x)", Options{}, []Finding{
			{1, Error, "Missing until for this repeat block.", CheckUnclosedBlock},
			repeatTail(1),
		}},
		{"a bare repeat is silent", "repeat\nx = x + 1\nuntil x > 3", Options{}, nil},
		{"a comment after repeat is silent", "repeat // count up\nx = x + 1\nuntil x > 3", Options{}, nil},
		// A dropped tail is reported as dropped, never judged as an
		// expression: the line-level scans yield to quirk 49.
		{"a string index in a repeat tail is not judged", "repeat y = offsets[\"4\"] + 1 > 2\nuntil y", Options{}, []Finding{repeatTail(1)}},
		{"a comparison grouping in an else tail is not judged", "if a then\nelse x = a + 1 > 2\nendif", Options{}, []Finding{elseTail(2)}},
		{"an unclosed group in an endif tail is not judged", "if a then\nendif x = (a", Options{}, []Finding{endifTail(2)}},
		{"and/or mixing in a repeat tail is not judged", "repeat x = a and b or c\nuntil x", Options{ExtraWarnings: true}, []Finding{repeatTail(1)}},
		{"names in a dropped tail are not case twins", "Total = 1\nrepeat total = 2\nuntil Total > 0", Options{ExtraWarnings: true}, []Finding{repeatTail(2)}},
		{"an = after else keeps the keyword-as-name warning", "if a then\nelse = 1\nendif", Options{ExtraWarnings: true}, []Finding{
			elseTail(2),
			{2, Warning, "This line is read as the else statement, not an assignment to a name. Use a name that is not spelled like a keyword.", CheckKeywordAsName},
		}},
		// The block pairing reads these lines as the parser does: the
		// keyword acts, and the tail is dropped.
		{"an endif = closes its if", "if a then\nx = 1\nendif = 2", Options{}, []Finding{endifTail(3)}},
		{"a repeat = opens a loop its until closes", "repeat = 3\nx = x + 1\nuntil x > 3", Options{}, []Finding{repeatTail(1)}},
		{"a repeat = with no until is unclosed", "repeat = 3\nx = 1", Options{}, []Finding{
			{1, Error, "Missing until for this repeat block.", CheckUnclosedBlock},
			repeatTail(1),
		}},
		{"an endif = with no open if is an assignment", "endif = 2", Options{}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, _ := Analyze(tt.source, tt.options)
			checkFindings(t, got, tt.want)
		})
	}
}
