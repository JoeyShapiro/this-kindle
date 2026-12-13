#!/bin/sh
# Runs from the package folder via `kpm launch this-kindle`.

# Keep the Kindle awake and pause Amazon's UI so it doesn't draw over us.
lipc-set-prop com.lab126.powerd preventScreenSaver 1
killall -STOP cvm 2>/dev/null

./this-kindle "$@"

# Put everything back, even if the program crashed.
killall -CONT cvm 2>/dev/null
lipc-set-prop com.lab126.powerd preventScreenSaver 0
lipc-set-prop com.lab126.appmgrd start app://com.lab126.booklet.home
