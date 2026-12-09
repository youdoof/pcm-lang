package lint

import "testing"

func TestAnalyzeAppendsCoverageNotesWhenVerbose(t *testing.T) {
	source := "if ready then\nmessage(ready)\nendif\n"
	findings, notes := Analyze(source, Options{Verbose: true})
	checkFindings(t, findings, nil)
	checkNotes(t, notes, []string{
		"Coverage: read 3 lines; skipped 0 with unclosed quoting.",
		"Coverage: paired 1 if, 0 for, 0 repeat, 0 selectCase blocks.",
	})
}

func TestAnalyzeLeavesCoverageNotesOffByDefault(t *testing.T) {
	findings, notes := Analyze("if ready then\nendif\n", Options{})
	checkFindings(t, findings, nil)
	checkNotes(t, notes, nil)
}

func TestAnalyzeCoverageNotesReportSkippedLines(t *testing.T) {
	findings, notes := Analyze("if ready then\nmessage(\"unclosed\nendif\n", Options{Verbose: true})
	checkFindings(t, findings, []Finding{{2, Error, "This string literal has no closing quote."}})
	checkNotes(t, notes, []string{
		"Coverage: read 3 lines; skipped 1 with unclosed quoting.",
		"Coverage: paired 1 if, 0 for, 0 repeat, 0 selectCase blocks.",
	})
}

func TestAnalyzeCoverageNotesReportDroppedBlocks(t *testing.T) {
	// The crossed endif and next drop both openings; the findings stay
	// empty and the exit status would not change either.
	findings, notes := Analyze("if a then\nfor b = 1 to 2\nendif\nnext b\n", Options{Verbose: true})
	checkFindings(t, findings, nil)
	checkNotes(t, notes, []string{
		"Coverage: read 4 lines; skipped 0 with unclosed quoting.",
		"Coverage: paired 0 if, 0 for, 0 repeat, 0 selectCase blocks.",
		"Coverage: dropped 2 blocks as uncertain.",
	})
}

func TestAnalyzeCoverageNotesPairEveryKind(t *testing.T) {
	source := "if a then\nfor b = 1 to 2\nrepeat\nselectCase a\ncase 1\nendSelect\nuntil a\nnext b\nendif\n"
	_, notes := Analyze(source, Options{Verbose: true})
	checkNotes(t, notes, []string{
		"Coverage: read 9 lines; skipped 0 with unclosed quoting.",
		"Coverage: paired 1 if, 1 for, 1 repeat, 1 selectCase blocks.",
	})
}

func TestAnalyzeCoverageNotesMarkAnUnrecognizedFile(t *testing.T) {
	_, notes := Analyze("Dear colleague,\nPlease review the attached report.\n", Options{Verbose: true})
	checkNotes(t, notes, []string{
		"Coverage: read 2 lines; skipped 0 with unclosed quoting.",
		"Coverage: paired 0 if, 0 for, 0 repeat, 0 selectCase blocks.",
		"No PCM block keywords or assignments recognized in this file.",
	})
}

func TestAnalyzeCoverageNotesOnAnEmptyFile(t *testing.T) {
	// An empty file reports only its line counts, with no not-PCM claim.
	_, notes := Analyze("", Options{Verbose: true})
	checkNotes(t, notes, []string{
		"Coverage: read 0 lines; skipped 0 with unclosed quoting.",
	})
}

func TestAnalyzeCoverageNotesFollowTheAdvisoryNotes(t *testing.T) {
	// The advisory's own notes come first; the coverage notes append after
	// them, never before and never interleaved.
	findings, notes := Analyze("x = y\nif a then\nendif\n", Options{ExternalParams: true, Verbose: true})
	checkFindings(t, findings, []Finding{advisoryAt(1, "y"), advisoryAt(2, "a")})
	checkNotes(t, notes, []string{
		"Coverage: read 3 lines; skipped 0 with unclosed quoting.",
		"Coverage: paired 1 if, 0 for, 0 repeat, 0 selectCase blocks.",
	})
}

func TestAnalyzeCoverageNotesUseSingularForOneBlock(t *testing.T) {
	findings, notes := Analyze("if a\nendif\n", Options{Verbose: true})
	checkFindings(t, findings, []Finding{{1, Error, "The if statement is missing its then."}})
	checkNotes(t, notes, []string{
		"Coverage: read 2 lines; skipped 0 with unclosed quoting.",
		"Coverage: paired 0 if, 0 for, 0 repeat, 0 selectCase blocks.",
		"Coverage: dropped 1 block as uncertain.",
	})
}
