package main

// Lays out the "This Kindle" page, modeled on Windows' "This PC":
//
//   This Kindle                              [X]
//   ---------------------------------------------
//   Devices and drives
//     User storage
//     [############..........................]
//     2.1 GB free of 3.0 GB
//     Battery
//     [##############################........]
//     81%, charging
//
//   Device specifications
//     Firmware      Kindle 5.16.2.1.1 (...)
//     Processor     Freescale i.MX 6SoloLite ...
//     ...
//
//          Tap X to close, anywhere else to refresh

import (
	"fmt"

	"golang.org/x/image/font"
)

const (
	black    = 0x00
	darkGray = 0x55
	gray     = 0x88
	white    = 0xFF
)

// styles are the faces the page uses, sized in points for the panel's DPI.
type styles struct {
	title, heading, body, hint font.Face
}

func newStyles(t *typeface, dpi float64) *styles {
	return &styles{
		title:   newFace(t.bold, 16, dpi),
		heading: newFace(t.bold, 9, dpi),
		body:    newFace(t.regular, 8, dpi),
		hint:    newFace(t.regular, 7, dpi),
	}
}

type rect struct{ x, y, w, h int }

// contains reports whether (x, y) is inside r, grown by slop on every side.
func (r rect) contains(x, y, slop int) bool {
	return x >= r.x-slop && x < r.x+r.w+slop && y >= r.y-slop && y < r.y+r.h+slop
}

// drawPage paints the whole screen and returns where the close button is.
func drawPage(fb *framebuffer, st *styles, info *sysInfo) rect {
	fb.fillRect(0, 0, fb.w, fb.h, white)

	lineH := lineHeight(st.body)
	gap := lineH / 2
	margin := fb.w / 20
	left := margin + lineH // indent under section headings
	right := fb.w - margin
	contentW := right - left

	// Header: title on the left, close button on the right.
	size := fb.w / 10
	closeBtn := rect{fb.w - size - size/4, size / 4, size, size}
	fb.strokeRect(closeBtn.x, closeBtn.y, size, size, 4, black)
	pad := size / 5
	fb.drawX(closeBtn.x+pad, closeBtn.y+pad, size-2*pad, size/12+1, black)

	titleH := lineHeight(st.title)
	fb.drawText(st.title, margin, closeBtn.y+(size-titleH)/2, "This Kindle", black)

	y := closeBtn.y + size + margin/2
	fb.fillRect(margin, y, right-margin, 2, black)
	y += lineH

	// Devices and drives: one usage bar per filesystem, plus the battery.
	fb.drawText(st.heading, margin, y, "Devices and drives", black)
	y += lineHeight(st.heading) + gap/2

	barH := lineH * 2 / 3
	bar := func(name string, frac float64, caption string, warn bool) {
		fb.drawText(st.body, left, y, name, black)
		y += lineH
		fb.drawMeter(left, y, contentW, barH, frac, warn)
		y += barH + gap/2
		fb.drawText(st.body, left, y, caption, darkGray)
		y += lineH + gap
	}

	for _, d := range info.Drives {
		used := float64(d.Total-d.Free) / float64(d.Total)
		bar(d.Name, used,
			fmt.Sprintf("%s free of %s", humanBytes(d.Free), humanBytes(d.Total)),
			used > 0.9) // Windows turns the bar red here; we go black
	}
	if info.Battery >= 0 {
		caption := fmt.Sprintf("%d%%", info.Battery)
		if info.Charging {
			caption += ", charging"
		}
		bar("Battery", float64(info.Battery)/100, caption, info.Battery <= 10)
	}
	y += gap

	// Device specifications: two-column table. The value column starts just
	// past the widest key.
	fb.drawText(st.heading, margin, y, "Device specifications", black)
	y += lineHeight(st.heading) + gap/2

	specs := info.specs()
	keyW := 0
	for _, kv := range specs {
		keyW = max(keyW, textWidth(st.body, kv[0]))
	}
	valueX := left + keyW + lineH
	for _, kv := range specs {
		fb.drawText(st.body, left, y, kv[0], darkGray)
		fb.drawText(st.body, valueX, y, clipToWidth(st.body, kv[1], right-valueX), black)
		y += lineH
	}

	// Footer hint, centered at the bottom.
	hint := "Tap X to close, anywhere else to refresh"
	hintH := lineHeight(st.hint)
	fb.drawText(st.hint, (fb.w-textWidth(st.hint, hint))/2, fb.h-margin-hintH, hint, gray)

	return closeBtn
}

// drawMeter draws a horizontal usage bar filled to frac (0..1). warn draws
// the fill solid black instead of dark gray, for "almost full".
func (fb *framebuffer) drawMeter(x, y, w, h int, frac float64, warn bool) {
	frac = min(max(frac, 0), 1)
	fill := byte(darkGray)
	if warn {
		fill = black
	}
	fb.fillRect(x, y, w, h, white)
	fb.fillRect(x, y, int(float64(w)*frac), h, fill)
	fb.strokeRect(x, y, w, h, 2, black)
}
