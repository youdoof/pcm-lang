// Package markdown reads the few things about a Markdown page that the checks
// and the generator need: its headings, their anchors, and which lines are code.
package markdown

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
)

// Section is a heading of a page with the lines up to the next heading, of any
// level.
type Section struct {
	Level   int    // 0 for the lines above the first heading
	Heading string // Markdown
	Anchor  string // the fragment GitHub gives the heading
	Line    int    // its line on the page, from 1
	Lines   []Line
}

// Line is one line below a heading.
type Line struct {
	Number int // from 1
	Text   string
	InCode bool // the line is in a code block, or opens one
}

var (
	// The whole line, because prose may start with "```text".
	fenceRe   = regexp.MustCompile("^```[a-z]*$")
	headingRe = regexp.MustCompile(`^#{1,6} +(.+)$`)
)

// Sections returns the sections of a page, in page order. The first holds the
// lines above the first heading.
func Sections(page string) []Section {
	sections := []Section{{}}
	uses := map[string]int{}
	inCode := false
	for i, line := range strings.Split(strings.ReplaceAll(page, "\r\n", "\n"), "\n") {
		if fenceRe.MatchString(line) {
			inCode = !inCode
		}
		if heading := headingRe.FindStringSubmatch(line); heading != nil && !inCode {
			anchor := headingAnchor(heading[1])
			uses[anchor]++
			if n := uses[anchor]; n > 1 {
				anchor = fmt.Sprintf("%s-%d", anchor, n-1)
			}
			level := strings.IndexByte(line, ' ')
			sections = append(sections, Section{Level: level, Heading: heading[1], Anchor: anchor, Line: i + 1})
			continue
		}
		last := &sections[len(sections)-1]
		last.Lines = append(last.Lines, Line{i + 1, line, inCode})
	}
	return sections
}

// headingAnchor returns the fragment GitHub gives the first heading with this
// text on a page.
func headingAnchor(heading string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r == ' ':
			return '-'
		case r == '-' || r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r):
			return unicode.ToLower(r)
		}
		return -1
	}, strings.TrimSpace(heading))
}

// Unit is a heading of level 1 to 3 with everything up to the next one. The
// checks look at a page in these parts.
type Unit struct {
	Anchor   string    // "" for the lines above the first heading
	Sections []Section // the heading's own section, and those of the smaller headings below it
}

// Units returns the units of a page, in page order.
func Units(page string) []Unit {
	var units []Unit
	for _, s := range Sections(page) {
		if s.Level > 3 {
			last := &units[len(units)-1]
			last.Sections = append(last.Sections, s)
			continue
		}
		units = append(units, Unit{s.Anchor, []Section{s}})
	}
	return units
}
