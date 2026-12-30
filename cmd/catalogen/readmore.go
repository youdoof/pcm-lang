package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"pcm-lang/internal/markdown"
	"pcm-lang/internal/vocabulary"
)

// topicPages are the pages of docs/reference/ that the "Read more" links of the
// function pages lead to, in the order of the links: that of the Reference's
// contents.
var topicPages = []string{
	"core-syntax.md",
	"where-code-goes.md",
	"parameters.md",
	"control-flow.md",
	"attributes.md",
	"keywords.md",
}

// notTopicPages are the other pages there: the contents, and the two that are
// about functions themselves.
var notTopicPages = []string{"README.md", "function-groups.md", "other-names.md"}

// topicPage is one of topicPages, read.
type topicPage struct {
	path    string // from the repository root
	content string
}

// siteSection is a section of the Reference that uses a function.
type siteSection struct {
	Page    string `json:"page"`    // a repo path
	Anchor  string `json:"anchor"`  // "" for the text above the first heading below the title
	Title   string `json:"title"`   // the page's, in Markdown
	Section string `json:"section"` // its heading, in Markdown; "" as Anchor
}

// readTopicPages reads topicPages from the folder of the Reference. It refuses
// a page there that neither list has.
func readTopicPages(dir string) ([]topicPage, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.md"))
	if err != nil {
		return nil, err
	}
	for _, file := range files {
		if name := filepath.Base(file); !slices.Contains(topicPages, name) && !slices.Contains(notTopicPages, name) {
			return nil, fmt.Errorf("%s: topicPages in cmd/catalogen/readmore.go does not list this page", file)
		}
	}
	var pages []topicPage
	for _, name := range topicPages {
		content, err := os.ReadFile(filepath.Join(dir, name))
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("%w: remove it from topicPages in cmd/catalogen/readmore.go", err)
		}
		if err != nil {
			return nil, err
		}
		pages = append(pages, topicPage{"docs/reference/" + name, string(content)})
	}
	return pages, nil
}

var (
	codeSpanRe = regexp.MustCompile("`([^`]+)`")
	// A name that is no part of a longer one. It is a call when a parenthesis
	// follows, which the match leaves for the name inside it.
	nameRe = regexp.MustCompile(`(?:^|[^\w.$])([A-Za-z_]\w*)`)
	// The pointer from a topic page to a function's own file. A rewritten page links
	// to it from the root of the repository, and there the link stands in the text
	// about the function, so it counts as a use.
	ownFileLinkRe = regexp.MustCompile("\\[`\\w+`\\]\\(functions/\\w+\\.md\\)")
)

// readMore returns the sections that use each of the named functions, in page
// order. A section uses a function when its code calls it or when a code span
// is the name alone. A link from the name to the function's own file does not
// count: it would only lead the reader back. Nor does the name alone when an
// attribute of the manual has it too, such as len. A display in an example does
// not count either: it only shows the result there.
func readMore(pages []topicPage, names []string, attributes []vocabulary.Attribute) map[string][]siteSection {
	uses := map[string][]siteSection{}
	isAttribute := map[string]bool{}
	for _, a := range attributes {
		if a.Values == "" { // the others stand with their dot
			isAttribute[a.Name] = true
		}
	}
	for _, page := range pages {
		title := ""
		for _, s := range markdown.Sections(page.content) {
			link := siteSection{Page: page.path, Anchor: s.Anchor, Section: s.Heading}
			if s.Level == 1 {
				title, link.Anchor, link.Section = s.Heading, "", ""
			}
			link.Title = title
			for _, name := range usedNames(s.Lines, isAttribute) {
				if slices.Contains(names, name) && !slices.Contains(uses[name], link) {
					uses[name] = append(uses[name], link)
				}
			}
		}
	}
	return uses
}

// usedNames returns the names that the lines call, and the code spans that may
// be a name alone.
func usedNames(lines []markdown.Line, isAttribute map[string]bool) []string {
	var names []string
	for _, line := range lines {
		code := []string{line.Text}
		if !line.InCode {
			code = nil
			for _, span := range codeSpanRe.FindAllStringSubmatch(ownFileLinkRe.ReplaceAllString(line.Text, ""), -1) {
				code = append(code, span[1])
				if !isAttribute[span[1]] {
					names = append(names, span[1])
				}
			}
		}
		for _, text := range code {
			text, _, _ = strings.Cut(text, "//")
			for _, at := range nameRe.FindAllStringSubmatchIndex(text, -1) {
				name, isCall := text[at[2]:at[3]], strings.HasPrefix(text[at[3]:], "(")
				if isCall && !(line.InCode && name == "display") {
					names = append(names, name)
				}
			}
		}
	}
	return names
}
