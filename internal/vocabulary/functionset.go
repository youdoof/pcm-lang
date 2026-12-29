package vocabulary

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// FunctionSet is what the function files, the page of groups and the page of
// other names say together.
type FunctionSet struct {
	Groups FunctionGroups
	Files  []FunctionFile // sorted by name
	Others OtherNames
}

// warned are the functions that must carry a warning. An example on the page of
// such a function never calls it, except in a comment.
var warned = []string{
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
// first fault. The exemptions say which checks are off, and for which functions.
func ReadFunctionSet(docs string, keywords Keywords, exemptions Exemptions) (FunctionSet, error) {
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
	if err := exemptions.check(set.Files); err != nil {
		return FunctionSet{}, err
	}
	for _, f := range set.Files {
		_, evidence := os.Stat(filepath.Join(docs, filepath.FromSlash(evidencePath(f.Name.Text))))
		if evidence != nil && !errors.Is(evidence, fs.ErrNotExist) {
			return FunctionSet{}, evidence
		}
		if err := set.checkFile(f, keywords); err != nil {
			return FunctionSet{}, err
		}
		if err := exemptions.checkComplete(f, evidence == nil); err != nil {
			return FunctionSet{}, err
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

// checkFile checks a function file against the other pages.
func (s FunctionSet) checkFile(f FunctionFile, keywords Keywords) error {
	name := f.Name.Text
	group := s.Groups.find(f.Group.Text)
	switch {
	case group == nil:
		return f.Errorf(f.Group.Line, "%s", s.noGroup(f.Group.Text))
	case !f.Task.Missing() && !group.hasTask(f.Task.Text):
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

func (s FunctionSet) noGroup(name string) string {
	return fmt.Sprintf("%s has no group %q", filepath.Base(s.Groups.Path), name)
}

var (
	exampleFenceRe = regexp.MustCompile("^\\s*(?:```|~~~)")
	stringRe       = regexp.MustCompile(`"[^"]*"`)
)

// exampleCall returns the line of a function file on which a code block calls
// the function, or 0. As in CALYPSO, a comment starts at the first //, even
// inside quotes.
func exampleCall(f FunctionFile) int {
	call := regexp.MustCompile(`(?:^|[^A-Za-z0-9_])` + f.Name.Text + `\s*\(`)
	inCode := false
	for i, line := range strings.Split(f.Body, "\n") {
		if exampleFenceRe.MatchString(line) {
			inCode = !inCode
			continue
		}
		code, _, _ := strings.Cut(line, "//")
		if inCode && call.MatchString(stringRe.ReplaceAllString(code, `""`)) {
			return f.BodyLine + i
		}
	}
	return 0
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
		case s.Groups.find(name.Group) == nil:
			return s.Others.Errorf(name.Name.Line, "%s", s.noGroup(name.Group))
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
// the order of their page.
func (s FunctionSet) Functions() []Function {
	var functions []Function
	for _, group := range s.Groups.Groups {
		var files []Function
		for _, f := range s.Files {
			if f.Group.Text == group.Name.Text {
				files = append(files, f.function())
			}
		}
		for _, name := range s.Others.Names {
			if name.Group != group.Name.Text {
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

// function returns the facts in the form of the old table. The status is the
// stronger of the two labels that the table knew, and the citation has the
// section's title as long as the file has an old_citation.
func (f FunctionFile) function() Function {
	function := Function{
		Line:        f.Name.Line,
		Section:     f.Group.Text,
		Name:        f.Name.Text,
		Kind:        BuiltInFunction,
		Description: f.Description.Text,
		Citation:    f.Manual.Text,
		Status:      NeitherLabel,
		Notes:       f.OldNotes.Text,
		OwnFile:     true,
	}
	for _, call := range f.Calls {
		function.Calls = append(function.Calls, call.Text)
	}
	if !f.OldCitation.Missing() {
		function.Citation = f.OldCitation.Text
	}
	if f.Manual.Missing() {
		function.Kind = UndocumentedFunction
	}
	switch {
	case slices.Contains(f.Labels, LabelObserved):
		function.Status = Observed
	case slices.Contains(f.Labels, LabelDocumented):
		function.Status = Documented
	}
	return function
}

func (o OtherName) function() Function {
	return Function{
		Line:        o.Name.Line,
		Section:     o.Group,
		Name:        o.Name.Text,
		Kind:        o.Kind,
		Description: o.Description,
		Status:      o.Status,
		Notes:       o.Notes,
		Outside:     o.Outside,
	}
}
