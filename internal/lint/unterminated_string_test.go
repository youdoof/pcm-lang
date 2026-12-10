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
				{1, Error, "This string literal has no closing quote."},
			},
		},
		{
			name: "a // inside a string is content, not a comment",
			// The comment cut once removed the closing quote and reported
			// the line unterminated; the cut now respects string literals.
			source: "x = \"a//b\"\n",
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
				{2, Error, "This string literal has no closing quote."},
			},
		},
		{
			name:   "unterminated string inside an else body",
			source: "if x\ny = 1\nelse\nz = \"a\nendif\n",
			want: []Finding{
				{4, Error, "This string literal has no closing quote."},
			},
		},
		{
			name:   "unterminated string inside a for body",
			source: "for i = 1 to 3\ns = \"a\nnext i\n",
			want: []Finding{
				{2, Error, "This string literal has no closing quote."},
			},
		},
		{
			name:   "unterminated string inside a case branch",
			source: "selectCase x\ncase 1\nm = \"a\nendSelect\n",
			want: []Finding{
				{3, Error, "This string literal has no closing quote."},
			},
		},
		{
			name:   "a goto line with an unterminated string",
			source: "goto \"a\n",
			want: []Finding{
				{1, Error, "This string literal has no closing quote."},
			},
		},
		{
			name:   "each unterminated line reports once",
			source: "x = \"a\ny = \"b\n",
			want: []Finding{
				{1, Error, "This string literal has no closing quote."},
				{2, Error, "This string literal has no closing quote."},
			},
		},
		{
			name:   "the quote-blind inline repeat split stays silent when the line's quotes close",
			source: "repeat x = \"until\" until y\n",
		},
		{
			name:   "an inline repeat whose whole line is unterminated reports once",
			source: "repeat until \"c\n",
			want: []Finding{
				{1, Error, "This string literal has no closing quote."},
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			checkFindings(t, unterminatedStringFindings(syntaxTreeOf(test.source)), test.want)
		})
	}
}
