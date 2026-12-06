.PHONY: test build armv7 dist release run

test:
	go test ./...

build:
	go build -o bin/tvbox-blocker ./cmd/tvbox-blocker

armv7:
	GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o dist/tvbox-blocker-linux-armv7 ./cmd/tvbox-blocker

dist:
	sh deploy/crosscompile.sh

# Artefatos de release (tarballs + .deb + checksums) em dist/.
# Os .deb exigem o nfpm no PATH (go install github.com/goreleaser/nfpm/v2/cmd/nfpm@latest).
# Uso: make release VERSION=1.0.0
release:
	sh deploy/release.sh $(VERSION)

run:
	go run ./cmd/tvbox-blocker -config configs/config.dev.yaml
