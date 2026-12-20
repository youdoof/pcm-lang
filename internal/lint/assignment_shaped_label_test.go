package lint

import "testing"

// TestAssignmentShapedLabel pins quirk 93: a jump label whose text holds an
// = assigns nothing, in either label form and at any depth, unless a goto in
// the script spells the label exactly.
func TestAssignmentShapedLabel(t *testing.T) {
	named := func(line int, label string) Finding {
		return Finding{line, Error, "This line is the jump label " + label + ", so it assigns nothing. To assign, drop the colon.", CheckAssignmentShapedLabel}
	}
	numbered := func(line int, label string) Finding {
		return Finding{line, Error, "This line is the jump label " + label + ", so it assigns nothing: a parameter name cannot start with a digit. To assign, use a target name that starts with a letter.", CheckAssignmentShapedLabel}
	}
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{"a named label holding = fires",
			"i=5:\n", []Finding{named(1, "i=5")}},
		{"a blank before the colon is dropped from the label named",
			"i=5 :\n", []Finding{named(1, "i=5")}},
		{"an indexed named label holding = fires",
			"a[1]=3:\n", []Finding{named(1, "a[1]=3")}},
		{"a named label inside a block fires",
			"if x > 0 then\ntotal=0:\nendif\n", []Finding{named(2, "total=0")}},
		{"a named label with no = is silent",
			"a[1]:\nx.y:\n", nil},
		{"a numbered label holding = fires",
			"5KM=K*10\n", []Finding{numbered(1, "5KM=K*10")}},
		{"a digit-led comma label holding = fires",
			"2,5=3\n", []Finding{numbered(1, "2,5=3")}},
		{"a numbered label ending in a colon keeps its colon",
			"5a=3:\n", []Finding{numbered(1, "5a=3:")}},
		{"a digit-led word before a spaced colon is a named label",
			"5a=3 :\n", []Finding{named(1, "5a=3")}},
		{"a numbered label in a for body fires, with no index reassignment (row 66)",
			"for i = 1 to 3\n5i=2\nnext i\n", []Finding{numbered(2, "5i=2")}},
		{"a numbered label with no = is silent",
			"5KM\n", nil},
		{"a goto spelling a named label exactly speaks for it",
			"goto j=2\nj=2:\n", nil},
		{"a goto after the label speaks for it too",
			"j=2:\nif x > 1 then\ngoto j=2\nendif\n", nil},
		{"a goto spelling a numbered label exactly speaks for it",
			"goto 7a=1\n7a=1\n", nil},
		{"a goto inside a block speaks for a top-level label",
			"if x > 0 then\ngoto j=2\nendif\nj=2:\n", nil},
		{"a goto differing in case does not speak for the label",
			"goto I=6\ni=6:\n", []Finding{
				{1, Error, "This goto names I=6, but the label at line 2 is i=6, and a jump matches label text exactly, case included. Write goto i=6, or rename the label.", CheckUnknownLabel},
				named(2, "i=6")}},
		{"a goto spelling another label does not speak for this one",
			"goto 5KM\n5KM\n5KM=K*10\n", []Finding{numbered(3, "5KM=K*10")}},
		{"the assignment the fix writes is silent",
			"i=5\n", nil},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			findings, _ := Analyze(test.source, Options{})
			checkFindings(t, findings, test.want)
		})
	}
}
