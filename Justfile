kindle := "root@192.168.1.3"
version := `python3 -c "import json; print('.'.join(map(str, json.load(open('package/manifest.json'))['version'])))"`
kpkg := "dist/this-kindle_" + version + "_kindle5-kindlepw2-kindlehf.kpkg"

# Cross-compile the binary into the package folder
build:
	CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=7 go build -o package/this-kindle

# Pack package/ into a .kpkg (gzipped tar, files at the archive root)
pack: build
	mkdir -p dist
	cd package && COPYFILE_DISABLE=1 tar --no-xattrs -czf ../{{kpkg}} *
	@echo "built {{kpkg}}"

# Copy the .kpkg to the Kindle's user storage, then install it with KPM
deploy: pack
	scp {{kpkg}} {{kindle}}:/mnt/us/this-kindle.kpkg
	ssh {{kindle}} /var/local/kmc/bin/kpm -y install file:///mnt/us/this-kindle.kpkg
