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
	checkFindings(t, findings, []Finding{{2, Error, "This string literal has no closing quote.", CheckUnterminatedString}})
	checkNotes(t, notes, []string{
		"Coverage: read 3 lines; skipped 1 with unclosed quoting.",
		"Coverage: paired 1 if, 0 for, 0 repeat, 0 selectCase blocks.",
	})
}

func TestAnalyzeCoverageNotesReportDroppedBlocks(t *testing.T) {
	// The crossed endif drops both openings; the coverage notes still
	// report the drop, the structural quirk findings name the crossing the
	// drop used to hide, and the next after it closes nothing.
	findings, notes := Analyze("if a then\nfor b = 1 to 2\nendif\nnext b\n", Options{Verbose: true})
	checkFindings(t, findings, []Finding{
		{3, Error, "This endif closes the for block opened at line 2. Close each block with its own closing keyword.", CheckStrayCloser},
		{4, Error, "This next closes no open for loop. Remove it or add the loop it should close.", CheckNextWithoutFor},
	})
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
	findings, notes := Analyze("if a then\nfor x\nnext x\nendif\n", Options{Verbose: true})
	checkFindings(t, findings, []Finding{
		{2, Error, "This for header has no to, so it has no end value. Write the header as for index = start to end, with an optional step increment.", CheckMalformedForHeader},
	})
	checkNotes(t, notes, []string{
		"Coverage: read 4 lines; skipped 0 with unclosed quoting.",
		"Coverage: paired 1 if, 0 for, 0 repeat, 0 selectCase blocks.",
		"Coverage: dropped 1 block as uncertain.",
	})
}

// recognizedMarker is the coverage marker's text, composed here so the
// recognition table can look it up in the notes.
const recognizedMarker = "No PCM block keywords or assignments recognized in this file."

