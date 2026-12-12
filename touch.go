package main

import (
	"fmt"
	"os"
	"path/filepath"
	"unsafe"
)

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

// struct input_event layout on 32-bit ARM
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
	var info [6]int32
	ioctlPtr(fd, ioc(iocRead, 'E', 0x40+uintptr(code), 24), unsafe.Pointer(&info[0]))
	return info[1], info[2]
}

func findTouchscreen() (*touchscreen, error) {
	paths, _ := filepath.Glob("/dev/input/event*")
	for _, p := range paths {
		f, err := os.Open(p)
		if err != nil {
			continue
		}
		var bits [8]byte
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

func (ts *touchscreen) grab(on bool) error {
	v := uintptr(0)
	if on {
		v = 1
	}
	return ioctlVal(ts.file.Fd(), ioc(iocWrite, 'E', 0x90, 4), v)
}

func scale(v, min, max int32, size int) int {
	if max <= min {
		return int(v)
	}
	return int(int64(v-min) * int64(size) / int64(max-min+1))
}
