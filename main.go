// this_kindle: a "This PC"-style system info page for a jailbroken Kindle.
// Shows storage, battery, and device specs; tap X to exit, anywhere else to
// refresh.
//
// Build:  just build   (CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=7 go build)
//
// Files: main.go (framebuffer, e-ink refresh, touch), text.go (TrueType
// text), sysinfo.go (collecting the facts), ui.go (page layout).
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
	"os/exec"
	"path/filepath"
	"syscall"
	"time"
	"unsafe"
)

// ---------------------------------------------------------------------------
// ioctl helpers

func ioctlPtr(fd uintptr, req uintptr, arg unsafe.Pointer) error {
	_, _, e := syscall.Syscall(syscall.SYS_IOCTL, fd, req, uintptr(arg))
	if e != 0 {
		return e
	}
	return nil
}

func ioctlVal(fd uintptr, req uintptr, val uintptr) error {
	_, _, e := syscall.Syscall(syscall.SYS_IOCTL, fd, req, val)
	if e != 0 {
		return e
	}
	return nil
}

// Same as the _IOC() macro in <asm-generic/ioctl.h>.
func ioc(dir, typ, nr, size uintptr) uintptr {
	return dir<<30 | size<<16 | typ<<8 | nr
}

const (
	iocWrite = 1
	iocRead  = 2
)

// ---------------------------------------------------------------------------
// Framebuffer

const (
	fbioGetVScreenInfo = 0x4600
	fbioGetFScreenInfo = 0x4602
)

type framebuffer struct {
	file   *os.File
	mem    []byte
	w, h   int // visible size in pixels
	bpp    int // bits per pixel (usually 8 on Kindles: 1 byte = 1 gray pixel)
	stride int // bytes per row; often more than w*bpp/8 because rows are padded
	yoff   int // which row the visible screen starts at inside the buffer
	wMM    int // physical width in mm, if the driver reports it (else 0)
}

func openFramebuffer(path string) (*framebuffer, error) {
	f, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		return nil, err
	}

	// struct fb_var_screeninfo is 40 uint32s. Fields we use:
	// [0] xres  [1] yres  [5] yoffset  [6] bits_per_pixel  [23] width (mm)
	var v [40]uint32
	if err := ioctlPtr(f.Fd(), fbioGetVScreenInfo, unsafe.Pointer(&v[0])); err != nil {
		f.Close()
		return nil, fmt.Errorf("FBIOGET_VSCREENINFO: %w", err)
	}

	// struct fb_fix_screeninfo is 68 bytes on 32-bit ARM. Offsets below assume
	// GOARCH=arm, where "unsigned long" is 4 bytes:
	//   20: smem_len (total framebuffer memory)   44: line_length (stride)
	var fix [80]byte
	if err := ioctlPtr(f.Fd(), fbioGetFScreenInfo, unsafe.Pointer(&fix[0])); err != nil {
		f.Close()
		return nil, fmt.Errorf("FBIOGET_FSCREENINFO: %w", err)
	}
	smemLen := binary.LittleEndian.Uint32(fix[20:])
	lineLen := binary.LittleEndian.Uint32(fix[44:])

	mem, err := syscall.Mmap(int(f.Fd()), 0, int(smemLen),
		syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_SHARED)
	if err != nil {
		f.Close()
		return nil, fmt.Errorf("mmap: %w", err)
	}

	return &framebuffer{
		file: f, mem: mem,
		w: int(v[0]), h: int(v[1]), yoff: int(v[5]),
		bpp: int(v[6]), stride: int(lineLen),
		wMM: int(int32(v[23])), // -1 means unknown
	}, nil
}

// dpi works out pixels per inch from the reported physical width. Many
// drivers leave that blank, so fall back to a guess from the resolution:
// every Kindle 1000+ pixels wide is 300 ppi, older/basic ones are ~167.
func (fb *framebuffer) dpi() float64 {
	if fb.wMM > 0 {
		if d := float64(fb.w) * 25.4 / float64(fb.wMM); d >= 100 && d <= 400 {
			return d
		}
	}
	if fb.w >= 1000 {
		return 300
	}
	return 167
}

func (fb *framebuffer) close() {
	syscall.Munmap(fb.mem)
	fb.file.Close()
}

// set writes one pixel. gray: 0 = black, 255 = white.
func (fb *framebuffer) set(x, y int, gray byte) {
	if x < 0 || y < 0 || x >= fb.w || y >= fb.h {
		return
	}
	row := (y + fb.yoff) * fb.stride
	switch fb.bpp {
	case 8:
		p := row + x
		if p < len(fb.mem) {
			fb.mem[p] = gray
		}
	case 16: // RGB565
		p := row + x*2
		if p+1 < len(fb.mem) {
			c := uint16(gray>>3)<<11 | uint16(gray>>2)<<5 | uint16(gray>>3)
			binary.LittleEndian.PutUint16(fb.mem[p:], c)
		}
	case 32: // BGRA / RGBA: gray is the same either way
		p := row + x*4
		if p+3 < len(fb.mem) {
			fb.mem[p], fb.mem[p+1], fb.mem[p+2], fb.mem[p+3] = gray, gray, gray, 0xFF
		}
	}
}

// get reads one pixel back as gray, so antialiased text can blend with
// whatever is underneath. Off-screen reads as white.
func (fb *framebuffer) get(x, y int) byte {
	if x < 0 || y < 0 || x >= fb.w || y >= fb.h {
		return 0xFF
	}
	row := (y + fb.yoff) * fb.stride
	switch fb.bpp {
	case 8:
		if p := row + x; p < len(fb.mem) {
			return fb.mem[p]
		}
	case 16: // green channel has the most bits
		if p := row + x*2; p+1 < len(fb.mem) {
			c := binary.LittleEndian.Uint16(fb.mem[p:])
			return byte((c>>5)&0x3F) << 2
		}
	case 32:
		if p := row + x*4; p < len(fb.mem) {
			return fb.mem[p]
		}
	}
	return 0xFF
}

