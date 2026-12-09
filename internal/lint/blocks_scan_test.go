package lint

import "testing"

func TestScanBlocksCountsDroppedOpenings(t *testing.T) {
	tests := []struct {
		name    string
		source  string
		blocks  int
		dropped int
	}{
		// The crossed endif and next discard both openings; the stray
		// closer matches nothing and pushes nothing.
		{"crossed closers drop every affected opening", "if a then\nfor b = 1 to 2\nendif\nnext b\n", 0, 2},
		// The malformed opener is pushed and never returned; the loop
		// header it poisons goes with it.
		{"malformed opener drops itself and its poisoned ancestor", "for i = 1 to 2\nfor j\n", 0, 2},
		// The malformed if closes validly, but an uncertain opening is
		// never paired, so it is dropped when it closes.
		{"malformed opener stays dropped when it closes", "if b\nendif\n", 0, 1},
		{"clean pairs are not dropped", "if a then\nendif\n", 1, 0},
		// An unclosed reliable opening is returned, so it is not dropped.
		{"unclosed reliable opening is returned, not dropped", "if a then\n", 1, 0},
		{"stray closer drops nothing", "endif\n", 0, 0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			blocks, dropped := scanBlocks(sourceLines(test.source))
			if len(blocks) != test.blocks || dropped != test.dropped {
				t.Fatalf("scanBlocks = %d blocks, %d dropped, want %d, %d",
					len(blocks), dropped, test.blocks, test.dropped)
			}
		})
	}
}
