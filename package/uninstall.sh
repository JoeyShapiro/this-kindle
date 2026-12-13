#!/bin/sh
# Runs before KPM deletes the package folder. Don't delete ./ here: KPM does that.
# Called as `uninstall.sh upgrade` when upgrading.

# Only remove the scriptlet if it is still ours.
if [ -f /mnt/us/documents/this-kindle.sh ]; then
    if [ "$(md5sum < /mnt/us/documents/this-kindle.sh)" = "$(md5sum < ./scriptlets/this-kindle.sh)" ]; then
        rm /mnt/us/documents/this-kindle.sh
    fi
fi
