package main

import "pcm-lang/internal/vocabulary"

// functionGroup is a group of the list of all functions, with its names. One
// that only stands above smaller groups has none.
type functionGroup struct {
	vocabulary.FunctionGroup
	functions []vocabulary.Function
}

// listGroups returns the groups, each with its names in the order of functions.
func listGroups(groups vocabulary.FunctionGroups, functions []vocabulary.Function) []functionGroup {
	var list []functionGroup
	for _, g := range groups.Groups {
		group := functionGroup{FunctionGroup: g}
		for _, f := range functions {
			if f.Section == g.Name.Text {
				group.functions = append(group.functions, f)
			}
		}
		list = append(list, group)
	}
	return list
}
