package lint

import "strings"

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
	lower := strings.ToLower(line.maskedCode)
	if strings.HasPrefix(lower, forBlock.closing) {
		// A next closer is reliable only when its tail is a single index
		// identifier; a bare next or any other tail is a malformed closer
		// reported by scanTreeBlocks when a for block is open.
		suffix := nextIndex(line.maskedCode)
		return forBlock, true, line.wellQuoted && forIndexName.MatchString(suffix)
	}
	if strings.HasPrefix(lower, repeatBlock.closing) {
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
		return ifBlock, false, line.wellQuoted && word == ifBlock.opening
	case ifBlock.closing:
		if word == ifBlock.closing {
			return ifBlock, true, len(tail) == 0
		}
	case forBlock.opening:
		return forBlock, false, line.wellQuoted && forHeaderIndex(line.maskedCode) != ""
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

func nextIndex(closing string) string {
	return strings.TrimSpace(closing[len(forBlock.closing):])
}

// forHeaderIndex extracts the index text from a structurally recognizable for
// header. A usable index name is not required to recognize the boundary.
func forHeaderIndex(header string) string {
	index, rangeText, found := strings.Cut(header[len(forBlock.opening):], "=")
	indices := strings.Fields(index)
	if !found || len(indices) != 1 || strings.HasPrefix(rangeText, "=") {
		return ""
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
