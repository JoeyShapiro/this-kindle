#!/bin/sh
# Runs from the unpacked package folder after KPM extracts it.
# Called as `install.sh upgrade` when upgrading.

chmod +x ./this-kindle ./launch.sh
cp ./scriptlets/this-kindle.sh /mnt/us/documents/this-kindle.sh
echo "This Kindle installed"
