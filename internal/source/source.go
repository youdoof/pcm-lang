// Package source reads PCM script files the way both tools do: UTF-8, with
// or without a byte order mark, or Windows-1252. It remembers which, so a
// tool that writes a script back keeps the file's encoding.
package source

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strings"
	"unicode/utf8"
)

const utf8BOM = "\xef\xbb\xbf"

// windows1252 maps the bytes 0x80 to 0x9F, the only ones where Windows-1252
// differs from Latin-1. Zero entries are unmapped.
var windows1252 = []rune("€\x00‚ƒ„…†‡ˆ‰Š‹Œ\x00Ž\x00\x00‘’“”•–—˜™š›œ\x00žŸ")

// Encoding is how a file spelled its text. The zero value is UTF-8 without a
// byte order mark.
type Encoding struct {
	bom         bool
	windows1252 bool
}

// ReadFile reads and decodes the file at path. Its errors are sentences for
// the user.
func ReadFile(path string) (string, Encoding, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return "", Encoding{}, errors.New("Cannot read file: file not found.")
		}
		var pathError *fs.PathError
		if errors.As(err, &pathError) {
			err = pathError.Err
		}
		return "", Encoding{}, fmt.Errorf("Cannot read file: %v.", err)
	}
	return Decode(data)
}

// ReadStdin reads and decodes a script from standard input. Its errors are
// sentences for the user.
func ReadStdin(stdin io.Reader) (string, Encoding, error) {
	data, err := io.ReadAll(stdin)
	if err != nil {
		return "", Encoding{}, fmt.Errorf("Cannot read standard input: %v.", err)
	}
	return Decode(data)
}

// Decode returns the text the bytes hold, without a leading byte order mark.
// Bytes that are not valid UTF-8 are read as Windows-1252.
func Decode(data []byte) (string, Encoding, error) {
	var encoding Encoding
	source := string(data)
	source, encoding.bom = strings.CutPrefix(source, utf8BOM)
	if utf8.ValidString(source) {
		return source, encoding, nil
	}

	encoding.windows1252 = true
	var decoded strings.Builder
	for i := 0; i < len(source); i++ {
		b := source[i]
		value := rune(b)
		if b >= 0x80 && b <= 0x9f {
			value = windows1252[b-0x80]
			if value == 0 {
				return "", Encoding{}, fmt.Errorf("Cannot decode file: byte 0x%02X is unmapped in Windows-1252.", b)
			}
		}
		decoded.WriteRune(value)
	}
	return decoded.String(), encoding, nil
}

// Encode spells text the way the file it was decoded from did. The text may
// hold only characters that Decode returned with this encoding, or ASCII.
func (e Encoding) Encode(text string) []byte {
	var data []byte
	if e.bom {
		data = append(data, utf8BOM...)
	}
	if !e.windows1252 {
		return append(data, text...)
	}
	for _, r := range text {
		data = append(data, windows1252Byte(r))
	}
	return data
}

func windows1252Byte(r rune) byte {
	for i, mapped := range windows1252 {
		if r == mapped && r != 0 {
			return byte(0x80 + i)
		}
	}
	return byte(r)
}
