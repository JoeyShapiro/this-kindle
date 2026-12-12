build:
	CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=7 go build
dist:
	scp this-kindle.sh root@192.168.1.3:/mnt/us/this-kindle/
	scp this_kindle root@192.168.1.3:/mnt/us/this-kindle/
