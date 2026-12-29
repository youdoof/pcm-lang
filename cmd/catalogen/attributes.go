package main

import (
	"fmt"

	"pcm-lang/internal/vocabulary"
)

// checkAttributes returns an error when an attribute names a function that
// docs/reference/ does not list.
func checkAttributes(attributes []vocabulary.Attribute, entries []entry) error {
	listed := map[string]bool{}
	for _, e := range entries {
		listed[e.name] = true
	}
	for _, attribute := range attributes {
		for _, function := range attribute.Functions {
			if !listed[function] {
				return fmt.Errorf("attribute %q names function %q, which docs/reference/ does not list", attribute.Name, function)
			}
		}
	}
	return nil
}
