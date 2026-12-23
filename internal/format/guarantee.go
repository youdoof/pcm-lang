package format

import (
	"fmt"
	"strings"

	"pcm-lang/internal/syntax"
)

// GuaranteeError reports output that failed the neutral-gap guarantee. It is
// always a fault in the formatter, never in the script.
type GuaranteeError struct {
	Line int // the first line at fault
}

func (e *GuaranteeError) Error() string {
	return fmt.Sprintf("Formatting line %d could change what the script does, so nothing was written. This is a fault in pcm-fmt, not in the script.", e.Line)
}

// firstBreach returns the first line where after differs from before in
// anything but the whitespace of a neutral gap, or where a statement is not
// the same one any more. It returns 0 when there is none. It reads only the
// two texts, not what the layout step meant to do.
func firstBreach(before, after string) int {
	olds, news := splitLines(before), splitLines(after)
	paired := checkBlocks(before, olds).fault == nil
	for i, l := range olds {
		gaps, _ := interior(l, paired)
		if i >= len(news) || l.end != news[i].end || !onlyNeutralGapsDiffer(l, gaps, news[i].text) {
			return i + 1
		}
	}
	// No line can have been added: the last line of before has no line end,
	// so the loop above has compared the two counts too.
	return syntax.FirstChangedStatement(before, after)
}

// onlyNeutralGapsDiffer reports whether after is the line with nothing
// changed but its neutral gaps: spaces and tabs at its start, spaces and tabs
// taken off its end, and only spaces in the gaps between its tokens, or nothing
// in one that closes.
func onlyNeutralGapsDiffer(l line, gaps []gap, after string) bool {
	before, at := l.text, 0
	if l.indents {
		at = len(before) - len(strings.TrimLeft(before, gapBytes))
		after = strings.TrimLeft(after, gapBytes)
	}
	for _, g := range gaps {
		rest, ok := strings.CutPrefix(after, before[at:g.start])
		if !ok {
			return false
		}
		after = strings.TrimLeft(rest, gapBytes)
		written := rest[:len(rest)-len(after)]
		if written != before[g.start:g.end] && (g.closes && written != "" || !g.closes && !isSpaces(written)) {
			return false
		}
		at = g.end
	}
	taken, ok := strings.CutPrefix(before[at:], after)
	return ok && (taken == "" || l.trims && strings.Trim(taken, gapBytes) == "")
}

// firstDifferentLine returns the first line where two different texts differ.
func firstDifferentLine(a, b string) int {
	olds, news := splitLines(a), splitLines(b)
	i := 0
	for i < len(olds)-1 && i < len(news) && olds[i].text == news[i].text && olds[i].end == news[i].end {
		i++
	}
	return i + 1
}
