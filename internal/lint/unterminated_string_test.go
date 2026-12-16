package lint

import (
	"testing"

	"pcm-lang/internal/syntax"
)

// syntaxTreeOf parses source at the syntax seam for the literal checks'
// tables, which stay source-in, findings-out.
func syntaxTreeOf(source string) *syntax.Tree {
	tree, _ := syntax.Parse(source)
	return tree
}

func TestUnterminatedStringFindings(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []Finding
	}{
		{
			name:   "unterminated quote",
			source: "x = \"abc\n",
			want: []Finding{
				{1, Error, "This string literal has no closing quote.", CheckUnterminatedString},
			},
		},
		{
			name: "a // inside a closed string starts a comment",
			// The cut has no quote exception, so the closing quote is cut
			// away and the message names the // as the cause.
			source: "x = \"a//b\"\n",
			want:   []Finding{{1, Error, commentInStringMessage, CheckUnterminatedString}},
		},
		{
			name:   "a // after a doubled quote is still inside the string",
			source: "x = \"a\"\"//b\"\n",
			want:   []Finding{{1, Error, commentInStringMessage, CheckUnterminatedString}},
		},
		{
			name: "a // inside a string whose comment holds a stray quote",
			// The author's reading cuts at the second //, after the string
			// closes, so the stray quote in the comment does not matter.
			source: "x = \"a//b\" // say \"hi\n",
			want:   []Finding{{1, Error, commentInStringMessage, CheckUnterminatedString}},
		},
		{
			name:   "a // inside a string the author never closed is plain unterminated",
			source: "message(\"ready // note\n",
			want:   []Finding{{1, Error, unterminatedStringMessage, CheckUnterminatedString}},
		},
		{
			name:   "a // after the closing quote is an ordinary comment",
			source: "x = \"a\" // \"b\n",
		},
		{
			name:   "closed quotes stay quiet",
			source: "x = \"ok\"\n",
		},
		{
			name:   "a comment-only line stays quiet",
			source: "// just a comment\n",
		},
		{
			name:   "unterminated string inside an if body",
			source: "a: if ready\nmessage(\"unclosed\nendif\n",
			want: []Finding{
				{2, Error, "This string literal has no closing quote.", CheckUnterminatedString},
			},
		},
		{
			name:   "unterminated string inside an else body",
			source: "if x\ny = 1\nelse\nz = \"a\nendif\n",
			want: []Finding{
				{4, Error, "This string literal has no closing quote.", CheckUnterminatedString},
			},
		},
		{
			name:   "unterminated string inside a for body",
			source: "for i = 1 to 3\ns = \"a\nnext i\n",
			want: []Finding{
				{2, Error, "This string literal has no closing quote.", CheckUnterminatedString},
			},
		},
		{
			name:   "unterminated string inside a case branch",
			source: "selectCase x\ncase 1\nm = \"a\nendSelect\n",
			want: []Finding{
				{3, Error, "This string literal has no closing quote.", CheckUnterminatedString},
			},
		},
		{
			name:   "a goto line with an unterminated string",
			source: "goto \"a\n",
			want: []Finding{
				{1, Error, "This string literal has no closing quote.", CheckUnterminatedString},
			},
		},
		{
			name:   "each unterminated line reports once",
			source: "x = \"a\ny = \"b\n",
			want: []Finding{
				{1, Error, "This string literal has no closing quote.", CheckUnterminatedString},
				{2, Error, "This string literal has no closing quote.", CheckUnterminatedString},
			},
		},
		{
			name:   "an until inside quotes on a repeat line stays silent when the line's quotes close",
			source: "repeat x = \"until\" until y\n",
		},
		{
			name:   "a repeat line whose quoting never closes reports once",
			source: "repeat until \"c\n",
			want: []Finding{
				{1, Error, "This string literal has no closing quote.", CheckUnterminatedString},
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			checkFindings(t, unterminatedStringFindings(syntaxTreeOf(test.source)), test.want)
		})
	}
}
