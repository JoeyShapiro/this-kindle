#!/bin/sh
# Name: This Kindle
# Author: Joey
# DontUseFBInk

eips -c                                # clear screen
y=2
p() { eips 1 $y "$1"; y=$((y+1)); }
p "Firmware: $(cat /etc/prettyversion.txt 2>/dev/null)"
p "Kernel:   $(uname -r)"
p "CPU:      $(grep -m1 -i 'model name\|Hardware' /proc/cpuinfo | cut -d: -f2)"
p "Cores:    $(grep -c ^processor /proc/cpuinfo)"
p "RAM:      $(awk '/MemTotal/{print int($2/1024)" MB"}' /proc/meminfo)"
p "Storage:  $(df -h /mnt/us | awk 'NR==2{print $4" free of "$2}')"
p "Battery:  $(lipc-get-prop com.lab126.powerd battLevel)%"
p "Serial:   $(cat /proc/usid)"
p "Arch:     $(ls /lib/ld-linux-armhf.so.3 >/dev/null 2>&1 && echo armhf || echo armel)"

/mnt/us/this-kindle/this-kindle
