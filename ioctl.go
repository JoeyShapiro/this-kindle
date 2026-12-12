package main

// ioctl helpers shared by the framebuffer and touch code.

import (
	"syscall"
	"unsafe"
)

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
