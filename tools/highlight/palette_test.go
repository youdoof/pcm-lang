package highlight

import (
	"os"
	"strings"
	"testing"
)

func readPalette(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile("palette.json")
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// The agreed colours, written out here so that a change to the file is a
// change made on purpose.
func TestPaletteHoldsTheAgreedColours(t *testing.T) {
	palette, err := Parse([]byte(readPalette(t)))
	if err != nil {
		t.Fatal(err)
	}
	if want := (Colours{Light: "#FFFFFF", Dark: "#1E1E1E"}); palette.Background != want {
		t.Errorf("background = %v, want %v", palette.Background, want)
	}
	want := map[Class]Style{
		"plain":                 {Colours: Colours{"#000000", "#D4D4D4"}},
		"number":                {Colours: Colours{"#000000", "#D4D4D4"}},
		"comment":               {Colours: Colours{"#5D5DFF", "#8080FF"}},
		"string":                {Colours: Colours{"#CE00CE", "#FF70FF"}},
		"loop-keyword":          {Colours: Colours{"#9F20DF", "#C77DF2"}},
		"condition-keyword":     {Colours: Colours{"#B65B00", "#FF9933"}},
		"word-operator":         {Colours: Colours{"#B65B00", "#FF9933"}},
		"built-in-value":        {Colours: Colours{"#B65B00", "#FF9933"}},
		"operator":              {Colours: Colours{"#757575", "#A0A0A0"}},
		"built-in-function":     {Colours: Colours{"#0000FF", "#4DB8FF"}},
		"undocumented-function": {Colours: Colours{"#D00000", "#FF6464"}, Underline: true},
		"parameter":             {Colours: Colours{"#008000", "#5CC45C"}},
		"jump-label":            {Colours: Colours{"#008000", "#5CC45C"}},
		"attribute":             {Colours: Colours{"#806600", "#E2CF5A"}},
	}
	for class, style := range want {
		if got := palette.Classes[class]; got != style {
			t.Errorf("%s = %+v, want %+v", class, got, style)
		}
	}
	if len(palette.Classes) != len(want) {
		t.Errorf("palette holds %d classes, want %d", len(palette.Classes), len(want))
	}
}

func TestParseRefusesAPaletteThatBreaksTheModel(t *testing.T) {
	tests := []struct {
		name, old, new, want string
	}{
		{
			name: "a pale colour on the light background",
			old:  `"comment": { "light": "#5D5DFF"`,
			new:  `"comment": { "light": "#8080FF"`,
			want: "comment: light colour #8080FF is 3.26:1 on #FFFFFF, below 4.5:1",
		},
		{
			name: "a dim colour on the dark background",
			old:  `"dark": "#E2CF5A"`,
			new:  `"dark": "#806600"`,
			want: "attribute: dark colour #806600 is 3.03:1 on #1E1E1E, below 4.5:1",
		},
		{
			name: "a class with no colour",
			old:  `    "string": { "light": "#CE00CE", "dark": "#FF70FF" },` + "\n",
			want: "string: no colour",
		},
		{
			name: "a class the model does not have",
			old:  `"number"`,
			new:  `"digits"`,
			want: "digits: not a token class",
		},
		{
			name: "a class with one colour only",
			old:  `"light": "#0000FF", "dark"`,
			new:  `"dark"`,
			want: `built-in-function: light colour "" is not #RRGGBB`,
		},
		{
			name: "a colour that is not hexadecimal",
			old:  `"#1E1E1E"`,
			new:  `"#1E1E1G"`,
			want: `background: dark colour "#1E1E1G" is not #RRGGBB`,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			whole := strings.ReplaceAll(readPalette(t), "\r\n", "\n")
			broken := strings.Replace(whole, test.old, test.new, 1)
			if broken == whole {
				t.Fatalf("palette.json does not hold %q", test.old)
			}
			_, err := Parse([]byte(broken))
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Errorf("error = %v, want %q", err, test.want)
			}
		})
	}
}

func TestPaletteStatesItsOrigin(t *testing.T) {
	palette, err := Parse([]byte(readPalette(t)))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"based on those of the CALYPSO PCM editor",
		"not an official ZEISS product",
	} {
		if !strings.Contains(palette.About, want) {
			t.Errorf("about = %q, want it to say %q", palette.About, want)
		}
	}
}
