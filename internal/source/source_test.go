package source

import "testing"

func TestDecodeThenEncodeGivesBackTheSameBytes(t *testing.T) {
	for name, tc := range map[string]struct{ data, text string }{
		"ASCII":                  {"a = 1\r\n", "a = 1\r\n"},
		"UTF-8":                  {"// \xc3\xa4\r\n", "// ä\r\n"},
		"UTF-8 with a BOM":       {"\xef\xbb\xbfa = 1\r\n", "a = 1\r\n"},
		"a second BOM is text":   {"\xef\xbb\xbf\xef\xbb\xbfa", "\ufeffa"},
		"Windows-1252":           {"// \xe4 \x80 \x9f\r\n", "// ä € Ÿ\r\n"},
		"Windows-1252 and a BOM": {"\xef\xbb\xbf// \xe4\n", "// ä\n"},
		"empty":                  {"", ""},
	} {
		t.Run(name, func(t *testing.T) {
			text, encoding, err := Decode([]byte(tc.data))
			if err != nil || text != tc.text {
				t.Fatalf("Decode = %q, %v; want %q", text, err, tc.text)
			}
			if got := string(encoding.Encode(text)); got != tc.data {
				t.Errorf("Encode = %q, want %q", got, tc.data)
			}
		})
	}
}

func TestEveryMappedWindows1252ByteRoundTrips(t *testing.T) {
	unmapped := map[byte]bool{0x81: true, 0x8d: true, 0x8f: true, 0x90: true, 0x9d: true}
	for b := 0x80; b <= 0xff; b++ {
		data := []byte{'/', '/', byte(b), '\r'}
		text, encoding, err := Decode(data)
		if (err != nil) != unmapped[byte(b)] {
			t.Errorf("byte 0x%02X: err = %v", b, err)
		}
		if err == nil && string(encoding.Encode(text)) != string(data) {
			t.Errorf("byte 0x%02X does not round-trip", b)
		}
	}
}
