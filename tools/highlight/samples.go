package highlight

import (
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Sample is one PCM sample and the tokens every highlighter must find in it.
// README.md describes the files.
type Sample struct {
	Name   string
	Lines  []string // without their line ends
	Tokens []Token  // in the order of the text
}

// Token is one token of a sample. What no token holds is plain.
type Token struct {
	Line     int // from 1
	Column   int // from 1, in characters
	Text     string
	Class    Class
	Optional bool
}

// sampleHeader is the first line of every sample.
const sampleHeader = "// highlighting sample: not a runnable PCM script."

// ReadSamples reads every sample of a folder, in name order. It refuses a
// folder that holds anything else, a sample without its list, and a list
// that does not fit its sample.
func ReadSamples(folder fs.FS) ([]Sample, error) {
	entries, err := fs.ReadDir(folder, ".")
	if err != nil {
		return nil, err
	}
	var names []string
	for _, entry := range entries {
		name, isSample := strings.CutSuffix(entry.Name(), ".pcm")
		name, isList := strings.CutSuffix(name, ".tokens")
		if !isSample && !isList {
			return nil, fmt.Errorf("%s: neither a sample nor a token list", entry.Name())
		}
		names = append(names, name)
	}
	if len(names) == 0 {
		return nil, errors.New("the folder holds no sample")
	}
	slices.Sort(names)
	var samples []Sample
	for _, name := range slices.Compact(names) {
		sample, err := readSample(folder, name)
		if err != nil {
			return nil, err
		}
		samples = append(samples, sample)
	}
	return samples, nil
}

func readSample(folder fs.FS, name string) (Sample, error) {
	source, list := name+".pcm", name+".tokens"
	text, err := fs.ReadFile(folder, source)
	if err != nil {
		return Sample{}, err
	}
	lines, err := sampleLines(string(text))
	if err != nil {
		return Sample{}, fmt.Errorf("%s: %w", source, err)
	}
	text, err = fs.ReadFile(folder, list)
	if err != nil {
		return Sample{}, err
	}
	if strings.Contains(string(text), "\r") {
		return Sample{}, fmt.Errorf("%s: want LF line ends", list)
	}
	sample := Sample{Name: name, Lines: lines}
	line, end := 0, 0 // where the last token ends
	for i, row := range strings.Split(string(text), "\n") {
		if row == "" || strings.HasPrefix(row, "#") {
			continue
		}
		token, err := parseToken(row, lines)
		if err == nil && (token.Line < line || token.Line == line && token.Column < end) {
			err = errors.New("the token starts before the last one ends")
		}
		if err != nil {
			return Sample{}, fmt.Errorf("%s:%d: %w", list, i+1, err)
		}
		line, end = token.Line, token.Column+utf8.RuneCountInString(token.Text)
		sample.Tokens = append(sample.Tokens, token)
	}
	return sample, nil
}

// sampleLines returns the lines of a sample, or an error for bytes that two
// readers could count differently.
func sampleLines(text string) ([]string, error) {
	if !utf8.ValidString(text) {
		return nil, errors.New("not UTF-8")
	}
	if strings.ContainsFunc(text, func(r rune) bool { return r > 0xFFFF }) {
		return nil, errors.New("a character is above U+FFFF")
	}
	lines := strings.Split(text, "\r\n")
	last := len(lines) - 1
	if lines[last] != "" || strings.ContainsAny(strings.Join(lines, ""), "\r\n") {
		return nil, errors.New("a line does not end in CR LF")
	}
	if lines[0] != sampleHeader {
		return nil, errors.New("the first line is not the sample header")
	}
	return lines[:last], nil
}

func parseToken(row string, lines []string) (Token, error) {
	fields := strings.Split(row, "\t")
	if len(fields) != 4 && len(fields) != 5 {
		return Token{}, errors.New("want line, column, text, class and optional, separated by tabs")
	}
	line, lineErr := strconv.Atoi(fields[0])
	column, columnErr := strconv.Atoi(fields[1])
	if lineErr != nil || columnErr != nil || line < 1 || column < 1 {
		return Token{}, errors.New("want a line and a column, counted from 1")
	}
	token := Token{line, column, fields[2], Class(fields[3]), len(fields) == 5}
	if token.Optional && fields[4] != "optional" {
		return Token{}, fmt.Errorf("the last field is %q, want %q", fields[4], "optional")
	}
	switch {
	case token.Text == "":
		return Token{}, errors.New("the text is empty")
	case !slices.Contains(Classes(), token.Class):
		return Token{}, fmt.Errorf("%q is not a token class", token.Class)
	case token.Class == Plain:
		return Token{}, errors.New("plain text is not listed")
	case token.Optional != (token.Class == JumpLabel):
		return Token{}, errors.New("a jump label, and nothing else, is optional")
	case !holds(lines, token):
		return Token{}, fmt.Errorf("line %d, column %d does not hold %q", line, column, token.Text)
	}
	return token, nil
}

// holds reports whether the token's text stands where the token says.
func holds(lines []string, token Token) bool {
	if token.Line > len(lines) {
		return false
	}
	runes := []rune(lines[token.Line-1])
	return token.Column <= len(runes) && strings.HasPrefix(string(runes[token.Column-1:]), token.Text)
}
