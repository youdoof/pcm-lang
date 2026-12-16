package lint

import (
	"regexp"
	"testing"
)

// TestCheckNamesAreUniqueKebabCase pins the shape ADR 0003 gives a check
// name: lower-case words joined by single hyphens, each name listed once.
func TestCheckNamesAreUniqueKebabCase(t *testing.T) {
	kebab := regexp.MustCompile(`^[a-z]+(-[a-z]+)*$`)
	seen := make(map[Check]bool, len(Checks))
	for _, check := range Checks {
		if !kebab.MatchString(string(check)) {
			t.Errorf("check name %q is not kebab-case", check)
		}
		if seen[check] {
			t.Errorf("check name %q is listed twice", check)
		}
		seen[check] = true
	}
}
