package main

import (
	"encoding/binary"
	"fmt"
	"os"
)

func main() {
	fb, err := openFramebuffer("/dev/fb0")
	if err != nil {
		fmt.Println("framebuffer:", err)
		os.Exit(1)
	}
	defer fb.close()
	dpi := fb.dpi()
	fmt.Printf("screen %dx%d, %d bpp, stride %d bytes, yoffset %d, %.0f dpi\n",
		fb.w, fb.h, fb.bpp, fb.stride, fb.yoff, dpi)

	tf, err := findTypeface("/usr/java/lib/fonts")
	if err != nil {
		fmt.Println("fonts:", err)
		os.Exit(1)
	}
	st := newStyles(tf, dpi)

	fbink := findFBInk()
	fmt.Println("fbink:", fbink)

	closeBtn := drawPage(fb, st, gatherSysInfo())
	refresh(fbink, true)

	ts, err := findTouchscreen()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	defer ts.file.Close()
	fmt.Printf("touch: %s  x[%d..%d] y[%d..%d]\n", ts.name, ts.xMin, ts.xMax, ts.yMin, ts.yMax)
	if err := ts.grab(true); err != nil {
		fmt.Println("grab failed (continuing):", err)
	}
	defer ts.grab(false)

	var rawX, rawY int32
	for {
		var ev inputEvent
		if err := binary.Read(ts.file, binary.LittleEndian, &ev); err != nil {
			fmt.Println("read:", err)
			return
		}

		released := false
		switch {
		case ev.Type == evAbs && ev.Code == ts.xCode:
			rawX = ev.Value
		case ev.Type == evAbs && ev.Code == ts.yCode:
			rawY = ev.Value
		case ev.Type == evAbs && ev.Code == absMTTracking && ev.Value == -1:
			released = true
		case ev.Type == evKey && ev.Code == btnTouch && ev.Value == 0:
			released = true
		}
		if !released {
			continue
		}

		x := scale(rawX, ts.xMin, ts.xMax, fb.w)
		y := scale(rawY, ts.yMin, ts.yMax, fb.h)
		fmt.Printf("tap raw=(%d,%d) screen=(%d,%d)\n", rawX, rawY, x, y)

		if closeBtn.contains(x, y, closeBtn.w/3) {
			fmt.Println("close tapped")
			fb.fillRect(0, 0, fb.w, fb.h, 0xFF)
			refresh(fbink, true)
			return
		}

		closeBtn = drawPage(fb, st, gatherSysInfo())
		refresh(fbink, false)
	}
}
