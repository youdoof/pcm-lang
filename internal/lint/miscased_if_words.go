package lint

import (
	"fmt"

	"pcm-lang/internal/syntax"
)

// Quirk 68 (warning, default, Linter-only): a word of the if family spelled
// in another case. The parser reads if, then, else and endif only in exact
// lower case (syntax.ReadsAsKeyword), so a miscased endif closes no block,
// a miscased else starts no branch, and a miscased then is swallowed by the
// condition. A miscased if opener never pairs: it draws quirk 18's missing
// endif instead (blockFindings).
const (
	miscasedIfMessage    = "Missing endif for this %s block: an if pairs only when written in lower case, so no endif closes it. Write if, then, else and endif in lower case."
	miscasedEndifMessage = "This %s is not read as endif: if, then, else and endif are recognized only in lower case, so it closes no block. Write endif."
	miscasedThenMessage  = "This %s is not read as then: if, then, else and endif are recognized only in lower case, so the condition runs on to the end of the line. Write then."
	miscasedElseMessage  = "This %s is not read as else: if, then, else and endif are recognized only in lower case, so it starts no else branch. Write else."
)

func miscasedIfWordFindings(tree *syntax.Tree) []Finding {
	var findings []Finding
	walkStmts(tree.Stmts, func(stmt *syntax.Stmt) {
		if word, ok := syntax.MiscasedThen(stmt.Condition); stmt.Kind == syntax.If && stmt.Miscased == "" && ok {
			findings = append(findings, Finding{stmt.Line, Warning, fmt.Sprintf(miscasedThenMessage, word), CheckMiscasedIfWord})
		}
		if stmt.Miscased == "" {
			return
		}
		if stmt.Kind == syntax.If {
			// Quirk 18: the opener takes no part in the block pairing, so
			// its missing endif is reported here, naming the casing.
			findings = append(findings, Finding{stmt.Line, Error, fmt.Sprintf(miscasedIfMessage, stmt.Miscased), CheckUnclosedBlock})
			return
		}
		switch keyword, _ := syntax.MiscasedIfWord(stmt.Miscased); keyword {
		case "endif":
			findings = append(findings, Finding{stmt.Line, Warning, fmt.Sprintf(miscasedEndifMessage, stmt.Miscased), CheckMiscasedIfWord})
		case "else":
			findings = append(findings, Finding{stmt.Line, Warning, fmt.Sprintf(miscasedElseMessage, stmt.Miscased), CheckMiscasedIfWord})
		}
	})
	return findings
}
