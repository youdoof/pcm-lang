package vocabulary

import (
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
)

// FunctionGroups is what docs/reference/function-groups.md says: the groups of
// the functions, in the order in which a reader sees them.
type FunctionGroups struct {
	Path   string
	Intro  string // about all groups, Markdown; its links are relative to docs/reference/
	Groups []FunctionGroup
}

// FunctionGroup is one group: a heading, the text below it, and then a list of
// its tasks. A group with smaller groups below it may have no functions.
type FunctionGroup struct {
	Name  Field
	Level int     // of the heading: 2, or 3 for a smaller group
	Text  string  // Markdown; its links are relative to docs/reference/
	Tasks []Field // in the order in which a reader sees them; may be empty
}

// Errorf returns an error that names the page and a line of it.
func (g FunctionGroups) Errorf(line int, format string, args ...any) error {
	return pageErrorf(g.Path, line, format, args...)
}

func pageErrorf(path string, line int, format string, args ...any) error {
	return fmt.Errorf("%s: %w", path, lineErrorf(line, format, args...))
}

// find returns the group with a name, or nil.
func (g FunctionGroups) find(name string) *FunctionGroup {
	for i := range g.Groups {
		if g.Groups[i].Name.Text == name {
			return &g.Groups[i]
		}
	}
	return nil
}

func (g FunctionGroup) hasTask(name string) bool {
	return slices.ContainsFunc(g.Tasks, func(task Field) bool { return task.Text == name })
}

// ReadFunctionGroups reads and checks the page of groups at path.
func ReadFunctionGroups(path string) (FunctionGroups, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return FunctionGroups{}, err
	}
	return ParseFunctionGroups(path, string(content))
}

var groupHeadingRe = regexp.MustCompile(`^(#+) +(.+)$`)

// introMark stands above the part of the text over the first group that the docs
// site shows too. What stands above the mark is for the readers of the page alone.
const introMark = "<!-- The docs site shows the text from here to the first group. -->"

// ParseFunctionGroups reads and checks the content of the page of groups at
// path. Each ## or ### heading is a group, and each line below it that starts
// with "- " a task. The text below introMark is the Intro.
func ParseFunctionGroups(path, content string) (FunctionGroups, error) {
	page := FunctionGroups{Path: path}
	fail := func(line int, format string, args ...any) (FunctionGroups, error) {
		return FunctionGroups{}, pageErrorf(path, line, format, args...)
	}
	inIntro := false
	for i, text := range strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n") {
		line := i + 1
		if m := groupHeadingRe.FindStringSubmatch(text); m != nil {
			level, name := len(m[1]), strings.TrimSpace(m[2])
			switch {
			case level == 1 && len(page.Groups) == 0:
				continue
			case level != 2 && level != 3:
				return fail(line, "a group has a heading with ## or ###")
			case level == 3 && len(page.Groups) == 0:
				return fail(line, "a ### heading needs a ## heading above it")
			case page.find(name) != nil:
				return fail(line, "the group %q is there twice", name)
			}
			page.Groups = append(page.Groups, FunctionGroup{Name: Field{name, line}, Level: level})
			continue
		}
		if len(page.Groups) == 0 {
			if inIntro {
				page.Intro += text + "\n"
			}
			inIntro = inIntro || text == introMark
			continue
		}
		group := &page.Groups[len(page.Groups)-1]
		task, isTask := strings.CutPrefix(text, "- ")
		task = strings.TrimSpace(task)
		switch {
		case isTask && task == "":
			return fail(line, "the task has no name")
		case isTask && group.hasTask(task):
			return fail(line, "the group %q has the task %q twice", group.Name.Text, task)
		case isTask:
			group.Tasks = append(group.Tasks, Field{task, line})
		case len(group.Tasks) == 0:
			group.Text += text + "\n"
		case strings.TrimSpace(text) != "":
			return fail(line, "the group %q has text below its tasks", group.Name.Text)
		}
	}
	if len(page.Groups) == 0 {
		return fail(1, "the page has no group, a heading that starts with ##")
	}
	page.Intro = strings.TrimSpace(page.Intro)
	for i := range page.Groups {
		page.Groups[i].Text = strings.TrimSpace(page.Groups[i].Text)
	}
	return page, nil
}
