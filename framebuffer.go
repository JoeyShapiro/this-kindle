package main

// Framebuffer: open /dev/fb0, mmap it, and draw pixels into it.

import (
	"encoding/binary"
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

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
