package main

// Text rendering from a monospace glyph atlas.
//
// Atlas format (we'll make the real one later):
//
//   - A binary PGM image ("P5", maxval 255). ImageMagick, GIMP, or a few
//     lines of Python can write one.
//   - Printable ASCII 32..127 in a 16-column x 6-row grid, row-major, with
//     space in the top-left cell. 127 (DEL) is unused; leave it blank or put
//     a "missing glyph" box there.
//   - Every cell is the same size, so no metadata is needed:
//     cellW = width/16, cellH = height/6.
//   - Pixel value = ink coverage: 0 = background, 255 = full ink. Values in
//     between are antialiasing and get blended with whatever is underneath.
//     (So the image looks like white text on black.)
//
// Characters outside the atlas are drawn as '?'.

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
)

const (
	atlasCols  = 16
	atlasRows  = 6
	atlasFirst = 32
	atlasLast  = atlasFirst + atlasCols*atlasRows - 1 // 127
)

type atlas struct {
	pix          []byte // coverage, one byte per pixel
	stride       int    // bytes per row of pix
	cellW, cellH int
}

// loadAtlasPGM reads a P5 PGM laid out as described above.
func loadAtlasPGM(path string) (*atlas, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	r := bufio.NewReader(f)

	// Header: "P5" <ws> width <ws> height <ws> maxval <one ws byte> data.
	// '#' starts a comment that runs to the end of the line.
	token := func() (string, error) {
		var tok []byte
		for {
			c, err := r.ReadByte()
			if err != nil {
				return "", err
			}
			switch {
			case c == '#':
				if _, err := r.ReadString('\n'); err != nil {
					return "", err
				}
			case c == ' ' || c == '\t' || c == '\n' || c == '\r':
				if len(tok) > 0 {
					return string(tok), nil
				}
			default:
				tok = append(tok, c)
			}
		}
	}
	num := func() (int, error) {
		t, err := token()
		if err != nil {
			return 0, err
		}
		return strconv.Atoi(t)
	}

	magic, err := token()
	if err != nil || magic != "P5" {
		return nil, fmt.Errorf("%s: not a binary PGM (want P5)", path)
	}
	w, err1 := num()
	h, err2 := num()
	maxval, err3 := num()
	if err1 != nil || err2 != nil || err3 != nil {
		return nil, fmt.Errorf("%s: bad PGM header", path)
	}
	if maxval != 255 {
		return nil, fmt.Errorf("%s: maxval %d, want 255", path, maxval)
	}
	if w%atlasCols != 0 || h%atlasRows != 0 {
		return nil, fmt.Errorf("%s: %dx%d is not a %dx%d grid of equal cells",
			path, w, h, atlasCols, atlasRows)
	}

	pix := make([]byte, w*h)
	if _, err := io.ReadFull(r, pix); err != nil {
		return nil, fmt.Errorf("%s: pixel data: %w", path, err)
	}
	return &atlas{pix: pix, stride: w, cellW: w / atlasCols, cellH: h / atlasRows}, nil
}

// placeholderAtlas builds a stand-in so layout can be tested before the real
// font exists: every visible character is a hollow box, short for lowercase
// and tall for everything else, so lines of text still look like text.
func placeholderAtlas(cellW, cellH int) *atlas {
	w, h := cellW*atlasCols, cellH*atlasRows
	a := &atlas{pix: make([]byte, w*h), stride: w, cellW: cellW, cellH: cellH}
	for c := atlasFirst + 1; c < atlasLast; c++ { // skip space and DEL
		i := c - atlasFirst
		ox, oy := (i%atlasCols)*cellW, (i/atlasCols)*cellH
		x0, x1 := 1, cellW-2
		top, bottom := cellH/6, cellH*5/6 // leave room for ascenders/descenders
		if c >= 'a' && c <= 'z' {
			top = cellH * 2 / 5
		}
		for y := top; y <= bottom; y++ {
			for x := x0; x <= x1; x++ {
				if y == top || y == bottom || x == x0 || x == x1 {
					a.pix[(oy+y)*w+ox+x] = 255
				}
			}
		}
	}
	return a
}

// cell returns the top-left corner of r's glyph inside the atlas image.
func (a *atlas) cell(r rune) (int, int) {
	if r < atlasFirst || r > atlasLast {
		r = '?'
	}
	i := int(r) - atlasFirst
	return (i % atlasCols) * a.cellW, (i / atlasCols) * a.cellH
}

// textWidth is how many pixels s takes at the given integer scale.
func (a *atlas) textWidth(s string, scale int) int {
	return len([]rune(s)) * a.cellW * scale
}

// drawText draws s with its top-left corner at (x, y). Each atlas pixel
// becomes a scale x scale block. ink is the text color (0 = black). Returns
// the x just past the last character.
func (fb *framebuffer) drawText(a *atlas, x, y int, s string, scale int, ink byte) int {
	if scale < 1 {
		scale = 1
	}
	for _, r := range s {
		cx, cy := a.cell(r)
		for gy := 0; gy < a.cellH; gy++ {
			row := a.pix[(cy+gy)*a.stride+cx:]
			for gx := 0; gx < a.cellW; gx++ {
				cov := int(row[gx])
				if cov == 0 {
					continue
				}
				for sy := 0; sy < scale; sy++ {
					for sx := 0; sx < scale; sx++ {
						px, py := x+gx*scale+sx, y+gy*scale+sy
						if cov == 255 {
							fb.set(px, py, ink)
							continue
						}
						bg := int(fb.get(px, py))
						fb.set(px, py, byte(bg+(int(ink)-bg)*cov/255))
					}
				}
			}
		}
		x += a.cellW * scale
	}
	return x
}

// drawTextBold fakes a bold weight by drawing twice, one pixel apart.
func (fb *framebuffer) drawTextBold(a *atlas, x, y int, s string, scale int, ink byte) int {
	fb.drawText(a, x+1, y, s, scale, ink)
	return fb.drawText(a, x, y, s, scale, ink) + 1
}

// clip shortens s to at most n characters, ending in "..." if cut.
func clip(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	if n <= 3 {
		return string(r[:max(n, 0)])
	}
	return string(r[:n-3]) + "..."
}