// The marker's recognition is the parser's own per-line answer: a keyword
// form counts even when degraded, because the parser matched the form and
// names the defect it found; a clean command line counts; an assignment
// shape the classifier matched before rejecting a part of it counts; a
// degraded command line the parser could not shape does not, and neither
// does a line whose quoting never closes — it never reaches
// classification. Each shape either agrees with the shipped heuristic or
// notes the divergence the port made exact (flip content, ticket 14).
func TestAnalyzeCoverageNotesRecognizePerLine(t *testing.T) {
	tests := []struct {
		name       string
		source     string
		findings   []Finding
		wantMarker bool
	}{
		{
			name: "a degraded goto is still a recognized keyword form",
			// The goto's missing destination is quirk 21's warning; the line
			// itself is still a recognized keyword form.
			source:     "goto\n",
			findings:   []Finding{{1, Warning, "A goto needs exactly one destination: a label name or a number. Write the destination after goto.", CheckMalformedGoto}},
			wantMarker: false,
		},
		{
			name: "a degraded closer is still a recognized keyword form",
			// The stray endif is quirk 17's error; the line itself is still
			// a recognized keyword form.
			source:     "endif extra\n",
			findings:   []Finding{{1, Error, "This endif closes no open block. Remove it or add the block it should close.", CheckStrayCloser}},
			wantMarker: false,
		},
		{
			name: "an assignment shape the parser rejected a part of is recognized",
			// The pre-port heuristic recognized the line through the first-=
			// cut; the parser now records the matched assignment form itself,
			// so the marker stays silent for the same reason.
			source:     "5 KM = K * 10\n",
			findings:   []Finding{{1, Error, "The assignment target 5 KM is not a valid parameter name, so nothing is assigned. Use a single name as the target.", CheckMultiTokenTarget}},
			wantMarker: false,
		},
		{
			name: "an empty value keeps the assignment shape recognized",
			// Divergence, more exact: the shipped first-= cut required a
			// nonempty value and left the file unrecognized; the parser
			// matched the assignment form and named what is missing, and
			// quirk 37's value-slot error reports the empty slot.
			source:     "x =\n",
			findings:   []Finding{{1, Error, valueMissingMessage, CheckMalformedValue}},
			wantMarker: false,
		},
		{
			name: "a clean bare-string command line is recognized",
			// Divergence, more exact: the shipped expression scan rejected a
			// bare string literal; the parser accepts it as a command line.
			source:     "\"just a string\"\n",
			wantMarker: false,
		},
		{
			name: "text that matches no PCM form is unrecognized",
			// Prose forms no expression, so quirk 37's value-slot error
			// reports each line; the coverage marker still names the lines
			// unrecognized.
			source:     "Dear colleague,\nPlease review the attached report.\n",
			findings:   []Finding{{1, Error, commandNotExpressionMessage, CheckMalformedValue}, {2, Error, commandNotExpressionMessage, CheckMalformedValue}},
			wantMarker: true,
		},
		{
			name:       "an unterminated line never classifies, so it is unrecognized",
			source:     "message(\"unclosed\n",
			findings:   []Finding{{1, Error, "This string literal has no closing quote.", CheckUnterminatedString}},
			wantMarker: true,
		},
		{
			name: "a // inside a string cuts the literal, so the line is unrecognized",
			// The comment starts at the first // on the line, quoted text
			// included, so the closing quote is cut away and the line
			// degrades before any form is matched.
			source:     "total = (count + \"a//b\" + 3\n",
			findings:   []Finding{{1, Error, commentInStringMessage, CheckUnterminatedString}},
			wantMarker: true,
		},
		{
			name: "a repeat line whose string never closes is unrecognized",
			// Divergence, more exact, same family: the shipped repeat-prefix
			// boundary recognized the header text of a line whose string
			// never closes; the parse degrades the whole line before any
			// form is matched.
			source:     "repeat x = \"a until y\n",
			findings:   []Finding{{1, Error, "This string literal has no closing quote.", CheckUnterminatedString}},
			wantMarker: true,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			findings, notes := Analyze(test.source, Options{Verbose: true})
			checkFindings(t, findings, test.findings)
			hasMarker := false
			for _, note := range notes {
				if note == recognizedMarker {
					hasMarker = true
				}
			}
			if hasMarker != test.wantMarker {
				t.Fatalf("marker present %v, want %v; notes %q", hasMarker, test.wantMarker, notes)
			}
		})
	}
}

// The line counts come from the parsed tree: the lines the parse produced
// statements for were read, one line per statement, and blank and comment-only
// lines are read by neither the parser nor the count.
func TestAnalyzeCoverageCountsFromTheParsedTree(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []string
	}{
		{
			// A repeat line's tail is dropped text, not a second statement,
			// and the opener is reliable: unclosed, not dropped.
			name:   "a repeat line's tail is one read line",
			source: "repeat x = 1 until done\n",
			want: []string{
				"Coverage: read 1 line; skipped 0 with unclosed quoting.",
				"Coverage: paired 0 if, 0 for, 0 repeat, 0 selectCase blocks.",
			},
		},
		{
			name:   "blank lines between statements are not read",
			source: "x = 1\n\ny = 2\n",
			want: []string{
				"Coverage: read 2 lines; skipped 0 with unclosed quoting.",
				"Coverage: paired 0 if, 0 for, 0 repeat, 0 selectCase blocks.",
			},
		},
		{
			name:   "a comment-only file reads zero lines",
			source: "// just a comment\n",
			want: []string{
				"Coverage: read 0 lines; skipped 0 with unclosed quoting.",
			},
		},
		{
			name:   "a skipped line inside a block body counts once",
			source: "for i = 1 to 2\ntotal = \"unclosed\nnext i\n",
			want: []string{
				"Coverage: read 3 lines; skipped 1 with unclosed quoting.",
				"Coverage: paired 0 if, 1 for, 0 repeat, 0 selectCase blocks.",
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, notes := Analyze(test.source, Options{Verbose: true})
			checkNotes(t, notes, test.want)
		})
	}
}
