package main

// Text rendering with the Kindle's own TrueType fonts, via
// golang.org/x/image/font/opentype (pure Go, so CGO_ENABLED=0 still works).
//
// The framebuffer implements draw.Image (below), so font.Drawer paints
// straight onto the screen and antialiased edges blend with what's under them.

import (
	"fmt"
	"image"
	"image/color"
	"os"
	"path/filepath"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

// Fonts to try, best first. All ship in /usr/java/lib/fonts on recent
// firmware; Amazon Ember is what the Kindle's own UI uses.
var (
	regularFonts = []string{"Amazon-Ember-Regular.ttf", "Helvetica_LT_65_Medium.ttf", "KindleBlackboxRegular.ttf"}
	boldFonts    = []string{"Amazon-Ember-Bold.ttf", "Helvetica_LT_75_Bold.ttf", "KindleBlackboxBold.ttf"}
)

type typeface struct {
	regular, bold *opentype.Font
}

// findTypeface loads the first regular and bold fonts it finds in dir. If no
// bold is found, regular is used for both.
func findTypeface(dir string) (*typeface, error) {
	pick := func(names []string) (*opentype.Font, error) {
		var firstErr error
		for _, n := range names {
			f, err := loadFont(filepath.Join(dir, n))
			if err == nil {
				return f, nil
			}
			if firstErr == nil {
				firstErr = err
			}
		}
		return nil, firstErr
	}
	reg, err := pick(regularFonts)
	if err != nil {
		return nil, fmt.Errorf("no usable font in %s: %w", dir, err)
	}
	bold, err := pick(boldFonts)
	if err != nil {
		bold = reg
	}
	return &typeface{regular: reg, bold: bold}, nil
}

func loadFont(path string) (*opentype.Font, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	f, err := opentype.Parse(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return f, nil
}

// newFace makes a face at a size in points. Giving the panel's real DPI means
// text comes out the same physical size on every Kindle model.
func newFace(f *opentype.Font, points, dpi float64) font.Face {
	face, err := opentype.NewFace(f, &opentype.FaceOptions{
		Size: points, DPI: dpi, Hinting: font.HintingFull,
	})
	if err != nil { // only fails on bad options, which are fixed here
		panic(err)
	}
	return face
}

// ---------------------------------------------------------------------------
// Framebuffer as a draw.Image

func (fb *framebuffer) ColorModel() color.Model { return color.GrayModel }
func (fb *framebuffer) Bounds() image.Rectangle { return image.Rect(0, 0, fb.w, fb.h) }
func (fb *framebuffer) At(x, y int) color.Color { return color.Gray{Y: fb.get(x, y)} }
func (fb *framebuffer) Set(x, y int, c color.Color) {
	fb.set(x, y, color.GrayModel.Convert(c).(color.Gray).Y)
}

// ---------------------------------------------------------------------------
// Drawing and measuring

// lineHeight is the recommended distance between baselines for face.
func lineHeight(face font.Face) int {
	return face.Metrics().Height.Ceil()
}

// drawText draws s with the top of its line box at y (not the baseline), so
// layout code can stack lines by adding lineHeight. ink: 0 = black.
// Returns the x just past the text.
func (fb *framebuffer) drawText(face font.Face, x, y int, s string, ink byte) int {
	d := font.Drawer{
		Dst:  fb,
		Src:  image.NewUniform(color.Gray{Y: ink}),
		Face: face,
		Dot:  fixed.P(x, y+face.Metrics().Ascent.Ceil()),
	}
	d.DrawString(s)
	return d.Dot.X.Ceil()
}

// textWidth is how many pixels s takes in face.
func textWidth(face font.Face, s string) int {
	return font.MeasureString(face, s).Ceil()
}

// clipToWidth shortens s until it fits in maxW pixels, ending in "..." if cut.
func clipToWidth(face font.Face, s string, maxW int) string {
	if textWidth(face, s) <= maxW {
		return s
	}
	r := []rune(s)
	for n := len(r) - 1; n > 0; n-- {
		if t := string(r[:n]) + "..."; textWidth(face, t) <= maxW {
			return t
		}
	}
	return ""
}
