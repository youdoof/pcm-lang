package vocabulary

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// FunctionFile is what docs/reference/functions/<name>.md says about one
// function: the facts in the YAML block at its top, and the Markdown below it.
type FunctionFile struct {
	Path        string
	Name        Field // the same as the file name
	Group       Field
	Task        Field   // missing only in a file that ReadFunctionSet refuses
	Description Field   // ends with a full stop; missing without a card
	Calls       []Field // the call forms; at least one, or none without a card

	// Arguments has one entry for each name in the call forms, in the order in
	// which the forms first name them.
	Arguments     []Argument
	ArgumentsLine int

	Repeats     int // how many arguments a last ... repeats together; 0 when the file does not say
	RepeatsLine int
	Returns     *Returns // nil when it returns nothing or nobody knows
	Labels      []Label  // one or two, or none without a card
	LabelsLine  int
	Manual      Field  // the pages; missing exactly when LabelDocumented is
	Warning     Field  // may be missing
	OldNotes    Field  // may be missing; the notes of the function's row in the old table
	OldCitation Field  // may be missing; the row's citation: the manual's section and the pages of Manual
	Evidence    string // the path of its evidence file in the docs folder, if there is one; ReadFunctionSet sets it
	Body        string // everything below the block, unchanged, line ends included
	BodyLine    int    // the line of the file on which Body starts
}

// Field is the value of one field and the line it stands on. A field that the
// file leaves out is the zero Field; a field that is there is never empty.
type Field struct {
	Text string
	Line int
}

// Missing reports whether the file leaves the field out.
func (f Field) Missing() bool { return f.Line == 0 }

// HasCard reports whether the file says anything about how to call the function.
// Without a card the function is not tested.
func (f FunctionFile) HasCard() bool {
	return !f.Description.Missing() || len(f.Calls) > 0 || len(f.Arguments) > 0 || f.Returns != nil ||
		len(f.Labels) > 0 || !f.Manual.Missing()
}

// Argument is one argument of a function. Name is always there.
type Argument struct {
	Name Field // as in the call forms, without brackets
	Type Field // may be missing
	Text Field // may be missing
}

// Returns is what a function returns.
type Returns struct {
	Line int   // the line of the field returns
	Type Field // may be missing
	Text Field
}

// Label says where the facts of a function file come from.
type Label string

const (
	LabelDocumented   Label = "Documented"
	LabelObserved     Label = "Observed in CALYPSO"
	LabelKnownFromUse Label = "Known from use"
)

// Errorf returns an error that names the file and a line of it. For a field
// that is missing, pass the line of what lacks it, such as its argument's Name.
func (f FunctionFile) Errorf(line int, format string, args ...any) error {
	return fmt.Errorf("%s: %w", f.Path, lineErrorf(line, format, args...))
}

func lineErrorf(line int, format string, args ...any) error {
	return fmt.Errorf("line %d: %w", line, fmt.Errorf(format, args...))
}

// ReadFunctionFile reads and checks the function file at path.
func ReadFunctionFile(path string) (FunctionFile, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return FunctionFile{}, err
	}
	return ParseFunctionFile(path, string(content))
}

// ParseFunctionFile reads and checks the content of the function file at path.
// The error names the file and the line of the first fault. The block is YAML,
// but only the few shapes these files use are read, and any other is refused.
func ParseFunctionFile(path, content string) (FunctionFile, error) {
	f := FunctionFile{Path: path}
	if err := f.parse(content); err != nil {
		return FunctionFile{}, fmt.Errorf("%s: %w", path, err)
	}
	return f, nil
}

func (f *FunctionFile) parse(content string) error {
	block, err := f.cutBlock(content)
	if err != nil {
		return err
	}
	fields, err := parseFields(block, 0, blockFields)
	if err != nil {
		return err
	}
	for _, field := range fields {
		if err := f.set(field); err != nil {
			return err
		}
	}
	return f.check()
}

