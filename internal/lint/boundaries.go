package lint

import (
	"strings"

	"pcm-lang/internal/syntax"
)

// blockBoundary recognizes block openers and closers by their line-initial
// keyword, matched case-insensitively. The keyword vocabularies shared with
// the other scanners are spelled out in statementKeywords (assignments.go)
// and isPCMKeyword (shape.go); the blockKind words here are the subset that
// opens or closes a recognized block.
func blockBoundary(line sourceLine) (kind blockKind, closes, valid bool) {
	if strings.HasPrefix(line.text, `"`) {
		return blockKind{}, false, false
	}
	// The loop scanners match these closing prefixes even without a space;
	// docs/lint.md ("Missing block terminator") explains the choice to users.
	closer, _ := loopCloserPrefix(line.maskedCode)
	if closer == forBlock {
		// A next closer is reliable only when its tail is a single index
		// identifier; a bare next or any other tail is a malformed closer
		// reported by scanTreeBlocks when a for block is open.
		suffix := nextIndex(line.maskedCode)
		return forBlock, true, line.wellQuoted && forIndexName.MatchString(suffix)
	}
	if closer == repeatBlock {
		suffix := strings.TrimSpace(line.maskedCode[len(repeatBlock.closing):])
		return repeatBlock, true, line.wellQuoted && suffix != "" && !strings.HasPrefix(suffix, "=")
	}
	fields := strings.Fields(line.maskedCode)
	word := fields[0]
	tail := fields[1:]
	// A word followed by = is an assignment to a name, except where the
	// parser keeps the keyword reading: repeat always opens a loop, and an
	// exact-case endif with an if open closes it, its tail dropped. A stray
	// endif = finds no open if, so it closes nothing here either.
	keepsKeyword := strings.EqualFold(word, repeatBlock.opening) || word == ifBlock.closing
	if len(tail) != 0 && strings.HasPrefix(tail[0], "=") && !keepsKeyword {
		return blockKind{}, false, false
	}
	switch strings.ToLower(word) {
	case ifBlock.opening:
		// The reference pairs if blocks by their if and endif lines alone,
		// so then plays no part: a then-less header is a reliable opener.
		// Only a lower-case if pairs (syntax.ReadsAsKeyword): a miscased
		// opener takes no part in the pairing and draws its own missing
		// endif (miscasedIfWordFindings).
		if !syntax.ReadsAsKeyword(word) {
			return blockKind{}, false, false
		}
		return ifBlock, false, line.wellQuoted
	case ifBlock.closing:
		if word == ifBlock.closing {
			return ifBlock, true, len(tail) == 0
		}
	case forBlock.opening:
		return forBlock, false, line.wellQuoted && forHeaderIndex(line) != ""
	case repeatBlock.opening:
		// The reference opens a repeat on the keyword whatever follows it
		// and drops the tail, an until included: there is no one-line
		// form, so a repeat with a tail is a reliable opener.
		return repeatBlock, false, len(tail) == 0 || line.wellQuoted
	case strings.ToLower(selectBlock.opening):
		return selectBlock, false, line.wellQuoted && len(tail) > 0
	case strings.ToLower(selectBlock.closing):
		return selectBlock, true, len(tail) == 0
	}
	return blockKind{}, false, false
}

// loopCloserPrefix reports a line that starts with next or until in any
// case, no space needed: the loop closers match by folded prefix, unlike
// the if family's exact-case words (syntax.ReadsAsKeyword). The boundary
// layer and the call-name scan share it.
func loopCloserPrefix(code string) (blockKind, bool) {
	lower := strings.ToLower(code)
	switch {
	case strings.HasPrefix(lower, forBlock.closing):
		return forBlock, true
	case strings.HasPrefix(lower, repeatBlock.closing):
		return repeatBlock, true
	}
	return blockKind{}, false
}

func nextIndex(closing string) string {
	return strings.TrimSpace(closing[len(forBlock.closing):])
}

// forHeaderIndex extracts the index text from a structurally recognizable for
// header. A usable index name is not required to recognize the boundary.
//
// A to with a value on each side opens a loop when it stands alone, when a
// bracket follows it, or when the split lands on it as a keyword glued to what
// is beside it, as in 1to5 (syntax.ForReachesEnd).
func forHeaderIndex(line sourceLine) string {
	header := line.maskedCode
	index, rangeText, found := strings.Cut(header[len(forBlock.opening):], "=")
	indices := strings.Fields(index)
	if !found || len(indices) != 1 || strings.HasPrefix(rangeText, "=") {
		return ""
	}
	if syntax.ForReachesEnd(line.text[len(forBlock.opening):]) {
		return indices[0]
	}
	values := strings.Fields(rangeText)
	for i := 1; i < len(values); i++ {
		word := strings.ToLower(values[i])
		hasFollowingValue := i < len(values)-1
		suffix, compact := strings.CutPrefix(word, "to(")
		if word == "to" && hasFollowingValue || compact && (suffix != "" || hasFollowingValue) {
			return indices[0]
		}
	}
	return ""
}
