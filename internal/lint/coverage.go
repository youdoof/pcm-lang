package lint

import (
	"fmt"
	"strings"
)

// coverageNotes reports what the scan recognized so a silent run can be
// told apart from a run that found nothing. The notes follow the file's
// findings and any advisory notes, in a fixed order: lines read and
// skipped, blocks paired by kind, blocks dropped as uncertain, and — on a
// non-empty file where nothing was recognized — a marker saying so.
func coverageNotes(lines []sourceLine, blocks []block, dropped int) []string {
	skipped := 0
	for _, line := range lines {
		if !line.wellQuoted {
			skipped++
		}
	}
	notes := []string{
		fmt.Sprintf("Coverage: read %d %s; skipped %d with unclosed quoting.",
			len(lines), plural(len(lines), "line"), skipped),
	}
	if len(lines) == 0 {
		return notes
	}
	var ifCount, forCount, repeatCount, selectCount int
	for _, block := range blocks {
		if block.closing.number == 0 {
			continue
		}
		switch block.kind {
		case ifBlock:
			ifCount++
		case forBlock:
			forCount++
		case repeatBlock:
			repeatCount++
		case selectBlock:
			selectCount++
		}
	}
	notes = append(notes, fmt.Sprintf("Coverage: paired %d if, %d for, %d repeat, %d selectCase blocks.",
		ifCount, forCount, repeatCount, selectCount))
	if dropped > 0 {
		notes = append(notes, fmt.Sprintf("Coverage: dropped %d %s as uncertain.",
			dropped, plural(dropped, "block")))
	}
	if !recognizedAnything(lines) {
		notes = append(notes, "No PCM block keywords or assignments recognized in this file.")
	}
	return notes
}

// plural returns word unchanged for exactly one item and the plural form
// otherwise, so every count in a note agrees with its noun.
func plural(count int, word string) string {
	if count == 1 {
		return word
	}
	return word + "s"
}

// recognizedAnything reports whether any line gave the scanners a footing:
// a block boundary, a jump label, a statement keyword, an assignment
// target, or a line that parses as a statement. Lines with unreliable
// quoting have no reliable parse, so they never count as recognized.
func recognizedAnything(lines []sourceLine) bool {
	for _, line := range lines {
		if kind, _, _ := blockBoundary(line); kind != (blockKind{}) {
			return true
		}
		if isJumpLabel(line.text) {
			return true
		}
		fields := strings.Fields(line.maskedCode)
		if len(fields) > 0 && isStatementKeyword(fields[0]) {
			return true
		}
		if _, assigned := assignmentTarget(line.maskedCode); assigned {
			return true
		}
		if _, valid := newExpressionParser(line.maskedCode).statement(); valid {
			return true
		}
	}
	return false
}
