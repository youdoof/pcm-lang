package main

import (
	"slices"

	"pcm-lang/internal/vocabulary"
)

// functionGroup is a group of the list of all functions, with its names.
type functionGroup struct {
	vocabulary.FunctionGroup
	functions []vocabulary.Function
}

// listGroups returns the groups, each with its names in the order of functions.
// Names whose group is not on the page of groups follow, below a heading for each
// such group.
func listGroups(groups vocabulary.FunctionGroups, functions []vocabulary.Function) []functionGroup {
	var list []functionGroup
	for _, g := range groups.Groups {
		group := functionGroup{FunctionGroup: g}
		for _, f := range functions {
			if f.Group == g.Name.Text {
				group.functions = append(group.functions, f)
			}
		}
		list = append(list, group)
	}
	for _, f := range functions {
		if slices.ContainsFunc(groups.Groups, func(g vocabulary.FunctionGroup) bool { return g.Name.Text == f.Group }) {
			continue
		}
		if last := len(list) - 1; last < 0 || list[last].Name.Text != f.Group {
			list = append(list, functionGroup{FunctionGroup: vocabulary.FunctionGroup{Name: vocabulary.Field{Text: f.Group}, Level: 2}})
		}
		last := &list[len(list)-1]
		last.functions = append(last.functions, f)
	}
	return list
}
