package lint

import (
	"fmt"
	"reflect"
	"testing"
)

// checkFindings fails the test unless got matches want exactly, including
// order, line numbers, kinds, and message text.
func checkFindings(t *testing.T, got, want []Finding) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("findings\n got: %+v\nwant: %+v", got, want)
	}
}

// checkNotes fails the test unless got matches want exactly. Production
// builds its notes with make, so zero notes arrive as an empty non-nil
// slice while the tables write nil; both are normalized to plain nil so
// the comparison judges only content.
func checkNotes(t *testing.T, got, want []string) {
	t.Helper()
	if len(got) == 0 {
		got = nil
	}
	if len(want) == 0 {
		want = nil
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("notes\n got: %q\nwant: %q", got, want)
	}
}

// advisoryAt builds the advisory finding the external-parameter check
// reports for reading name at line; the message is composed inline in
// production, so the literal lives here.
func advisoryAt(line int, name string) Finding {
	return Finding{line, Advisory, fmt.Sprintf(
		"This script may read %s before assigning it. Check that a value is available when this line runs.", name)}
}

func skipNoteAt(line int) string {
	return fmt.Sprintf(skipStatementNote, line)
}

func neverRunsNoteAt(line int) string {
	return fmt.Sprintf(neverRunsNote, line)
}

func runAdvisory(t *testing.T, source string) ([]Finding, []string) {
	t.Helper()
	lines := sourceLines(source)
	blocks, _ := scanBlocks(lines)
	return externalParameterFindings(lines, blocks)
}

func lineOf(t *testing.T, text string) sourceLine {
	t.Helper()
	lines := sourceLines(text)
	if len(lines) != 1 {
		t.Fatalf("sourceLines(%q) returned %d lines, want 1", text, len(lines))
	}
	return lines[0]
}

func kindToken(kind shapeKind, text string, level int) shapeToken {
	return shapeToken{kind: kind, text: text, level: level}
}

func runStatement(t *testing.T, text string) (target string, valid bool, parser *expressionParser) {
	t.Helper()
	parser = newExpressionParser(text)
	target, valid = parser.statement()
	return target, valid, parser
}
