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

// findBlocks returns reliable pairs and openings with no matching terminator.
func findBlocks(lines []sourceLine) []block {
	var open []openBlock
	var blocks []block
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
	return blocks
}

func markUncertain(open []openBlock, kind blockKind) {
	for i := range open {
		if open[i].kind == kind {
			open[i].uncertain = true
		}
	}
}
