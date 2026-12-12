// this_kindle: a "This PC"-style system info page for a jailbroken Kindle.
// Shows storage, battery, and device specs; tap X to exit, anywhere else to
// refresh.
//
// Build:  just build   (CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=7 go build)
//
// Files:
//
//	main.go         flags, setup, and the tap event loop
//	framebuffer.go  /dev/fb0 mmap and pixel drawing
//	eink.go         e-ink refresh (via fbink)
//	touch.go        finding and reading the touchscreen
//	ioctl.go        ioctl helpers
//	text.go         TrueType text
//	sysinfo.go      collecting the facts
//	ui.go           page layout
//
// How it works:
//  1. Open /dev/fb0, ask the kernel for the screen size and memory layout
//     (two ioctls), then mmap the framebuffer so it's just a []byte.
//  2. Write pixels into that []byte.
//  3. Tell the e-ink controller to refresh. For now this shells out to
//     `fbink -s`, which ships with the jailbreak. Doing that ioctl ourselves is
//     the next step, once we know which chip this Kindle has.
//  4. Find the touchscreen in /dev/input, grab it, and read raw events
//     until a tap lands inside the X.
//
// No dependencies outside the standard library.
package main

import (
	"encoding/binary"
	"flag"
	"fmt"
	"os"
	"time"
)

func main() {
	timeout := flag.Duration("timeout", 5*time.Minute, "exit automatically after this long (safety net)")
	fontDir := flag.String("fonts", "/usr/java/lib/fonts", "folder with the Kindle's .ttf fonts")
	dpiFlag := flag.Float64("dpi", 0, "override the panel's pixels per inch (0 = detect)")
	dump := flag.Bool("dump", false, "print system info to stdout and exit, without touching the screen")
	flag.Parse()

	if *dump {
		gatherSysInfo().print()
		return
	}

	fb, err := openFramebuffer("/dev/fb0")
	if err != nil {
		fmt.Println("framebuffer:", err)
		os.Exit(1)
	}
	defer fb.close()
	dpi := fb.dpi()
	if *dpiFlag > 0 {
		dpi = *dpiFlag
	}
	fmt.Printf("screen %dx%d, %d bpp, stride %d bytes, yoffset %d, %.0f dpi\n",
		fb.w, fb.h, fb.bpp, fb.stride, fb.yoff, dpi)

	tf, err := findTypeface(*fontDir)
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

	time.AfterFunc(*timeout, func() {
		fmt.Println("timeout, exiting")
		os.Exit(0) // kernel releases the grab for us
	})

	// Event loop: remember the last X/Y, act when the finger lifts.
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

		// Generous hit area: fingers are imprecise.
		if closeBtn.contains(x, y, closeBtn.w/3) {
			fmt.Println("close tapped")
			fb.fillRect(0, 0, fb.w, fb.h, 0xFF)
			refresh(fbink, true)
			return
		}

		// Anything else: re-read the numbers and redraw.
		closeBtn = drawPage(fb, st, gatherSysInfo())
		refresh(fbink, false)
	}
}
