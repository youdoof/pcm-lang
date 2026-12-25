package lint

import (
	"testing"
)

func TestBlockBoundaryRecognizesReliableOpenersAndClosers(t *testing.T) {
	tests := []struct {
		name   string
		line   string
		kind   blockKind
		closes bool
		valid  bool
	}{
		{"if header ending in then", "if x then", ifBlock, false, true},
		{"compact )then header", "if (x)then", ifBlock, false, true},
		{"then-less if header", "if x", ifBlock, false, true},
		{"if header with text after then", "if x then y", ifBlock, false, true},
		{"a miscased IF header is not a boundary at all", "IF x then", blockKind{}, false, false},
		{"an if header whose quotes do not close stays uncertain", "if x == \"a then", ifBlock, false, false},
		{"endif closer", "endif", ifBlock, true, true},
		{"endif with trailing text is malformed", "endif extra", ifBlock, true, false},
		{"folded endif spelling is not a boundary at all", "EndIf", blockKind{}, false, false},
		{"for header", "for i = 1 to 10", forBlock, false, true},
		{"for header with step", "for i = 1 to 10 step 2", forBlock, false, true},
		{"bare next is a malformed closer", "next", forBlock, true, false},
		{"next with index", "next i", forBlock, true, true},
		{"folded next spelling", "Next I", forBlock, true, true},
		{"next with two names is malformed", "next i j", forBlock, true, false},
		{"next with digit-leading tail is malformed", "next 2bin", forBlock, true, false},
		{"next with quoted tail is malformed", "next \"i\"", forBlock, true, false},
		{"next with assignment is malformed", "next = 1", forBlock, true, false},
		{"next glued expression tail is malformed", "next i+1", forBlock, true, false},
		{"next prefix without space", "nextthing", forBlock, true, true},
		{"repeat opener", "repeat", repeatBlock, false, true},
		{"repeat with a tail is a reliable opener", "repeat x", repeatBlock, false, true},
		{"repeat with an until on its own line is a reliable opener", "repeat x = 1 until x > 0", repeatBlock, false, true},
		{"folded REPEAT with a tail", "REPEAT x", repeatBlock, false, true},
		{"until closer with condition", "until x", repeatBlock, true, true},
		{"bare until is malformed", "until", repeatBlock, true, false},
		{"until with assignment is malformed", "until = 1", repeatBlock, true, false},
		{"until prefix without space", "untilized x", repeatBlock, true, true},
		{"selectCase with test", "selectCase x", selectBlock, false, true},
		{"folded selectCase spelling", "SELECTCASE x", selectBlock, false, true},
		{"bare selectCase is malformed", "selectCase", selectBlock, false, false},
		{"endSelect closer", "endSelect", selectBlock, true, true},
		{"folded endSelect spelling", "endselect", selectBlock, true, true},
		{"endSelect with trailing text is malformed", "endselect extra", selectBlock, true, false},
		{"folded endSelect with trailing text is still malformed", "ENDSELECT extra", selectBlock, true, false},
		{"quoted line is not a boundary", "\"text\"", blockKind{}, false, false},
		{"plain assignment is not a boundary", "x = 1", blockKind{}, false, false},
		{"condition starting with the assignment sign is ambiguous", "if = 1 then", blockKind{}, false, false},
		{"for without index name is ambiguous", "for = 1 to 2", blockKind{}, false, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			kind, closes, valid := blockBoundary(lineOf(t, test.line))
			if kind != test.kind || closes != test.closes || valid != test.valid {
				t.Fatalf("blockBoundary(%q) = (%+v, %v, %v), want (%+v, %v, %v)",
					test.line, kind, closes, valid, test.kind, test.closes, test.valid)
			}
		})
	}
}

func TestBlockBoundaryRejectsUnreliableQuoting(t *testing.T) {
	// An unterminated quote makes every header ambiguous: the missing-then
	// form must not be reported on a line whose quoting is unreliable.
	tests := []struct {
		name string
		line string
	}{
		{"unterminated if header", "if \"x then"},
		{"unterminated next", "next \"i"},
		{"unterminated repeat tail", "repeat x = \"a"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			kind, _, valid := blockBoundary(lineOf(t, test.line))
			if kind != (blockKind{}) && valid {
				t.Fatalf("blockBoundary(%q) reported a valid %v boundary", test.line, kind)
			}
		})
	}
}

func TestForHeaderIndexExtractsTheLoopIndex(t *testing.T) {
	tests := []struct {
		name   string
		header string
		want   string
	}{
		{"plain range", "for i = 1 to 10", "i"},
		{"folded to keyword", "for i = 1 TO 10", "i"},
		{"with step", "for i = 1 to 10 step 2", "i"},
		{"compact to with parentheses", "for i = 1 to(10)", "i"},
		{"compact to with following value", "for i = 1 to(10) step 2", "i"},
		{"trailing text after the step is not validated here", "for i = 1 to 10 step 2 extra", "i"},
		{"missing range end", "for i = 1 to", ""},
		{"no to keyword", "for i = 1", ""},
		{"doubled assignment sign", "for i == 1 to 2", ""},
		{"two index names", "for i j = 1 to 2", ""},
		{"no index name", "for = 1 to 2", ""},
		{"to misspelled as too", "for i = 1 too 10", ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := forHeaderIndex(lineOf(t, test.header)); got != test.want {
				t.Fatalf("forHeaderIndex(%q) = %q, want %q", test.header, got, test.want)
			}
		})
	}
}

func TestNextIndexExtractsTheCloserName(t *testing.T) {
	tests := []struct {
		name   string
		closer string
		want   string
	}{
		{"with index", "next i", "i"},
		{"bare next", "next", ""},
		{"extra spaces", "next  i  ", "i"},
		{"folded spelling", "Next I", "I"},
		{"two names are kept verbatim", "next i j", "i j"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := nextIndex(test.closer); got != test.want {
				t.Fatalf("nextIndex(%q) = %q, want %q", test.closer, got, test.want)
			}
		})
	}
}
