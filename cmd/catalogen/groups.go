package main

import (
	"fmt"
	"os"
	"strings"

	"pcm-lang/internal/vocabulary"
)

// functionGroup is a heading of the functions page that has names below it, or
// smaller groups.
type functionGroup struct {
	name      string
	level     int    // of the heading: 2, or 3 for a smaller group
	text      string // Markdown between the heading and the names; its links are relative to docs/reference/
	functions []vocabulary.Function
}

// readGroups returns the groups of the functions page at path, with their
// names, in page order.
func readGroups(path string) ([]functionGroup, error) {
	functions, err := vocabulary.ReadFunctions(path)
	if err != nil {
		return nil, err
	}
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	bySection := map[string][]vocabulary.Function{}
	for _, f := range functions {
		bySection[f.Section] = append(bySection[f.Section], f)
	}
	var groups []functionGroup
	sections := pageSections(string(content))
	for i, s := range sections {
		names := bySection[s.heading]
		aboveGroups := i+1 < len(sections) && sections[i+1].level > s.level && len(bySection[sections[i+1].heading]) > 0
		if s.level < 2 || len(names) == 0 && !aboveGroups {
			continue
		}
		text, err := groupText(s)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		groups = append(groups, functionGroup{s.heading, s.level, text, names})
	}
	return groups, nil
}

// groupText returns the text above the names of a group. Text below them has no
// place on the site, so it is an error.
func groupText(s pageSection) (string, error) {
	var text []string
	inNames := false
	for _, line := range s.lines {
		switch {
		case strings.HasPrefix(line.text, "|"):
			inNames = true
		case !inNames:
			text = append(text, line.text)
		case strings.TrimSpace(line.text) != "":
			return "", fmt.Errorf("%q has text below its names: %q", s.heading, line.text)
		}
	}
	return strings.TrimSpace(strings.Join(text, "\n")), nil
}
