package lint

import (
	"fmt"
	"regexp"
	"strings"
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
	kind     blockKind
	opening  sourceLine
	closing  sourceLine // number is zero if the block is unclosed
	elseLine int        // physical line number, or zero if absent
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
	gluedNextCloserMessage = "The text after next is not a single index name, so the index name is broken and the loop body is silently truncated. Name the loop index after next."
)

// openBlockStack tracks the blocks opened but not yet closed during one pass
// over the source lines. scanBlocks and the malformed-closer check walk the
// same stack across the same block boundaries — the same openings are pushed,
// the same closer matches the same innermost open kind, and the same matched
// openings are discarded — so the tracking lives here once and the two walks
// cannot drift. The uncertainty flags only ever demote a block from the
// reliable pairing; the closer check never reads them.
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

// giveElse records the else line on the innermost open block. The caller has
// checked that at least one block is open.
func (s *openBlockStack) giveElse(line sourceLine) {
	current := &s.entries[len(s.entries)-1]
	if current.kind == ifBlock && current.elseLine == 0 {
		current.elseLine = line.number
	}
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

// malformedCloserFindings reports next-prefixed lines whose tail is not a
// single index identifier when they would close an open for block — the
// context in which CALYPSO loses the loop variable. With no open for block
// the same line shapes stay silent, including a line-initial glued prefix at
// top level and a bare next at top level. The open-block tracking is the
// openBlockStack that scanBlocks walks, so a reported closer is the same one
// the scan drops as malformed; the pairing itself degrades through the
// uncertain-block path.
// Lines with unreliable quoting keep their shipped silence: the
// unterminated-string check is the only check that fires on them.
func malformedCloserFindings(lines []sourceLine) []Finding {
	var findings []Finding
	var stack openBlockStack
	for _, line := range lines {
		kind, closes, valid := blockBoundary(line)
		if kind == (blockKind{}) {
			continue
		}
		if !closes {
			stack.open(kind, line, valid)
			continue
		}
		match := stack.matchCloser(kind)
		if match < 0 {
			continue
		}
		if kind == forBlock && line.wellQuoted {
			switch suffix := nextIndex(line.maskedCode); {
			case suffix == "":
				findings = append(findings, Finding{
					Line:    line.number,
					Kind:    Error,
					Message: bareNextCloserMessage,
				})
			case !forIndexName.MatchString(suffix):
				findings = append(findings, Finding{
					Line:    line.number,
					Kind:    Error,
					Message: gluedNextCloserMessage,
				})
			}
		}
		stack.close(match)
	}
	return findings
}

// scanBlocks returns the reliably paired blocks and the count of openings
// it dropped as crossed, malformed, or otherwise uncertain. The count is
// the openings pushed minus the blocks returned, so every discarded
// opening counts exactly once.
func scanBlocks(lines []sourceLine) (blocks []block, dropped int) {
	var stack openBlockStack
	pushed := 0
	for _, line := range lines {
		kind, closes, valid := blockBoundary(line)
		if kind == (blockKind{}) {
			if len(stack.entries) > 0 && (line.text == "else" || strings.HasPrefix(line.text, "else ")) {
				stack.giveElse(line)
			}
			continue
		}
		if !closes {
			stack.open(kind, line, valid)
			pushed++
			continue
		}

		match := stack.matchCloser(kind)
		if match < 0 {
			continue
		}
		if match != len(stack.entries)-1 || !valid {
			// A crossed or malformed close makes these openings unreliable. A
			// later closer for one of their kinds might belong to a discarded
			// opening, so don't assume it matches a surviving ancestor.
			stack.poison(match)
		} else if !stack.entries[match].uncertain {
			stack.entries[match].closing = line
			blocks = append(blocks, stack.entries[match].block)
		}
		stack.close(match)
	}
	for _, candidate := range stack.entries {
		if !candidate.uncertain {
			blocks = append(blocks, candidate.block)
		}
	}
	return blocks, pushed - len(blocks)
}

// loopFindings warns about reliable for loops whose header or body works
// against the documented loop semantics. Both warnings are shape checks:
// they recognize literal tokens and assignment targets without evaluating
// values.
func loopFindings(lines []sourceLine, blocks []block) []Finding {
	var findings []Finding
	for _, block := range blocks {
		if block.kind != forBlock {
			continue
		}
		header := block.opening.maskedCode
		if stepIsZero(header) {
			findings = append(findings, Finding{
				Line:    block.opening.number,
				Kind:    Warning,
				Message: "step 0 adds nothing to the index and the loop can repeat indefinitely. Use a nonzero step.",
			})
		}
		index := forHeaderIndex(header)
		if block.closing.number == 0 || !forIndexName.MatchString(index) {
			continue
		}
		for _, line := range lines {
			if line.number <= block.opening.number || line.number >= block.closing.number {
				continue
			}
			if assignsIndex(line, index) {
				message := fmt.Sprintf("The loop index %s is reassigned in the body; PCM reads the index back before adding the step, so this changes the iteration. Use a different variable for calculations in the body.", index)
				findings = append(findings, Finding{Line: line.number, Kind: Warning, Message: message})
			}
		}
	}
	return findings
}

// stepIsZero reports whether a for header carries the literal step value 0.
func stepIsZero(header string) bool {
	fields := strings.Fields(header)
	for i := 0; i+1 < len(fields); i++ {
		if strings.EqualFold(fields[i], "step") && fields[i+1] == "0" {
			return true
		}
	}
	return false
}

// assignsIndex reports whether the line is a plain assignment whose target is
// exactly the given index name. Indexed writes keep a separate name space and
// stay excluded. The index name is expected to already pass forIndexName at
// the caller; a digit-leading single token line is a jump label, not an
// assignment, and is rejected here as well.
func assignsIndex(line sourceLine, index string) bool {
	if !line.wellQuoted || isJumpLabel(line.text) {
		return false
	}
	target, assigned := assignmentTarget(line.maskedCode)
	return assigned && target == index
}
