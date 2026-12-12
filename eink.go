package main

// E-ink refresh (via the fbink CLI for now).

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