// check checks what the fields must be, alone and together.
func (f *FunctionFile) check() error {
	present := map[string]bool{
		"name": !f.Name.Missing(), "group": !f.Group.Missing(),
	}
	card := f.HasCard()
	if card {
		present["description"], present["calls"], present["labels"] = !f.Description.Missing(), len(f.Calls) > 0, len(f.Labels) > 0
	}
	for _, field := range blockFields {
		if there, required := present[field]; required && !there {
			return lineErrorf(f.BodyLine-1, "the field %s is missing", field)
		}
	}
	if file := filepath.Base(f.Path); f.Name.Text+".md" != file {
		return lineErrorf(f.Name.Line, "the name %q is not the file's name, %q", f.Name.Text, strings.TrimSuffix(file, ".md"))
	}
	if card && !strings.HasSuffix(f.Description.Text, ".") {
		return lineErrorf(f.Description.Line, "description: want a full stop at the end")
	}
	if err := f.checkCalls(); err != nil {
		return err
	}
	if err := f.checkArguments(); err != nil {
		return err
	}
	if f.Returns != nil {
		if err := checkType(f.Returns.Type); err != nil {
			return err
		}
		if f.Returns.Text.Missing() {
			return lineErrorf(f.Returns.Line, "returns has no text")
		}
	}
	documented := slices.Contains(f.Labels, LabelDocumented)
	switch {
	case f.Repeats != 0 && f.Name.Text != repeatsFunction:
		return lineErrorf(f.RepeatsLine, "repeats goes only with %s", repeatsFunction)
	case documented && f.Manual.Missing():
		return lineErrorf(f.LabelsLine, "the label %s needs the field manual", LabelDocumented)
	case !documented && !f.Manual.Missing():
		return lineErrorf(f.Manual.Line, "manual goes only with the label %s", LabelDocumented)
	case documented && !manualRe.MatchString(f.Manual.Text):
		return lineErrorf(f.Manual.Line, "manual: want p. 1-N or pp. 1-N–1-M, got %q", f.Manual.Text)
	case !f.OldCitation.Missing() && f.Manual.Missing():
		return lineErrorf(f.OldCitation.Line, "old_citation goes only with the field manual")
	case !f.OldCitation.Missing() && !f.oldCitationFits():
		return lineErrorf(f.OldCitation.Line, "old_citation: want “Section” (%s), with the pages of manual, got %q", f.Manual.Text, f.OldCitation.Text)
	case strings.HasPrefix(f.Warning.Text, "Warning:"):
		return lineErrorf(f.Warning.Line, `warning: leave out "Warning:", which the page adds`)
	}
	return nil
}

// oldCitationFits reports whether the old citation gives the pages of Manual.
func (f *FunctionFile) oldCitationFits() bool {
	m := citationRe.FindStringSubmatch(f.OldCitation.Text)
	return m != nil && m[1] == f.Manual.Text
}

// repeatsFunction is the one function whose last ... repeats more than one
// argument.
const repeatsFunction = "inquireParameterList"

var manualRe = regexp.MustCompile(`^(?:p\. 1-\d+|pp\. 1-\d+–1-\d+)$`)

func (f *FunctionFile) checkCalls() error {
	for i, call := range f.Calls {
		if err := checkCall(call.Text, f.Name.Text); err != nil {
			return lineErrorf(call.Line, "calls: %w", err)
		}
		if slices.ContainsFunc(f.Calls[:i], func(other Field) bool { return other.Text == call.Text }) {
			return lineErrorf(call.Line, "calls: `%s` is there twice", call.Text)
		}
	}
	return nil
}

// checkArguments checks that the arguments are those the call forms name, in
// the order in which the forms first name them, and checks their types.
func (f *FunctionFile) checkArguments() error {
	var named []string
	for _, call := range f.Calls {
		for _, name := range parameterNames(call.Text) {
			if !slices.Contains(named, name) {
				named = append(named, name)
			}
		}
	}
	if len(f.Arguments) == 0 && len(named) > 0 {
		return lineErrorf(f.Calls[0].Line-1, "the field arguments is missing, but a call form names %q", named[0])
	}
	seen := map[string]bool{}
	for _, a := range f.Arguments {
		switch {
		case !slices.Contains(named, a.Name.Text):
			return lineErrorf(a.Name.Line, "no call form has an argument %q", a.Name.Text)
		case seen[a.Name.Text]:
			return lineErrorf(a.Name.Line, "the argument %q is there twice", a.Name.Text)
		}
		seen[a.Name.Text] = true
		if err := checkType(a.Type); err != nil {
			return err
		}
	}
	for _, name := range named {
		if !seen[name] {
			return lineErrorf(f.ArgumentsLine, "arguments lacks %q, which a call form names", name)
		}
	}
	for i, a := range f.Arguments {
		if a.Name.Text != named[i] {
			return lineErrorf(a.Name.Line, "the argument %q stands where the call forms name %q", a.Name.Text, named[i])
		}
	}
	return nil
}

