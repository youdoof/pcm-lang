package lint

import (
	"strings"

	"pcm-lang/internal/syntax"
)

// Quirk 49: text after a block word whose documented form stands alone on
// its line. The manual writes else, endif, and repeat on lines of their own
// ("PCM functions: Conditions/Loops," pp. 1-126–1-127), so a line that
// carries text after the keyword is outside the documented form. The
// messages state the form, not what CALYPSO does with the text.
const (
	elseTailMessage   = "This else line has text after else. Move it to its own line inside the else branch."
	endifTailMessage  = "This endif line has text after endif. Move it to its own line after the block, or remove it."
	repeatTailMessage = "This repeat line has text after repeat. Move it to its own line inside the loop."
)

// hasDroppedTail reports whether a block-word statement carries text after
// its keyword. The else and endif words match in exact case only: a
// mixed-case spelling is not the word the reference's if scan counts, and
// the case-folded tree's reading of it is the casing debt's, not this
// rule's. The statement text is already comment-cut, so a comment after the
// keyword leaves no tail. The repeat opener matches in any case, as the
// reference's classifier folds it.
func hasDroppedTail(stmt *syntax.Stmt) bool {
	// The parser's word split: the keyword ends at the first space or tab.
	word, rest := stmt.Text, ""
	if i := strings.IndexAny(stmt.Text, " \t"); i >= 0 {
		word, rest = stmt.Text[:i], stmt.Text[i+1:]
	}
	switch stmt.Kind {
	case syntax.Else:
		return word == "else" && strings.TrimSpace(rest) != ""
	case syntax.EndIf:
		return word == "endif" && strings.TrimSpace(rest) != ""
	case syntax.Repeat:
		// The reference classifies the opener case-folded, as the parser does.
		return strings.TrimSpace(rest) != ""
	}
	return false
}