func (fb *framebuffer) fillRect(x0, y0, w, h int, gray byte) {
	for y := y0; y < y0+h; y++ {
		for x := x0; x < x0+w; x++ {
			fb.set(x, y, gray)
		}
	}
}

// strokeRect draws an outline `thick` pixels wide.
func (fb *framebuffer) strokeRect(x0, y0, w, h, thick int, gray byte) {
	fb.fillRect(x0, y0, w, thick, gray)
	fb.fillRect(x0, y0+h-thick, w, thick, gray)
	fb.fillRect(x0, y0, thick, h, gray)
	fb.fillRect(x0+w-thick, y0, thick, h, gray)
}

// drawX draws two thick diagonals inside a size x size box.
func (fb *framebuffer) drawX(x0, y0, size, thick int, gray byte) {
	half := thick / 2
	for i := 0; i < size; i++ {
		for t := -half; t <= half; t++ {
			if i+t >= 0 && i+t < size {
				fb.set(x0+i+t, y0+i, gray)        // "\"
				fb.set(x0+size-1-i-t, y0+i, gray) // "/"
			}
		}
	}
}

// ---------------------------------------------------------------------------
// E-ink refresh (via the fbink CLI for now)

func findFBInk() string {
	if p, err := exec.LookPath("fbink"); err == nil {
		return p
	}
	for _, p := range []string{
		"/usr/bin/fbink",
		"/usr/local/bin/fbink",
		"/var/local/kmc/bin/fbink",
		"/mnt/us/libkh/bin/fbink",
		"/mnt/us/koreader/fbink",
	} {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}

// refresh pushes the framebuffer contents to the panel. flash=true does a
// full black/white flash, which clears ghosting but is slower.
func refresh(fbink string, flash bool) {
	if fbink == "" {
		fmt.Println("warning: fbink not found; pixels are in the framebuffer but the panel won't update")
		return
	}
	arg := "-s"
	if flash {
		arg = "-fs" // -s must come last when grouping flags
	}
	if out, err := exec.Command(fbink, arg).CombinedOutput(); err != nil {
		fmt.Printf("fbink %s failed: %v\n%s", arg, err, out)
	}
}

// ---------------------------------------------------------------------------
// Touch input (evdev)

const (
	evKey = 0x01
	evAbs = 0x03

	absX           = 0x00
	absY           = 0x01
	absMTPositionX = 0x35
	absMTPositionY = 0x36
	absMTTracking  = 0x39
	btnTouch       = 0x14a
)

// struct input_event on 32-bit ARM: timeval (2 x 32-bit) + type + code + value.
type inputEvent struct {
	Sec, Usec uint32
	Type      uint16
	Code      uint16
	Value     int32
}

type touchscreen struct {
	file         *os.File
	name         string
	xCode, yCode uint16
	xMin, xMax   int32
	yMin, yMax   int32
}

func hasBit(bits []byte, n int) bool {
	return n/8 < len(bits) && bits[n/8]&(1<<(n%8)) != 0
}

func absRange(fd uintptr, code int) (min, max int32) {
	var info [6]int32 // value, minimum, maximum, fuzz, flat, resolution
	ioctlPtr(fd, ioc(iocRead, 'E', 0x40+uintptr(code), 24), unsafe.Pointer(&info[0]))
	return info[1], info[2]
}

// findTouchscreen picks the first /dev/input/event* that reports absolute
// X/Y positions (multitouch preferred).
func findTouchscreen() (*touchscreen, error) {
	paths, _ := filepath.Glob("/dev/input/event*")
	for _, p := range paths {
		f, err := os.Open(p)
		if err != nil {
			continue
		}
		var bits [8]byte // covers ABS codes 0x00..0x3f
		if err := ioctlPtr(f.Fd(), ioc(iocRead, 'E', 0x20+evAbs, 8), unsafe.Pointer(&bits[0])); err != nil {
			f.Close()
			continue
		}
		var xc, yc uint16
		switch {
		case hasBit(bits[:], absMTPositionX):
			xc, yc = absMTPositionX, absMTPositionY
		case hasBit(bits[:], absX):
			xc, yc = absX, absY
		default:
			f.Close()
			continue
		}
		var name [64]byte
		ioctlPtr(f.Fd(), ioc(iocRead, 'E', 0x06, 64), unsafe.Pointer(&name[0]))
		ts := &touchscreen{file: f, name: cString(name[:]), xCode: xc, yCode: yc}
		ts.xMin, ts.xMax = absRange(f.Fd(), int(xc))
		ts.yMin, ts.yMax = absRange(f.Fd(), int(yc))
		return ts, nil
	}
	return nil, fmt.Errorf("no touchscreen found in /dev/input")
}

func cString(b []byte) string {
	for i, c := range b {
		if c == 0 {
			return string(b[:i])
		}
	}
	return string(b)
}

// grab makes this process the only reader of the touchscreen, so taps don't
// also reach Amazon's UI. The kernel releases it automatically if we die.
func (ts *touchscreen) grab(on bool) error {
	v := uintptr(0)
	if on {
		v = 1
	}
	return ioctlVal(ts.file.Fd(), ioc(iocWrite, 'E', 0x90, 4), v)
}

// scale maps a raw touch coordinate to screen pixels.
func scale(v, min, max int32, size int) int {
	if max <= min {
		return int(v)
	}
	return int(int64(v-min) * int64(size) / int64(max-min+1))
}

// ---------------------------------------------------------------------------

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
