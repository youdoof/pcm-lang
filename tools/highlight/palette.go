package highlight

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math"
	"regexp"
	"slices"
	"strconv"
)

// minContrast is the least contrast ratio a colour may have on its
// background: the WCAG AA level for normal text.
const minContrast = 4.5

var hexColour = regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)

// Palette is the content of palette.json: one style for each token class.
type Palette struct {
	About      string          `json:"about"`
	Background Colours         `json:"background"`
	Classes    map[Class]Style `json:"classes"`
}

// Colours is a pair of "#RRGGBB" colours, for a light and a dark background.
type Colours struct {
	Light string `json:"light"`
	Dark  string `json:"dark"`
}

// Style is how a token class is drawn. Underline applies only where the
// surface allows it.
type Style struct {
	Colours
	Underline bool `json:"underline"`
}

// Parse reads a palette file. It refuses one that leaves a token class
// without a colour, names a class the model does not have, or holds a colour
// too faint to read on its background.
func Parse(data []byte) (Palette, error) {
	var palette Palette
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&palette); err != nil {
		return Palette{}, fmt.Errorf("palette: %w", err)
	}
	if err := palette.check(); err != nil {
		return Palette{}, fmt.Errorf("palette: %w", err)
	}
	return palette, nil
}

func (p Palette) check() error {
	if err := p.Background.checkForm("background"); err != nil {
		return err
	}
	var faults []error
	for _, class := range Classes() {
		style, ok := p.Classes[class]
		if !ok {
			faults = append(faults, fmt.Errorf("%s: no colour", class))
			continue
		}
		if err := style.checkForm(string(class)); err != nil {
			faults = append(faults, err)
			continue
		}
		faults = append(faults,
			checkContrast(class, "light", style.Light, p.Background.Light),
			checkContrast(class, "dark", style.Dark, p.Background.Dark))
	}
	for _, class := range slices.Sorted(maps.Keys(p.Classes)) {
		if !slices.Contains(Classes(), class) {
			faults = append(faults, fmt.Errorf("%s: not a token class", class))
		}
	}
	return errors.Join(faults...)
}

func (c Colours) checkForm(name string) error {
	if !hexColour.MatchString(c.Light) {
		return fmt.Errorf("%s: light colour %q is not #RRGGBB", name, c.Light)
	}
	if !hexColour.MatchString(c.Dark) {
		return fmt.Errorf("%s: dark colour %q is not #RRGGBB", name, c.Dark)
	}
	return nil
}

func checkContrast(class Class, set, colour, background string) error {
	if ratio := contrast(colour, background); ratio < minContrast {
		return fmt.Errorf("%s: %s colour %s is %.2f:1 on %s, below %.1f:1",
			class, set, colour, ratio, background, minContrast)
	}
	return nil
}

// contrast is the WCAG contrast ratio of two "#RRGGBB" colours.
func contrast(a, b string) float64 {
	la, lb := luminance(a), luminance(b)
	return (max(la, lb) + 0.05) / (min(la, lb) + 0.05)
}

// luminance is the WCAG relative luminance of a "#RRGGBB" colour.
func luminance(colour string) float64 {
	rgb, _ := strconv.ParseUint(colour[1:], 16, 32) // checkForm vetted the digits
	linear := func(channel uint64) float64 {
		c := float64(channel&0xFF) / 255
		if c <= 0.04045 {
			return c / 12.92
		}
		return math.Pow((c+0.055)/1.055, 2.4)
	}
	return 0.2126*linear(rgb>>16) + 0.7152*linear(rgb>>8) + 0.0722*linear(rgb)
}
