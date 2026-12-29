package vocabulary

import (
	"regexp"
	"strings"
)

var stringRe = regexp.MustCompile(`"[^"]*"`)

// exampleCall returns the line of a function file on which a code block calls
// the function, or 0. As in CALYPSO, a comment starts at the first //, even
// inside quotes.
func exampleCall(f FunctionFile) int {
	call := regexp.MustCompile(`(?:^|[^A-Za-z0-9_])` + f.Name.Text + `\s*\(`)
	blocks := codeBlocks{afterBlock: true}
	for i, line := range strings.Split(f.Body, "\n") {
		if !blocks.holds(strings.TrimSuffix(line, "\r")) {
			continue
		}
		code, _, _ := strings.Cut(line, "//")
		if call.MatchString(stringRe.ReplaceAllString(code, `""`)) {
			return f.BodyLine + i
		}
	}
	return 0
}

var (
	// quoteRe matches the marks of the quotations a line stands in.
	quoteRe = regexp.MustCompile(`^(?: {0,3}> ?)*`)
	// fenceRe matches the first line of a fenced block: what stands before the
	// fence, with the marks of quotations and list items, and the fence. Code in
	// a line of prose may start with three backticks too, but it ends with more.
	fenceRe = regexp.MustCompile("^((?:[\\s>]|[-+*]\\s|\\d+[.)]\\s)*)(?:(`{3,})[^`]*|(~{3,}).*)$")
	// indentedCodeRe matches a line indented as far as code.
	indentedCodeRe = regexp.MustCompile(`^(?: {4}| {0,3}\t)\s*\S`)
	// blockEndRe matches a line that a paragraph cannot go on after, so that an
	// indented line below it is code: a blank line, a heading, a rule, or the end
	// of a comment.
	blockEndRe = regexp.MustCompile(`^\s*$|^ {0,3}#{1,6}(?:\s|$)|^ {0,3}(?:-{3,}|={3,}|\*{3,}|_{3,})\s*$|-->\s*$`)
)

// codeBlocks finds the lines of code in Markdown that it reads line by line. It
// is no full reader: in doubt, as in a list item whose text is indented as far as
// code, it takes a line for code.
type codeBlocks struct {
	fence      string // the open fence, or ""
	before     string // what stands before that fence
	quotes     int    // how many quotations the last line stands in
	afterBlock bool   // an indented line here is code, not the rest of a paragraph
}

// holds reads the next line and reports whether it is a line of code.
func (b *codeBlocks) holds(line string) bool {
	mark := quoteRe.FindString(line)
	quotes := strings.Count(mark, ">")
	if b.fence != "" && !b.leaves(line, quotes) {
		if b.closes(line) {
			b.fence, b.afterBlock = "", true
			return false
		}
		return true
	}
	b.fence = ""
	if quotes != b.quotes {
		b.quotes, b.afterBlock = quotes, true
	}
	if m := fenceRe.FindStringSubmatch(line); m != nil {
		b.before, b.fence = m[1], m[2]+m[3]
		return false
	}
	text := line[len(mark):]
	if b.afterBlock && indentedCodeRe.MatchString(text) {
		return true
	}
	b.afterBlock = blockEndRe.MatchString(text)
	return false
}

// leaves reports whether a line stands outside the quotation or the list item
// that the open fence stands in. That ends the block without a closing fence.
func (b *codeBlocks) leaves(line string, quotes int) bool {
	if quotes < strings.Count(b.before, ">") {
		return true
	}
	inItem := strings.Trim(b.before, " \t>") != ""
	return inItem && strings.TrimSpace(line) != "" && indentOf(line) < len(b.before)
}

// closes reports whether a line is the end of the open fence: at least as long,
// of the same character, with nothing after it, and not indented as far as code.
func (b *codeBlocks) closes(line string) bool {
	indent := indentOf(line)
	fence := strings.TrimSpace(line[indent:])
	return len(fence) >= len(b.fence) && strings.Trim(fence, b.fence[:1]) == "" && indent <= len(b.before)+3
}

// indentOf returns how many blanks and marks of quotations a line starts with.
func indentOf(line string) int {
	return len(line) - len(strings.TrimLeft(line, " \t>"))
}
