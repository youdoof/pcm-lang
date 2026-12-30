package main

import (
	"regexp"
	"slices"
	"strings"

	"pcm-lang/internal/markdown"
	"pcm-lang/internal/vocabulary"
	"pcm-lang/tools/highlight"
)

// siteFunctions is what the docs site shows of the functions. The layout
// in site/layouts/function/ and the shortcode functions-list.html read it.
type siteFunctions struct {
	Comment   string         `json:"information_for_contributors"`
	Functions []siteFunction `json:"functions"`
	Intro     string         `json:"groups_intro"` // about the groups; Markdown, with links relative to docs/reference/
	Groups    []siteGroup    `json:"groups"`       // the list of all functions, in its order
}

// siteGroup is a group of the list of all functions, or a section of
// other-names.md whose names are in no group.
type siteGroup struct {
	Name  string     `json:"name"`
	Level int        `json:"level"` // of its heading
	Page  string     `json:"page"`  // the site's path of its overview; empty when it has no tasks
	Text  string     `json:"text"`  // Markdown; its links are relative to docs/reference/
	Tasks []siteTask `json:"tasks"`
	Names []siteName `json:"names"`
}

// siteTask is a task of a group, with the names of its functions. Each has a page
// of its own.
type siteTask struct {
	Name      string   `json:"name"`
	Functions []string `json:"functions"`
}

// siteName is one name in the list of all functions.
type siteName struct {
	Name string `json:"name"`
	// The description of a function with a page of its own, the notes of any
	// other name. Markdown; its links are relative to docs/reference/.
	Text string `json:"text"`
	// Where Text comes from when the name has a page, or a run or use behind it:
	// the "manual", the "run", the "use", or the "page" itself. The note of the
	// badge says so.
	From   string            `json:"description_from"`
	Status vocabulary.Status `json:"status"`
	Page   string            `json:"page"` // the site's path of the page the name leads to, with an anchor if need be
}

// describedElsewhere is the page of the site that describes each kind of name
// that is no function.
var describedElsewhere = map[vocabulary.FunctionKind]string{
	vocabulary.WordOperator: "/reference/core-syntax#combine-conditions",
	vocabulary.BlockName:    "/reference/control-flow",
}

// siteFunction is one function that has a page of its own on the site.
type siteFunction struct {
	Name        string             `json:"name"`
	Calls       []string           `json:"calls"` // in the notation of the function files; empty when nobody knows how to call it
	Arguments   []siteValue        `json:"arguments"`
	Repeats     int                `json:"repeats"`  // how many arguments a last ... repeats together; 0 for one
	Returns     *siteValue         `json:"returns"`  // null when it returns nothing or nobody knows
	Labels      []vocabulary.Label `json:"labels"`   // of the card; empty as long as they cover the name alone, which has its status
	Manual      string             `json:"manual"`   // the pages; empty when the manual lacks the function
	Evidence    string             `json:"evidence"` // the repo path of its evidence file, if there is one
	Description string             `json:"description"`
	Group       string             `json:"group"`
	Task        string             `json:"task"`
	Citation    string             `json:"citation"`
	Status      vocabulary.Status  `json:"status"`
	Warning     string             `json:"warning"` // Markdown, as notes
	Notes       string             `json:"notes"`   // Markdown; its links are relative to docs/reference/
	ReadMore    []siteSection      `json:"read_more"`
}

// siteValue is an argument of a function, or what it returns, which has no name.
// Type and text are empty as long as the page is not rewritten.
type siteValue struct {
	Name string `json:"name,omitempty"`
	Type string `json:"type"`
	Text string `json:"text"` // Markdown, as notes
}

// setCard fills in the facts of a function's card.
func (s *siteFunction) setCard(f vocabulary.Function) {
	// Never nil, which JSON would write as null.
	s.Calls, s.Arguments, s.Labels = append([]string{}, f.Calls...), []siteValue{}, append([]vocabulary.Label{}, f.Labels...)
	for _, a := range f.Arguments {
		s.Arguments = append(s.Arguments, siteValue(a))
	}
	if f.Returns != nil {
		returns := siteValue(*f.Returns)
		s.Returns = &returns
	}
	s.Repeats, s.Manual = f.Repeats, f.Manual
	if f.Evidence != "" {
		s.Evidence = "docs/" + f.Evidence
	}
}

// listedName returns what the list of all functions shows of a name.
func listedName(f vocabulary.Function) siteName {
	name := siteName{Name: f.Name, Text: f.Notes, Status: f.Status}
	switch {
	case describedElsewhere[f.Kind] != "":
		name.From, name.Page = "page", describedElsewhere[f.Kind]
	case f.OwnFile:
		name.Text, name.From, name.Page = f.Description, "manual", "/reference/functions/"+f.Name
		if f.Citation == "" {
			name.From = withoutManual(f.Status)
		}
	default:
		name.From = withoutManual(f.Status)
	}
	return name
}

// withoutManual returns where a text comes from that the manual does not have, ""
// when nothing is behind it.
func withoutManual(status vocabulary.Status) string {
	switch {
	case status.Untested():
		return ""
	case status == vocabulary.KnownFromUse:
		return "use"
	}
	return "run"
}

