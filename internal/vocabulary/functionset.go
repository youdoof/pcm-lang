package vocabulary

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
)

// FunctionSet is what the function files, the page of groups and the page of
// other names say together.
type FunctionSet struct {
	Groups FunctionGroups
	Files  []FunctionFile // sorted by name
	Others OtherNames
}

// Warned are the functions that must carry a warning. An example on the page of
// such a function never calls it, except in a comment.
var Warned = []string{
	"changeStylusNo", "changeStylusSystem", "cmmosCommand", "copyFile", "deleteFile", "executeCode", "executeWS",
	"lowerableRT", "measureMTMValue", "positionCMM", "positionRS", "rotateAbsolute", "rotateReference",
	"rotateWithDriveFree", "setNewGeoStatToActualProbe", "setNewRadiusToActualProbe", "setRecheckMode", "stepRS",
}

// evidencePath returns the path of a function's evidence file in the docs folder.
func evidencePath(function string) string {
	return path.Join("evidence", "functions", function+".md")
}

// ReadFunctionSet reads and checks the files about functions in the folder docs:
// reference/functions/<name>.md, reference/function-groups.md and
// reference/other-names.md. It checks them alone and together, and against the
// keywords and the evidence files. The error names the file and the line of the
// first fault. The functions in warned need a warning, and no other has one: the
// generator gives Warned. The files of the functions in unfinished need not be
// complete yet: the list in tools/ratchet/pages-to-do.txt names them.
func ReadFunctionSet(docs string, keywords Keywords, warned, unfinished []string) (FunctionSet, error) {
	reference := filepath.Join(docs, "reference")
	var set FunctionSet
	var err error
	if set.Groups, err = ReadFunctionGroups(filepath.Join(reference, "function-groups.md")); err != nil {
		return FunctionSet{}, err
	}
	if set.Others, err = ReadOtherNames(filepath.Join(reference, "other-names.md")); err != nil {
		return FunctionSet{}, err
	}
	if set.Files, err = readFunctionFiles(filepath.Join(reference, "functions")); err != nil {
		return FunctionSet{}, err
	}
	if err := set.checkWarned(warned); err != nil {
		return FunctionSet{}, err
	}
	for i := range set.Files {
		evidence := evidencePath(set.Files[i].Name.Text)
		switch _, err := os.Stat(filepath.Join(docs, filepath.FromSlash(evidence))); {
		case err == nil:
			set.Files[i].Evidence = evidence
		case !errors.Is(err, fs.ErrNotExist):
			return FunctionSet{}, err
		}
		f := set.Files[i]
		if err := set.checkFile(f, keywords, warned); err != nil {
			return FunctionSet{}, err
		}
		if !slices.Contains(unfinished, f.Name.Text) {
			if err := f.checkComplete(warned); err != nil {
				return FunctionSet{}, err
			}
		}
	}
	if err := set.checkOthers(keywords); err != nil {
		return FunctionSet{}, err
	}
	if err := set.checkTasks(); err != nil {
		return FunctionSet{}, err
	}
	return set, nil
}

// readFunctionFiles reads the function files in a folder, sorted by name.
func readFunctionFiles(dir string) ([]FunctionFile, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var files []FunctionFile
	for _, entry := range entries {
		path := filepath.Join(dir, entry.Name())
		if entry.IsDir() || filepath.Ext(path) != ".md" {
			return nil, fmt.Errorf("%s: want <function>.md", path)
		}
		f, err := ReadFunctionFile(path)
		if err != nil {
			return nil, err
		}
		files = append(files, f)
	}
	return files, nil
}

// checkWarned refuses a name that is on neither kind of page: a misspelled one
// would leave a risky function without its warning.
func (s FunctionSet) checkWarned(warned []string) error {
	for _, name := range warned {
		if !slices.ContainsFunc(s.Files, func(f FunctionFile) bool { return f.Name.Text == name }) &&
			!slices.ContainsFunc(s.Others.Names, func(o OtherName) bool { return o.Name.Text == name }) {
			return fmt.Errorf("the list of functions with a warning names %q, which has no function file and is not in other-names.md", name)
		}
	}
	return nil
}

// checkFile checks a function file against the other pages.
func (s FunctionSet) checkFile(f FunctionFile, keywords Keywords, warned []string) error {
	name := f.Name.Text
	group := s.Groups.find(f.Group.Text)
	undocumented := f.Group.Text == undocumentedSection
	switch {
	case group == nil:
		return f.Errorf(f.Group.Line, "%s has no group %q", filepath.Base(s.Groups.Path), f.Group.Text)
	case undocumented && !f.Manual.Missing():
		return f.Errorf(f.Group.Line, "the manual documents %q, so its group is not %q", name, undocumentedSection)
	case !undocumented && f.Manual.Missing():
		return f.Errorf(f.Group.Line, "the manual does not document %q, so its group is %q", name, undocumentedSection)
	case f.Task.Missing():
		return f.Errorf(f.Name.Line, "the field task is missing")
	case !group.hasTask(f.Task.Text):
		return f.Errorf(f.Task.Line, "the group %q has no task %q in %s", f.Group.Text, f.Task.Text, filepath.Base(s.Groups.Path))
	case keywords.holds(name):
		return f.Errorf(f.Name.Line, "%q is also in keywords.md", name)
	case !slices.Contains(warned, name):
		if !f.Warning.Missing() {
			return f.Errorf(f.Warning.Line, "%q is not one of the functions with a warning", name)
		}
		return nil
	}
	if line := exampleCall(f); line != 0 {
		return f.Errorf(line, "the example calls %s: write // in front, because the function needs a warning", name)
	}
	return nil
}

