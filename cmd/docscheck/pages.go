package main

import (
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"pcm-lang/internal/markdown"
	"pcm-lang/internal/sitepages"
)

// The rules for every page of the docs site. No list takes a page out:
//
//   - It holds no run date and no build number: those stand in the evidence
//     files. A date in code passes, because a script may show one.
//   - Each label "Observed in CALYPSO" has a link to an evidence file after it,
//     before the next label or heading. So one link can serve a group of
//     statements. A function's page needs no such link when the function has an
//     evidence file, because its card links there.
//   - A link to an evidence file leads to a file and a heading that exist.
//   - The page links to its own evidence file, if there is one. A function's
//     page links by itself, so it must carry the label instead.
//
// An evidence file has the path of its page, below docs/evidence/. What a
// function file must hold besides is checked in internal/vocabulary.
//
// checkOldForms looks further, at what only GitHub shows too: nowhere may the old
// label, the old clause for a statement that nothing backs, or an old field of a
// function file come back.

const (
	evidenceFolder = "docs/evidence/"
	evidenceReadme = evidenceFolder + "README.md"
	masterURL      = "https://github.com/youdoof/pcm-lang/blob/master/"
)

// pageFolders are where the page of an evidence file can stand. A function's
// page is below the second.
var pageFolders = []string{"docs/", "docs/reference/", "site/content/"}

const month = `(?:Jan|Feb|Mar|Apr|May|Jun|Jul|Aug|Sep|Oct|Nov|Dec)[a-z]*\.?`

var (
	runDateRe = regexp.MustCompile(`\b(?:\d{4}-\d{2}-\d{2}|\d{1,2}\.? ` + month + ` \d{4}|` + month + ` \d{1,2},? \d{4}|` +
		`\d{1,2}/\d{1,2}/\d{4}|\d{1,2}\.\d{1,2}\.\d{4})\b`)
	// The builds of CALYPSO 2021 are numbered 7.2.N.
	buildRe = regexp.MustCompile(`(?i)\bbuild (?:number )?v?\d[\d.]*|\bCALYPSO \d+\.\d[\d.]*|\b7\.2\.\d+\b`)

	observedRe = regexp.MustCompile(`\*\*Observed in CALYPSO|Observed in CALYPSO:`)
	anyLabelRe = regexp.MustCompile(`\*\*(?:Documented|Observed in CALYPSO|Known from use|Linter-only|Not tested|Not verified)`)

	pageCodeRe     = regexp.MustCompile("`[^`]+`")
	linkRe         = regexp.MustCompile(`(?m)\]\(\s*<?([^()\s<>]+)|^ {0,3}\[[^\]]+\]:\s*<?([^\s<>]+)`)
	evidenceLinkRe = regexp.MustCompile(`(?:^|/)evidence/`)
)

// The forms that are gone, and what to write instead.
var oldForms = []struct {
	re      *regexp.Regexp
	message string
}{
	{regexp.MustCompile(`(?i)\(not verified on an installed 2021 build\)`), "the old clause %q: start the statement with **Not verified:** instead"},
	{regexp.MustCompile(`\bNeither label\b`), "the old label %q: write Not tested instead"},
	{regexp.MustCompile(`\bold_(?:notes|citation)\b`), "the old field %q of a function file: write ## Notes, or the field manual"},
}

// oldFormFolders are where checkOldForms looks, besides the files at the root.
var oldFormFolders = []string{".github", "docs", "editors", "examples", "lexers", "site", "tools"}

// grammarPage keeps its proof in place, and so its text with the old clause.
const grammarPage = "docs/grammar.md"

// checkOldForms returns a failure for each old form in a Markdown or text file of
// the repository at root, but for grammarPage.
func checkOldForms(root string) (failures []string, err error) {
	files := os.DirFS(root)
	check := func(name string) error {
		if ext := path.Ext(name); ext != ".md" && ext != ".txt" || name == grammarPage {
			return nil
		}
		text, err := fs.ReadFile(files, name)
		if err != nil {
			return err
		}
		for i, line := range strings.Split(string(text), "\n") {
			for _, form := range oldForms {
				if found := form.re.FindString(line); found != "" {
					failures = append(failures, fmt.Sprintf("%s:%d: ", name, i+1)+fmt.Sprintf(form.message, found))
				}
			}
		}
		return nil
	}
	top, err := fs.ReadDir(files, ".")
	if err != nil {
		return nil, err
	}
	for _, entry := range top {
		switch {
		case !entry.IsDir():
			err = check(entry.Name())
		case slices.Contains(oldFormFolders, entry.Name()):
			err = fs.WalkDir(files, entry.Name(), func(name string, entry fs.DirEntry, err error) error {
				switch {
				case err != nil:
					return err
				case !entry.IsDir():
					return check(name)
				case slices.Contains([]string{"node_modules", ".venv", "public"}, entry.Name()):
					return fs.SkipDir // packages, and the built site
				}
				return nil
			})
		}
		if err != nil {
			return nil, err
		}
	}
	return failures, nil
}

// evidenceFiles maps the path of each file in docs/evidence/ to the anchors of
// its headings.
type evidenceFiles map[string][]string

func readEvidence(root string) (evidenceFiles, error) {
	files := evidenceFiles{}
	err := fs.WalkDir(os.DirFS(root), strings.TrimSuffix(evidenceFolder, "/"), func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		text, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(name)))
		if err != nil {
			return err
		}
		files[name] = []string{}
		for _, section := range markdown.Sections(string(text)) {
			files[name] = append(files[name], section.Anchor)
		}
		return nil
	})
	return files, err
}

