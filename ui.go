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

import "fmt"

const (
	black    = 0x00
	darkGray = 0x55
	gray     = 0xAA
	white    = 0xFF
)

type rect struct{ x, y, w, h int }

// contains reports whether (x, y) is inside r, grown by slop on every side.
func (r rect) contains(x, y, slop int) bool {
	return x >= r.x-slop && x < r.x+r.w+slop && y >= r.y-slop && y < r.y+r.h+slop
}

// bodyScale picks an integer zoom so a line of body text holds about 50
// characters, whatever the atlas cell size and screen resolution.
func bodyScale(fb *framebuffer, a *atlas) int {
	return max(1, fb.w/(50*a.cellW))
}

// drawPage paints the whole screen and returns where the close button is.
func drawPage(fb *framebuffer, a *atlas, info *sysInfo) rect {
	fb.fillRect(0, 0, fb.w, fb.h, white)

	s := bodyScale(fb, a)
	cw, ch := a.cellW*s, a.cellH*s
	lineH := ch * 5 / 4
	margin := fb.w / 20
	indent := cw * 2
	left := margin + indent
	contentW := fb.w - margin - left

	// Header: title on the left, close button on the right.
	size := fb.w / 10
	closeBtn := rect{fb.w - size - size/4, size / 4, size, size}
	fb.strokeRect(closeBtn.x, closeBtn.y, size, size, 4, black)
	pad := size / 5
	fb.drawX(closeBtn.x+pad, closeBtn.y+pad, size-2*pad, size/12+1, black)

	ts := s * 2
	if a.cellH*ts > size { // keep the title no taller than the button
		ts = max(1, size/a.cellH)
	}
	fb.drawTextBold(a, margin, closeBtn.y+(size-a.cellH*ts)/2, "This Kindle", ts, black)

	y := closeBtn.y + size + margin/2
	fb.fillRect(margin, y, fb.w-2*margin, 2, black)
	y += lineH

	// Devices and drives: one usage bar per filesystem, plus the battery.
	fb.drawTextBold(a, margin, y, "Devices and drives", s, black)
	y += lineH + ch/2

	bar := func(name string, frac float64, caption string, warn bool) {
		fb.drawText(a, left, y, name, s, black)
		y += lineH
		fb.drawMeter(left, y, contentW, ch, frac, warn)
		y += ch + ch/3
		fb.drawText(a, left, y, caption, s, darkGray)
		y += lineH + ch/2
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
	y += ch / 2

	// Device specifications: two-column key/value table.
	fb.drawTextBold(a, margin, y, "Device specifications", s, black)
	y += lineH + ch/2

	const keyCols = 13
	valueX := left + keyCols*cw
	valueCols := (fb.w - margin - valueX) / cw
	for _, kv := range info.specs() {
		fb.drawText(a, left, y, kv[0], s, darkGray)
		fb.drawText(a, valueX, y, clip(kv[1], valueCols), s, black)
		y += lineH
	}

	// Footer hint, centered at the bottom.
	hint := "Tap X to close, anywhere else to refresh"
	fb.drawText(a, (fb.w-a.textWidth(hint, s))/2, fb.h-margin-ch, hint, s, gray)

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
