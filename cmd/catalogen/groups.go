package main

import "pcm-lang/internal/vocabulary"

// functionGroup is a group of functions, with its names from A to Z.
type functionGroup struct {
	vocabulary.FunctionGroup
	functions   []vocabulary.Function // those with a file
	withoutPage []string              // its names in other-names.md
}

// groupFunctions returns the groups, each with its names in the order of
// functions. A name whose group is not on the page of groups is in none.
func groupFunctions(groups vocabulary.FunctionGroups, functions []vocabulary.Function) []functionGroup {
	var list []functionGroup
	for _, g := range groups.Groups {
		group := functionGroup{FunctionGroup: g}
		for _, f := range functions {
			switch {
			case f.Group != g.Name.Text:
			case f.OwnFile:
				group.functions = append(group.functions, f)
			default:
				group.withoutPage = append(group.withoutPage, f.Name)
			}
		}
		list = append(list, group)
	}
	return list
}
