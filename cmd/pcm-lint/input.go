package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
	"unicode/utf8"
)

func readSource(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return "", errors.New("Cannot read file: file not found.")
		}
		var pathError *fs.PathError
		if errors.As(err, &pathError) {
			err = pathError.Err
		}
		return "", fmt.Errorf("Cannot read file: %v.", err)
	}
	return decodeSource(string(data))
}

func decodeSource(source string) (string, error) {
	const utf8BOM = "\xef\xbb\xbf"
	source = strings.TrimPrefix(source, utf8BOM)
	if utf8.ValidString(source) {
		return source, nil
	}

	// Windows-1252 matches Latin-1 outside 0x80–0x9F. Zero entries are unmapped.
	const windows1252 = "€\x00‚ƒ„…†‡ˆ‰Š‹Œ\x00Ž\x00\x00‘’“”•–—˜™š›œ\x00žŸ"
	mapping := []rune(windows1252)
	var decoded strings.Builder
	for i := 0; i < len(source); i++ {
		b := source[i]
		value := rune(b)
		if b >= 0x80 && b <= 0x9f {
			value = mapping[b-0x80]
			if value == 0 {
				return "", fmt.Errorf("Cannot decode file: byte 0x%02X is unmapped in Windows-1252.", b)
			}
		}
		decoded.WriteRune(value)
	}
	return decoded.String(), nil
}
