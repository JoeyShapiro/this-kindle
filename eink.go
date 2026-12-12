package main

import (
	"fmt"
	"os"
	"os/exec"
)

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

func refresh(fbink string, flash bool) {
	if fbink == "" {
		fmt.Println("warning: fbink not found; pixels are in the framebuffer but the panel won't update")
		return
	}
	arg := "-s"
	if flash {
		arg = "-fs"
	}
	if out, err := exec.Command(fbink, arg).CombinedOutput(); err != nil {
		fmt.Printf("fbink %s failed: %v\n%s", arg, err, out)
	}
}
