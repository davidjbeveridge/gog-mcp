VERSION ?=

.PHONY: build test manifest release mcpb mcpb-sign clean

build:
	go build -ldflags="-X main.version=$${VERSION:-dev}" -o ./bin/gog-mcp ./cmd/gog-mcp

test:
	go test ./...

manifest: build
	./bin/gog-mcp --export-manifest ./docs/tool-manifest.json

release:
	VERSION="$(VERSION)" ./scripts/build-release.sh

mcpb:
	VERSION="$(VERSION)" ./scripts/build-mcpb.sh

mcpb-sign:
	./scripts/sign-mcpb.sh

clean:
	rm -rf ./dist
