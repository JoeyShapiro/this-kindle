package main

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

var (
	regularFonts = []string{"Amazon-Ember-Regular.ttf", "Helvetica_LT_65_Medium.ttf", "KindleBlackboxRegular.ttf"}
	boldFonts    = []string{"Amazon-Ember-Bold.ttf", "Helvetica_LT_75_Bold.ttf", "KindleBlackboxBold.ttf"}
)

type typeface struct {
	regular, bold *opentype.Font
}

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

func newFace(f *opentype.Font, points, dpi float64) font.Face {
	face, err := opentype.NewFace(f, &opentype.FaceOptions{
		Size: points, DPI: dpi, Hinting: font.HintingFull,
	})
	if err != nil {
		panic(err)
	}
	return face
}

func (fb *framebuffer) ColorModel() color.Model { return color.GrayModel }
func (fb *framebuffer) Bounds() image.Rectangle { return image.Rect(0, 0, fb.w, fb.h) }
func (fb *framebuffer) At(x, y int) color.Color { return color.Gray{Y: fb.get(x, y)} }
func (fb *framebuffer) Set(x, y int, c color.Color) {
	fb.set(x, y, color.GrayModel.Convert(c).(color.Gray).Y)
}

func lineHeight(face font.Face) int {
	return face.Metrics().Height.Ceil()
}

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

func textWidth(face font.Face, s string) int {
	return font.MeasureString(face, s).Ceil()
}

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
