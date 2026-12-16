package lint

import (
	"fmt"
	"regexp"
)

type blockKind struct {
	opening string
	closing string
}

var (
	ifBlock     = blockKind{"if", "endif"}
	forBlock    = blockKind{"for", "next"}
	repeatBlock = blockKind{"repeat", "until"}
	selectBlock = blockKind{"selectCase", "endSelect"}

	forIndexName = regexp.MustCompile(`^[\pL_][\pL0-9_]*$`)
)

type block struct {
	kind    blockKind
	opening sourceLine
	closing sourceLine // number is zero if the block is unclosed
}

type openBlock struct {
	block
	uncertain bool
}

func blockFindings(blocks []block) []Finding {
	var findings []Finding
	for _, block := range blocks {
		if block.closing.number == 0 {
			message := fmt.Sprintf("Missing %s for this %s block.", block.kind.closing, block.kind.opening)
			findings = append(findings, Finding{
				Line:    block.opening.number,
				Kind:    Error,
				Message: message,
				Check:   CheckUnclosedBlock,
			})
			continue
		}
		if block.kind == forBlock {
			expected := forHeaderIndex(block.opening.maskedCode)
			actual := nextIndex(block.closing.maskedCode)
			if expected != actual && forIndexName.MatchString(expected) && forIndexName.MatchString(actual) {
				message := fmt.Sprintf("Expected index %s after next to match this for block.", expected)
				findings = append(findings, Finding{
					Line:    block.closing.number,
					Kind:    Error,
					Message: message,
					Check:   CheckNextIndexMismatch,
				})
			}
		}
	}
	return findings
}

// Messages for the two malformed next-closer shapes. The bare closer loses
// the loop variable and aborts the run; a non-identifier tail breaks the
// index name and silently truncates the body. The two runtime fates are
// stated in two distinct messages, never one generic "bad next".
const (
	bareNextCloserMessage  = "A bare next closes this for block, so the loop variable is lost and the run aborts. Name the loop index after next."
	gluedNextCloserMessage = "The text after next is not a single index name, so the index name is broken. Name the loop index after next."
)

// openBlockStack tracks the blocks opened but not yet closed during the
// tree walk's pass over the block boundaries. The uncertainty flags only
// ever demote a block from the reliable pairing; the closer check never
// reads them.
type openBlockStack struct {
	entries []openBlock
}

// open pushes one opening. A malformed opener marks earlier openings of the
// same kind uncertain, and a malformed opening is uncertain itself.
func (s *openBlockStack) open(kind blockKind, line sourceLine, valid bool) {
	if !valid {
		s.markUncertain(kind)
	}
	s.entries = append(s.entries, openBlock{block: block{kind: kind, opening: line}, uncertain: !valid})
}

// matchCloser returns the innermost open entry whose kind the closer matches,
// or -1 when no open block of that kind exists.
func (s *openBlockStack) matchCloser(kind blockKind) int {
	match := len(s.entries) - 1
	for match >= 0 && s.entries[match].kind != kind {
		match--
	}
	return match
}

// close discards the matched entry and everything opened inside it.
func (s *openBlockStack) close(match int) {
	s.entries = s.entries[:match]
}

// poison marks every surviving opening whose kind matches one of the entries
// the closer discards: a later closer for such a kind might belong to a
// discarded opening, so it cannot be assumed to match a surviving ancestor.
func (s *openBlockStack) poison(match int) {
	affected := make(map[blockKind]bool)
	for _, candidate := range s.entries[match:] {
		affected[candidate.kind] = true
	}
	for i := range s.entries[:match] {
		if affected[s.entries[i].kind] {
			s.entries[i].uncertain = true
		}
	}
}

func (s *openBlockStack) markUncertain(kind blockKind) {
	for i := range s.entries {
		if s.entries[i].kind == kind {
			s.entries[i].uncertain = true
		}
	}
}
