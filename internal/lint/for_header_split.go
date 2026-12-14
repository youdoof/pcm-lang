package lint

import (
	"pcm-lang/internal/syntax"
)

// forHeaderSplitMessage is quirk 5's warning. Linter-only: it names the
// linter's split model, not a verified runtime outcome.
const forHeaderSplitMessage = "This for header's split at the first to and the first step anywhere in the line lands inside a name or quoted text, so the loop does not get the index, start, end and step as written. Rename the name or text that holds the keyword's spelling."

// forHeaderSplitFindings reports quirk 5, a default warning: a for header
// whose split at the first to and the first step anywhere in the header —
// case folded, no word boundaries, quoted text included — does not land on
// the keywords the header writes. A to or step
// inside a name or quoted text then shifts the split: the index, start, end
// or step changes, or the header cannot be split at all.
//
// A header the strict reading rejects — trailing text, a second step, no
// to — is judged against the keywords it writes as whole words outside
// quoted text. The gate is the header's own text, never the statement's
// Degraded, so a broken closer draws nothing from quirk 5.
func forHeaderSplitFindings(tree *syntax.Tree) []Finding {
	var findings []Finding
	walkStmts(tree.Stmts, func(stmt *syntax.Stmt) {
		if stmt.Kind == syntax.For && forHeaderSplitShifted(forHeaderText(stmt.Text)) {
			findings = append(findings, Finding{stmt.Line, Warning, forHeaderSplitMessage})
		}
	})
	return findings
}

// forHeaderSplitShifted reports whether the header's first to or first
// step, searched over the whole header and case folded, is not the keyword
// the header writes: the one a strict parse takes, or, for a header the
// strict parse rejects, the first whole word outside quoted text.
func forHeaderSplitShifted(header string) bool {
	_, at, strict := parseForHeaderKeywords(header)
	if !strict {
		masked, _ := maskStrings(header)
		at = forKeywords{to: wordIndexFold(masked, "to"), step: wordIndexFold(masked, "step")}
	}
	return indexFold(header, "to") != at.to || indexFold(header, "step") != at.step
}

// wordIndexFold returns the byte offset of the first ASCII case-folded
// match of the lowercase word in text that stands as a whole word, with no
// name character on either side, or -1.
func wordIndexFold(text, word string) int {
	for i := 0; i+len(word) <= len(text); i++ {
		if !asciiLowerEqual(text[i:i+len(word)], word) {
			continue
		}
		if (i == 0 || !isNameByte(text[i-1])) && (i+len(word) == len(text) || !isNameByte(text[i+len(word)])) {
			return i
		}
	}
	return -1
}

// indexFold returns the byte offset of the first ASCII case-folded match of
// the lowercase word in text, or -1.
func indexFold(text, word string) int {
	for i := 0; i+len(word) <= len(text); i++ {
		if asciiLowerEqual(text[i:i+len(word)], word) {
			return i
		}
	}
	return -1
}

// asciiLowerEqual reports whether text, folded to ASCII lower case, equals
// the lowercase word of the same length.
func asciiLowerEqual(text, word string) bool {
	for i := 0; i < len(text); i++ {
		c := text[i]
		if 'A' <= c && c <= 'Z' {
			c += 'a' - 'A'
		}
		if c != word[i] {
			return false
		}
	}
	return true
}
