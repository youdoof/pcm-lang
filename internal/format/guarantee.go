package format

import (
	"fmt"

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
	for i, l := range olds {
		if i >= len(news) || l.end != news[i].end || !onlyNeutralGapsDiffer(l, news[i].text) {
			return i + 1
		}
	}
	// No line can have been added: the last line of before has no line end,
	// so the loop above has compared the two counts too.
	return syntax.FirstChangedStatement(before, after)
}

// onlyNeutralGapsDiffer reports whether after is the line with nothing
// changed but whitespace taken out of its neutral gaps.
func onlyNeutralGapsDiffer(l line, after string) bool {
	if l.text == after {
		return true
	}
	if !l.trims || len(after) > len(l.text) || l.text[:len(after)] != after {
		return false
	}
	for _, c := range []byte(l.text[len(after):]) {
		if !isGapByte(c) {
			return false
		}
	}
	return true
}

func isGapByte(c byte) bool { return c == ' ' || c == '\t' }

// firstDifferentLine returns the first line where two different texts differ.
func firstDifferentLine(a, b string) int {
	olds, news := splitLines(a), splitLines(b)
	i := 0
	for i < len(olds)-1 && i < len(news) && olds[i].text == news[i].text && olds[i].end == news[i].end {
		i++
	}
	return i + 1
}