// parameterNames returns the names in a call form that checkCall takes,
// without brackets.
func parameterNames(call string) []string {
	_, list, _ := strings.Cut(call, "(")
	list, _, _ = strings.Cut(list, ")")
	var names []string
	for _, parameter := range strings.Split(list, ", ") {
		if m := parameterRe.FindStringSubmatch(parameter); m != nil {
			names = append(names, m[1]+m[2])
		}
	}
	return names
}

// unknownType stands for a type that nobody can say.
const unknownType = "unknown"

var valueTypes = []string{"String", "Number", "Boolean", "List", "Point", "Any"}

// checkType checks a type, which may be missing. Several types are joined as
// "String or Number", or "String, Number or Boolean".
func checkType(field Field) error {
	if field.Missing() || field.Text == unknownType {
		return nil
	}
	types := strings.Split(field.Text, " or ")
	if len(types) == 2 {
		types = append(strings.Split(types[0], ", "), types[1])
	}
	for i, name := range types {
		if !slices.Contains(valueTypes, name) || slices.Contains(types[:i], name) {
			last := len(valueTypes) - 1
			return lineErrorf(field.Line, `unknown type %q; want %s or %s, several joined as "String or Number", or %s alone`,
				field.Text, strings.Join(valueTypes[:last], ", "), valueTypes[last], unknownType)
		}
	}
	return nil
}

// blockLine is one line of the block, without its line end.
type blockLine struct {
	text   string
	number int
}

// cutBlock returns the lines between the two --- lines, and keeps what stands
// below them as the body.
func (f *FunctionFile) cutBlock(content string) ([]blockLine, error) {
	var block []blockLine
	const fence = "---"
	for number, rest := 1, content; rest != ""; number++ {
		var line string
		line, rest, _ = strings.Cut(rest, "\n")
		line = strings.TrimSuffix(line, "\r")
		switch {
		case number == 1 && line != fence:
			return nil, lineErrorf(1, "the file must start with a line that holds only %s", fence)
		case number == 1:
		case line == fence:
			f.Body, f.BodyLine = rest, number+1
			return block, nil
		default:
			if err := checkCharacters(line); err != nil {
				return nil, lineErrorf(number, "%w", err)
			}
			block = append(block, blockLine{line, number})
		}
	}
	if content == "" {
		return nil, lineErrorf(1, "the file must start with a line that holds only %s", fence)
	}
	return nil, lineErrorf(1, "the block needs a closing line that holds only %s", fence)
}

// checkCharacters refuses what YAML does not allow in a line, or takes for the
// end of one.
func checkCharacters(line string) error {
	if !utf8.ValidString(line) {
		return errors.New("the line is not valid UTF-8")
	}
	for _, r := range line {
		if unicode.IsControl(r) || strings.ContainsRune("\u2028\u2029\uFEFF", r) {
			return fmt.Errorf("%q may not stand in the block", r)
		}
	}
	return nil
}

// blockField is one field as the block writes it: what stands behind its name,
// and the lines indented below it.
type blockField struct {
	name   string
	line   int
	inline string
	below  []blockLine
}

var blockFieldRe = regexp.MustCompile(`^([A-Za-z0-9_-]+):(?: (.*))?$`)

// The fields that the block, an argument and returns may hold.
var (
	blockFields = []string{"name", "group", "task", "description", "calls", "arguments", "repeats", "returns",
		"labels", "manual", "warning", "old_notes", "old_citation"}
	argumentFields = []string{"name", "type", "text"}
	returnsFields  = []string{"type", "text"}
)

// parseFields returns the fields that stand at an indent. Each must be one of
// known, and stand there once.
func parseFields(lines []blockLine, indent int, known []string) ([]blockField, error) {
	var fields []blockField
	margin := strings.Repeat(" ", indent)
	for _, line := range lines {
		if len(fields) > 0 && strings.HasPrefix(line.text, margin+" ") {
			last := &fields[len(fields)-1]
			last.below = append(last.below, line)
			continue
		}
		text, ok := strings.CutPrefix(line.text, margin)
		if !ok {
			return nil, lineErrorf(line.number, `want "field: value" indented by %d spaces, got %q`, indent, line.text)
		}
		m := blockFieldRe.FindStringSubmatch(text)
		switch {
		case m == nil && indent > 0 && strings.HasPrefix(text, " "):
			return nil, lineErrorf(line.number, `want "field: value" indented by %d spaces, got %q`, indent, line.text)
		case m == nil:
			return nil, lineErrorf(line.number, `want "field: value", got %q`, text)
		case !slices.Contains(known, m[1]):
			return nil, lineErrorf(line.number, "unknown field %q; want one of %s", m[1], strings.Join(known, ", "))
		case slices.ContainsFunc(fields, func(f blockField) bool { return f.name == m[1] }):
			return nil, lineErrorf(line.number, "the field %s is there twice", m[1])
		}
		fields = append(fields, blockField{name: m[1], line: line.number, inline: m[2]})
	}
	return fields, nil
}

