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
			findings = append(findings, Finding{block.opening.number, Error, message})
			continue
		}
		if block.kind == forBlock {
			expected := forHeaderIndex(block.opening.maskedCode)
			actual := nextIndex(block.closing.maskedCode)
			if expected != actual && forIndexName.MatchString(expected) && forIndexName.MatchString(actual) {
				message := fmt.Sprintf("Expected index %s after next to match this for block.", expected)
				findings = append(findings, Finding{block.closing.number, Error, message})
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

// malformedCloserFindings reports next-prefixed lines whose tail is not a
// single index identifier when they would close an open for block — the
// context in which CALYPSO loses the loop variable. With no open for block
// the same line shapes stay silent, including a line-initial glued prefix at
// top level and a bare next at top level. The open-block tracking mirrors
// scanBlocks, so a reported closer is the same one the scan drops as
// malformed; the pairing itself degrades through the uncertain-block path.
// Lines with unreliable quoting keep their shipped silence: the
// unterminated-string check is the only check that fires on them.
func malformedCloserFindings(lines []sourceLine) []Finding {
	var findings []Finding
	var open []blockKind
	for _, line := range lines {
		kind, closes, _ := blockBoundary(line)
		if kind == (blockKind{}) {
			continue
		}
		if !closes {
			open = append(open, kind)
			continue
		}
		match := len(open) - 1
		for match >= 0 && open[match] != kind {
			match--
		}
		if match < 0 {
			continue
		}
		if kind == forBlock && line.wellQuoted {
			switch suffix := nextIndex(line.maskedCode); {
			case suffix == "":
				findings = append(findings, Finding{line.number, Error, bareNextCloserMessage})
			case !forIndexName.MatchString(suffix):
				findings = append(findings, Finding{line.number, Error, gluedNextCloserMessage})
			}
		}
		open = open[:match]
	}
	return findings
}

// scanBlocks returns the reliably paired blocks and the count of openings
// it dropped as crossed, malformed, or otherwise uncertain. The count is
// the openings pushed minus the blocks returned, so every discarded
// opening counts exactly once.
func scanBlocks(lines []sourceLine) (blocks []block, dropped int) {
	var open []openBlock
	pushed := 0
	for _, line := range lines {
		kind, closes, valid := blockBoundary(line)
		if kind == (blockKind{}) {
			if len(open) > 0 && (line.text == "else" || strings.HasPrefix(line.text, "else ")) {
				current := &open[len(open)-1]
				if current.kind == ifBlock && current.elseLine == 0 {
					current.elseLine = line.number
				}
			}
			continue
		}
		if !closes {
			if !valid {
				markUncertain(open, kind)
			}
			open = append(open, openBlock{block: block{kind: kind, opening: line}, uncertain: !valid})
			pushed++
			continue
		}

		match := len(open) - 1
		for match >= 0 && open[match].kind != kind {
			match--
		}
		if match < 0 {
			continue
		}
		if match != len(open)-1 || !valid {
			// A crossed or malformed close makes these openings unreliable. A
			// later closer for one of their kinds might belong to a discarded
			// opening, so don't assume it matches a surviving ancestor.
			affected := make(map[blockKind]bool)
			for _, candidate := range open[match:] {
				affected[candidate.kind] = true
			}
			for i := range open[:match] {
				if affected[open[i].kind] {
					open[i].uncertain = true
				}
			}
		} else if !open[match].uncertain {
			open[match].closing = line
			blocks = append(blocks, open[match].block)
		}
		open = open[:match]
	}
	for _, candidate := range open {
		if !candidate.uncertain {
			blocks = append(blocks, candidate.block)
		}
	}
	return blocks, pushed - len(blocks)
}

func markUncertain(open []openBlock, kind blockKind) {
	for i := range open {
		if open[i].kind == kind {
			open[i].uncertain = true
		}
	}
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