// checkOthers checks the other names against the other pages. A word operator
// stands on the keywords page too.
func (s FunctionSet) checkOthers(keywords Keywords) error {
	lines := map[string]int{}
	for _, name := range s.Others.Names {
		text := name.Name.Text
		isFile := slices.ContainsFunc(s.Files, func(f FunctionFile) bool { return f.Name.Text == text })
		operator := name.Kind == WordOperator && keywords.holdsLogical(text)
		switch {
		case isFile:
			return s.Others.Errorf(name.Name.Line, "%q has a file of its own, %s.md, so it cannot stand here too", text, text)
		case lines[text] != 0:
			return s.Others.Errorf(name.Name.Line, "%q is there twice, first on line %d", text, lines[text])
		case keywords.holds(text) && !operator:
			return s.Others.Errorf(name.Name.Line, "%q is also in keywords.md", text)
		}
		lines[text] = name.Name.Line
	}
	return nil
}

// checkTasks checks that every task has a function.
func (s FunctionSet) checkTasks() error {
	for _, group := range s.Groups.Groups {
		for _, task := range group.Tasks {
			if !slices.ContainsFunc(s.Files, func(f FunctionFile) bool {
				return f.Group.Text == group.Name.Text && f.Task.Text == task.Text
			}) {
				return s.Groups.Errorf(task.Line, "no function has the task %q of the group %q", task.Text, group.Name.Text)
			}
		}
	}
	return nil
}

// Functions returns every name in the form the generated files are made from,
// in the order of the groups. Within a group a function with a file stands
// before the first other name that comes after it by name; the other names keep
// the order of their page. The names in a section of that page that is no group
// come last.
func (s FunctionSet) Functions() []Function {
	var functions []Function
	var groups []string
	for _, group := range s.Groups.Groups {
		groups = append(groups, group.Name.Text)
	}
	for _, section := range otherSections {
		if !slices.Contains(groups, section) {
			groups = append(groups, section)
		}
	}
	for _, group := range groups {
		var files []Function
		for _, f := range s.Files {
			if f.Group.Text == group {
				files = append(files, f.function())
			}
		}
		for _, name := range s.Others.Names {
			if name.Group != group {
				continue
			}
			for len(files) > 0 && files[0].Name < name.Name.Text {
				functions = append(functions, files[0])
				files = files[1:]
			}
			functions = append(functions, name.function())
		}
		functions = append(functions, files...)
	}
	return functions
}

// function returns the facts for the generated files. The status is the stronger
// of the labels: a run, then use, then the manual, and the citation has the
// section's title as long as the file has an old_citation. Until then the labels
// cover the name alone, so the function has none for its card.
func (f FunctionFile) function() Function {
	function := Function{
		Group:       f.Group.Text,
		Task:        f.Task.Text,
		Name:        f.Name.Text,
		Kind:        BuiltInFunction,
		Description: f.Description.Text,
		Repeats:     f.Repeats,
		Manual:      f.Manual.Text,
		Evidence:    f.Evidence,
		Citation:    f.Manual.Text,
		Status:      NeitherLabel,
		Warning:     f.Warning.Text,
		Notes:       f.OldNotes.Text,
		OwnFile:     true,
	}
	for _, call := range f.Calls {
		function.Calls = append(function.Calls, call.Text)
	}
	for _, a := range f.Arguments {
		function.Arguments = append(function.Arguments, FunctionValue{a.Name.Text, a.Type.Text, a.Text.Text})
	}
	if f.Returns != nil {
		function.Returns = &FunctionValue{Type: f.Returns.Type.Text, Text: f.Returns.Text.Text}
	}
	if f.OldCitation.Missing() {
		function.Labels = f.Labels
	} else {
		function.Citation = f.OldCitation.Text
	}
	if f.Manual.Missing() {
		function.Kind = UndocumentedFunction
	}
	switch {
	case slices.Contains(f.Labels, LabelObserved):
		function.Status = Observed
	case slices.Contains(f.Labels, LabelKnownFromUse):
		function.Status = KnownFromUse
	case slices.Contains(f.Labels, LabelDocumented):
		function.Status = Documented
	}
	return function
}

func (o OtherName) function() Function {
	return Function{
		Group:       o.Group,
		Name:        o.Name.Text,
		Kind:        o.Kind,
		Description: o.Description,
		Status:      o.Status,
		Notes:       o.Notes,
		Outside:     o.Outside,
	}
}