// checkPages checks the published pages of the repository at root against the
// rules above. It returns the failures, and what to print when there are none.
func checkPages(root string) (failures []string, matched string, err error) {
	pages, err := sitepages.List(root)
	if err != nil {
		return nil, "", err
	}
	evidence, err := readEvidence(root)
	if err != nil {
		return nil, "", err
	}
	if failures, err = checkOldForms(root); err != nil {
		return nil, "", err
	}
	checked := map[string]*sitePage{}
	for _, name := range pages {
		text, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(name)))
		if err != nil {
			return nil, "", err
		}
		page := &sitePage{name: name, text: string(text), evidence: evidence}
		for _, unit := range markdown.Units(page.text) {
			for _, section := range unit.Sections {
				page.checkSection(section)
			}
		}
		failures = append(failures, page.failures...)
		checked[name] = page
	}
	for _, file := range slices.Sorted(maps.Keys(evidence)) {
		if file != evidenceReadme {
			failures = append(failures, checkEvidenceFile(file, checked)...)
		}
	}
	return failures, fmt.Sprintf("%d pages of the docs site keep the rules of evidence\n", len(pages)), nil
}

// checkEvidenceFile checks that an evidence file belongs to a page, and that the
// page leads to it. Pages holds every page, checked.
func checkEvidenceFile(file string, pages map[string]*sitePage) []string {
	for _, folder := range pageFolders {
		name := folder + strings.TrimPrefix(file, evidenceFolder)
		page := pages[name]
		switch {
		case page == nil:
			continue
		case page.links[file]:
			return nil
		case page.isFunction() && strings.Contains(page.text, "Observed in CALYPSO"):
			return nil
		case page.isFunction():
			return []string{fmt.Sprintf("%s: %s has no statement with the label Observed in CALYPSO", file, name)}
		}
		return []string{fmt.Sprintf("%s: %s does not link to it", file, name)}
	}
	return []string{fmt.Sprintf("%s: no published page has this path below %s", file, strings.Join(pageFolders, ", "))}
}

// sitePage is a page under check.
type sitePage struct {
	name, text string
	evidence   evidenceFiles
	links      map[string]bool // the evidence files it links to
	failures   []string
}

func (p *sitePage) isFunction() bool {
	return strings.HasPrefix(p.name, "docs/reference/functions/")
}

// ownEvidence reports whether the page is a function's and has an evidence file.
func (p *sitePage) ownEvidence() bool {
	_, ok := p.evidence[evidenceFolder+strings.TrimPrefix(p.name, "docs/reference/")]
	return ok && p.isFunction()
}

// checkSection checks the text below one heading.
func (p *sitePage) checkSection(section markdown.Section) {
	fail := func(line int, format string, args ...any) {
		p.failures = append(p.failures, fmt.Sprintf("%s:%d: ", p.name, line)+fmt.Sprintf(format, args...))
	}
	lines := append([]markdown.Line{{Number: section.Line, Text: section.Heading}}, section.Lines...)
	var prose []string // the text of each of the lines, without code
	for _, line := range lines {
		text := ""
		if !line.InCode {
			text = pageCodeRe.ReplaceAllString(line.Text, "")
		}
		prose = append(prose, text)
		if date := runDateRe.FindString(text); date != "" {
			fail(line.Number, "%q looks like a run date: it belongs in the evidence file", date)
		}
		if build := buildRe.FindString(line.Text); build != "" {
			fail(line.Number, "%q looks like a build number: it belongs in the evidence file", build)
		}
	}
	text := strings.Join(prose, "\n")
	lineAt := func(offset int) int { return lines[strings.Count(text[:offset], "\n")].Number }

	var links []int // where the links to evidence files stand
	for _, match := range linkRe.FindAllStringSubmatchIndex(text, -1) {
		from, to := match[2], match[3]
		if from < 0 {
			from, to = match[4], match[5]
		}
		target, anchor, ok := p.evidenceTarget(text[from:to])
		if !ok {
			continue
		}
		anchors, exists := p.evidence[target]
		switch {
		case !exists:
			fail(lineAt(from), "the link's file %s does not exist", target)
		case anchor != "" && !slices.Contains(anchors, anchor):
			fail(lineAt(from), "%s has no heading with the anchor %q", target, anchor)
		}
		if target != evidenceReadme {
			links = append(links, from)
			if p.links == nil {
				p.links = map[string]bool{}
			}
			p.links[target] = true
		}
	}
	for _, label := range observedRe.FindAllStringIndex(text, -1) {
		end := len(text)
		if next := anyLabelRe.FindStringIndex(text[label[1]:]); next != nil {
			end = label[1] + next[0]
		}
		linked := slices.ContainsFunc(links, func(at int) bool { return label[0] < at && at < end })
		if !linked && !p.ownEvidence() {
			fail(lineAt(label[0]), "the label Observed in CALYPSO has no link to an evidence file before the next label or heading")
		}
	}
}

// evidenceTarget returns the file and the anchor of a link to an evidence file,
// and false for any other link and for one to the whole folder.
func (p *sitePage) evidenceTarget(link string) (file, anchor string, ok bool) {
	link, anchor, _ = strings.Cut(link, "#")
	switch {
	case strings.HasPrefix(link, masterURL):
		file = strings.TrimPrefix(link, masterURL)
	case strings.Contains(link, "://"):
		return "", "", false
	case strings.HasPrefix(link, "/"):
		file = link[1:]
	default:
		file = path.Join(path.Dir(p.name), link)
	}
	file = path.Clean(file)
	return file, anchor, evidenceLinkRe.MatchString(file)
}