// set reads one field of the block into f.
func (f *FunctionFile) set(field blockField) error {
	var err error
	switch field.name {
	case "name":
		f.Name, err = field.value()
	case "group":
		f.Group, err = field.value()
	case "task":
		f.Task, err = field.value()
	case "description":
		f.Description, err = field.value()
	case "calls":
		f.Calls, err = field.calls()
	case "arguments":
		f.Arguments, err = field.arguments()
		f.ArgumentsLine = field.line
	case "repeats":
		if field.inline != "2" || len(field.below) > 0 {
			return lineErrorf(field.line, "repeats: want 2, the number of arguments that repeat together")
		}
		f.Repeats, f.RepeatsLine = 2, field.line
	case "returns":
		f.Returns, err = field.returns()
	case "labels":
		f.Labels, err = field.labels()
		f.LabelsLine = field.line
	case "manual":
		f.Manual, err = field.value()
	case "warning":
		f.Warning, err = field.value()
	case "old_notes":
		f.OldNotes, err = field.value()
	case "old_citation":
		f.OldCitation, err = field.value()
	}
	return err
}

// emptyError refuses a field that has a name and no value.
func (field blockField) emptyError(line int) error {
	return lineErrorf(line, "%s is empty: give it a value or leave the field out", field.name)
}

// oneLineError refuses a value that goes on in lines below it.
func (field blockField) oneLineError(line int) error {
	return lineErrorf(line, "%s: a value stands on one line", field.name)
}

// value returns the value of a field that holds one.
func (field blockField) value() (Field, error) {
	if len(field.below) > 0 {
		return Field{}, field.oneLineError(field.below[0].number)
	}
	return field.scalar(field.inline, field.line)
}

// scalar returns the value that raw writes on a line.
func (field blockField) scalar(raw string, line int) (Field, error) {
	text, err := scalarText(raw)
	switch {
	case err != nil:
		return Field{}, lineErrorf(line, "%s: %w", field.name, err)
	case text == "":
		return Field{}, field.emptyError(line)
	}
	return Field{text, line}, nil
}

var (
	quotedRe    = regexp.MustCompile(`^"((?:[^"\\]|\\.)*)"$`)
	badEscapeRe = regexp.MustCompile(`^(?:[^\\]|\\["\\])*\\[^"\\]`)

	// notTextRe matches what YAML 1.1 or 1.2 reads as a number, a date, a
	// Boolean, nothing or a merge.
	notTextRe = regexp.MustCompile(`^(?:` +
		`(?i:yes|no|on|off|true|false|null)|[~=]|<<|` +
		`[-+]?[0-9.][0-9_.:]*(?:[eE][-+]?[0-9]+)?|[-+]?0[xob][0-9a-fA-F_]+|[-+]?\.(?i:inf|nan)|` +
		`[0-9]{4}-[0-9]{1,2}-[0-9]{1,2}(?:[Tt ].*)?` +
		`)$`)
)