// renderSiteFunctions returns the data of the site's function pages, sorted by
// name, and of its list of all functions.
func renderSiteFunctions(p pages) ([]byte, error) {
	data := siteFunctions{Comment: generatedNote, Intro: p.groupsIntro}
	var names []string
	for _, f := range p.functions {
		if f.OwnFile {
			names = append(names, f.Name)
		}
	}
	sections := readMore(p.topics, names, p.attributes)
	for _, f := range p.functions {
		if f.OwnFile {
			function := siteFunction{
				Name:        f.Name,
				Description: f.Description,
				Group:       f.Group,
				Task:        f.Task,
				Citation:    f.Citation,
				Status:      f.Status,
				Warning:     f.Warning,
				Notes:       f.Notes,
				ReadMore:    append([]siteSection{}, sections[f.Name]...),
			}
			function.setCard(f)
			data.Functions = append(data.Functions, function)
		}
	}
	for _, g := range p.groups {
		names := []siteName{} // never nil, which JSON would write as null
		for _, f := range g.functions {
			names = append(names, listedName(f))
		}
		group := siteGroup{Name: g.Name.Text, Level: g.Level, Text: g.Text, Tasks: tasksOf(g), Names: names}
		if len(group.Tasks) > 0 {
			group.Page = "/reference/functions/" + strings.Trim(notInAddress.ReplaceAllString(strings.ToLower(g.Name.Text), "-"), "-")
		}
		data.Groups = append(data.Groups, group)
	}
	return encodeJSON(data)
}

// notInAddress is what a hyphen replaces in the address of a group's overview.
var notInAddress = regexp.MustCompile(`[^a-z0-9]+`)

// tasksOf returns the tasks of a group in the order of the page of groups, each
// with its functions in the order of the list.
func tasksOf(g functionGroup) []siteTask {
	tasks := []siteTask{} // never nil, which JSON would write as null
	for _, name := range g.Tasks {
		task := siteTask{Name: name.Text}
		for _, f := range g.functions {
			if f.Task == name.Text {
				task.Functions = append(task.Functions, f.Name)
			}
		}
		tasks = append(tasks, task)
	}
	return tasks
}

// functionFileParts are the parts a function file may hold below its block, in
// the order the site shows them.
var functionFileParts = []string{"## Example", "## Common mistake", "## Notes"}

// oldFileParts are those of a file whose page is still to be rewritten: the old
// text goes with it.
var oldFileParts = []string{"## Example", "## Common mistake", "## Behavior", "## Notes"}

// checkParts checks the text below the block of a function file. It holds
// nothing but functionFileParts, or oldFileParts when the file is unfinished,
// because the function's page shows it below the parts made from the block. It can
// be empty.
func checkParts(f vocabulary.FunctionFile, unfinished bool) error {
	parts := functionFileParts
	if unfinished {
		parts = oldFileParts
	}
	refuse := func(line int, text, why string) error {
		return f.Errorf(f.BodyLine+line-1, "%q: %s %q", text, why, parts)
	}
	const only, once = "the text holds only the parts", "each part stands once, in this order:"
	sections := markdown.Sections(f.Body)
	for _, line := range sections[0].Lines {
		if strings.TrimSpace(line.Text) != "" {
			return refuse(line.Number, line.Text, only)
		}
	}
	next := 0
	for _, s := range sections[1:] {
		if s.Level > 2 && next > 0 {
			continue // a smaller heading within a part
		}
		heading := strings.Repeat("#", s.Level) + " " + s.Heading
		part := slices.Index(parts, heading)
		if part < 0 {
			return refuse(s.Line, heading, only)
		}
		if part < next {
			return refuse(s.Line, heading, once)
		}
		if heading == "## Notes" && !f.OldNotes.Missing() {
			return f.Errorf(f.BodyLine+s.Line-1, "%q: the notes also stand in old_notes, on line %d", heading, f.OldNotes.Line)
		}
		next = part + 1
	}
	return nil
}

// themesNote opens the theme file, which comes from the palette alone.
const themesNote = "Generated by cmd/catalogen from tools/highlight/palette.json. Do not edit: run make generate."

// siteThemes is the light and the dark theme that Shiki colours PCM with.
type siteThemes struct {
	Comment string      `json:"information_for_contributors"`
	Themes  []siteTheme `json:"themes"`
}

type siteTheme struct {
	Name       string          `json:"name"`
	Type       string          `json:"type"`
	Foreground string          `json:"fg"`
	Background string          `json:"bg"`
	Settings   []siteThemeRule `json:"settings"`
}

type siteThemeRule struct {
	Scope    string         `json:"scope"`
	Settings siteThemeStyle `json:"settings"`
}

type siteThemeStyle struct {
	Foreground string `json:"foreground"`
	FontStyle  string `json:"fontStyle,omitempty"`
}

// renderSiteThemes returns the site's themes over the scopes of the VS Code
// grammar, in the colours of the shared palette.
func renderSiteThemes(p pages) ([]byte, error) {
	theme := func(mode string, colour func(highlight.Colours) string) siteTheme {
		t := siteTheme{
			Name:       "pcm-" + mode,
			Type:       mode,
			Foreground: colour(p.palette.Classes[highlight.Plain].Colours),
			Background: colour(p.palette.Background),
		}
		for _, class := range highlight.Classes() {
			scope, ok := scopes[class]
			if !ok {
				continue // plain text has no scope
			}
			// The second scope of an undocumented function is for the themes of VS Code.
			scope, _, _ = strings.Cut(scope, " ")
			style := siteThemeStyle{Foreground: colour(p.palette.Classes[class].Colours)}
			if p.palette.Classes[class].Underline {
				style.FontStyle = "underline"
			}
			t.Settings = append(t.Settings, siteThemeRule{scope, style})
		}
		return t
	}
	return encodeJSON(siteThemes{themesNote, []siteTheme{
		theme("light", func(c highlight.Colours) string { return c.Light }),
		theme("dark", func(c highlight.Colours) string { return c.Dark }),
	}})
}
