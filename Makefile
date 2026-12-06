.PHONY: test build armv7 dist run

test:
	go test ./...

build:
	go build -o bin/tvbox-blocker ./cmd/tvbox-blocker

armv7:
	GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o dist/tvbox-blocker-linux-armv7 ./cmd/tvbox-blocker

dist:
	sh deploy/crosscompile.sh

run:
	go run ./cmd/tvbox-blocker -config configs/config.dev.yaml