// scalarText returns the text of a value, which is plain or in double quotes.
// It refuses a plain value that YAML would not read as this very text.
func scalarText(raw string) (string, error) {
	const quote = "put the value in double quotes: "
	switch {
	case raw != strings.TrimSpace(raw):
		return "", errors.New("a space or tab stands before or after the value")
	case strings.HasPrefix(raw, `"`):
		m := quotedRe.FindStringSubmatch(raw)
		if m == nil {
			return "", errors.New(`the value needs a double quote at its end, and none before it but as \"`)
		}
		if badEscapeRe.MatchString(m[1]) {
			return "", errors.New(`write \\ for a backslash and \" for a double quote; no other \ may stand in double quotes`)
		}
		return strings.NewReplacer(`\"`, `"`, `\\`, `\`).Replace(m[1]), nil
	case notTextRe.MatchString(raw):
		return "", errors.New(quote + "YAML reads it as something other than text")
	case raw != "" && strings.ContainsRune("-?:,[]{}#&*!|>'%@`", rune(raw[0])):
		return "", errors.New(quote + "YAML gives its first character a meaning")
	case strings.Contains(raw, ": "):
		return "", errors.New(quote + `it holds ": "`)
	case strings.HasSuffix(raw, ":"):
		return "", errors.New(quote + "it ends with a colon")
	case strings.Contains(raw, " #"):
		return "", errors.New(quote + `it holds " #"`)
	}
	return raw, nil
}

// items returns the lines of each item of a list. The first line of an item
// has its dash replaced by a space.
func (field blockField) items() ([][]blockLine, error) {
	switch {
	case field.inline != "":
		return nil, lineErrorf(field.line, `%s: want a list, each item on a line of its own below it, as "  - item"`, field.name)
	case len(field.below) == 0:
		return nil, field.emptyError(field.line)
	}
	var items [][]blockLine
	for _, line := range field.below {
		if text, ok := strings.CutPrefix(line.text, "  - "); ok {
			items = append(items, []blockLine{{"    " + text, line.number}})
			continue
		}
		if len(items) == 0 || !strings.HasPrefix(line.text, "   ") {
			return nil, lineErrorf(line.number, `%s: want an item as "  - item", got %q`, field.name, line.text)
		}
		items[len(items)-1] = append(items[len(items)-1], line)
	}
	return items, nil
}

func (field blockField) calls() ([]Field, error) {
	items, err := field.items()
	if err != nil {
		return nil, err
	}
	var calls []Field
	for _, item := range items {
		if len(item) > 1 {
			return nil, field.oneLineError(item[1].number)
		}
		call, err := field.scalar(item[0].text[4:], item[0].number)
		if err != nil {
			return nil, err
		}
		calls = append(calls, call)
	}
	return calls, nil
}

// values returns the values of the fields at an indent, by name.
func values(lines []blockLine, indent int, known []string) (map[string]Field, error) {
	fields, err := parseFields(lines, indent, known)
	if err != nil {
		return nil, err
	}
	byName := map[string]Field{}
	for _, field := range fields {
		if byName[field.name], err = field.value(); err != nil {
			return nil, err
		}
	}
	return byName, nil
}

func (field blockField) arguments() ([]Argument, error) {
	items, err := field.items()
	if err != nil {
		return nil, err
	}
	var arguments []Argument
	for _, item := range items {
		fields, err := values(item, 4, argumentFields)
		if err != nil {
			return nil, err
		}
		if fields["name"].Missing() {
			return nil, lineErrorf(item[0].number, "the argument has no name")
		}
		arguments = append(arguments, Argument{Name: fields["name"], Type: fields["type"], Text: fields["text"]})
	}
	return arguments, nil
}

func (field blockField) returns() (*Returns, error) {
	switch {
	case field.inline != "":
		return nil, lineErrorf(field.line, `returns: want its fields on lines of their own below it, as "  type: String"`)
	case len(field.below) == 0:
		return nil, field.emptyError(field.line)
	}
	fields, err := values(field.below, 2, returnsFields)
	if err != nil {
		return nil, err
	}
	return &Returns{Line: field.line, Type: fields["type"], Text: fields["text"]}, nil
}

var labelsRe = regexp.MustCompile(`^\[([^\[\],]+)(?:, ([^\[\],]+))?\]$`)

func (field blockField) labels() ([]Label, error) {
	m := labelsRe.FindStringSubmatch(field.inline)
	if m == nil || len(field.below) > 0 {
		return nil, lineErrorf(field.line, "labels: want one or two labels on this line, as [%s] or [%s, %s]",
			LabelDocumented, LabelDocumented, LabelObserved)
	}
	var labels []Label
	for _, text := range m[1:] {
		label := Label(text)
		switch label {
		case "":
			continue
		case LabelDocumented, LabelObserved, LabelKnownFromUse:
		default:
			return nil, lineErrorf(field.line, "unknown label %q; want %s, %s or %s", text, LabelDocumented, LabelObserved, LabelKnownFromUse)
		}
		if slices.Contains(labels, label) {
			return nil, lineErrorf(field.line, "the label %q is there twice", text)
		}
		labels = append(labels, label)
	}
	return labels, nil
}
