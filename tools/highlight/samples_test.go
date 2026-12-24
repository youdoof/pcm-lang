package highlight

import (
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

const header = "// highlighting sample: not a runnable PCM script."

// readOne reads one sample from a folder in memory. Its lines follow the
// header line, its tokens the header's.
func readOne(pcm, tokens string) ([]Sample, error) {
	return ReadSamples(fstest.MapFS{
		"one.pcm":    {Data: []byte(header + "\r\n" + pcm)},
		"one.tokens": {Data: []byte("1\t1\t" + header + "\tcomment\n" + tokens)},
	})
}

func TestReadSamples(t *testing.T) {
	samples, err := readOne("a = \"Ø\" + b\r\n\r\ngoto end\r\n",
		"# a note\n\n2\t1\ta\tparameter\n2\t5\t\"Ø\"\tstring\n2\t11\tb\tparameter\n4\t6\tend\tjump-label\toptional\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(samples) != 1 || samples[0].Name != "one" {
		t.Fatalf("samples = %+v, want the one sample", samples)
	}
	if want := []string{header, `a = "Ø" + b`, "", "goto end"}; !slices.Equal(samples[0].Lines, want) {
		t.Errorf("lines = %q, want %q", samples[0].Lines, want)
	}
	want := []Token{
		{1, 1, header, Comment, false},
		{2, 1, "a", Parameter, false},
		{2, 5, `"Ø"`, String, false},
		{2, 11, "b", Parameter, false},
		{4, 6, "end", JumpLabel, true},
	}
	if !slices.Equal(samples[0].Tokens, want) {
		t.Errorf("tokens = %+v, want %+v", samples[0].Tokens, want)
	}
}

func TestReadSamplesRefusesAMalformedSample(t *testing.T) {
	const pcm = "a = b\r\ngoto end\r\n"
	for _, tt := range []struct{ name, pcm, tokens, want string }{
		{"text that is not there", pcm, "2\t2\ta\tparameter\n", `one.tokens:2: line 2, column 2 does not hold "a"`},
		{"a line past the end", pcm, "9\t1\ta\tparameter\n", `one.tokens:2: line 9, column 1 does not hold "a"`},
		{"a column past the end", pcm, "2\t9\ta\tparameter\n", `one.tokens:2: line 2, column 9 does not hold "a"`},
		{"column zero", pcm, "2\t0\ta\tparameter\n", "one.tokens:2: want a line and a column, counted from 1"},
		{"spaces for tabs", pcm, "2 1 a parameter\n", "one.tokens:2: want line, column, text, class and optional, separated by tabs"},
		{"no text", pcm, "2\t1\t\tparameter\n", "one.tokens:2: the text is empty"},
		{"a token out of order", pcm, "2\t5\tb\tparameter\n2\t1\ta\tparameter\n", "one.tokens:3: the token starts before the last one ends"},
		{"an unknown class", pcm, "2\t1\ta\tname\n", `one.tokens:2: "name" is not a token class`},
		{"a plain token", pcm, "2\t1\ta\tplain\n", "one.tokens:2: plain text is not listed"},
		{"a label that is not optional", pcm, "3\t6\tend\tjump-label\n", "one.tokens:2: a jump label, and nothing else, is optional"},
		{"an optional parameter", pcm, "2\t1\ta\tparameter\toptional\n", "one.tokens:2: a jump label, and nothing else, is optional"},
		{"a misspelt optional", pcm, "3\t6\tend\tjump-label\tOptional\n", `one.tokens:2: the last field is "Optional", want "optional"`},
		{"LF in a sample", "a = b\n", "", "one.pcm: a line does not end in CR LF"},
		{"CR LF in a list", pcm, "2\t1\ta\tparameter\r\n", "one.tokens: want LF line ends"},
		{"no line end at the end", "a = b", "", "one.pcm: a line does not end in CR LF"},
		{"a character of two UTF-16 units", "a = \"\U0001F600\"\r\n", "", "one.pcm: a character is above U+FFFF"},
		{"bytes that are not UTF-8", "a = \"\xd8\"\r\n", "", "one.pcm: not UTF-8"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := readOne(tt.pcm, tt.tokens); err == nil || err.Error() != tt.want {
				t.Errorf("error = %v, want %q", err, tt.want)
			}
		})
	}
	for name, folder := range map[string]fstest.MapFS{
		"a.tokens: file does not exist":                  {"a.pcm": {Data: []byte(header + "\r\n")}},
		"b.pcm: file does not exist":                     {"b.tokens": {}},
		"c.pcm: the first line is not the sample header": {"c.pcm": {Data: []byte("a = 1\r\n")}, "c.tokens": {}},
		"d.txt: neither a sample nor a token list":       {"d.txt": {}},
		"the folder holds no sample":                     {},
	} {
		if _, err := ReadSamples(folder); err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("error = %v, want %q", err, name)
		}
	}
}
