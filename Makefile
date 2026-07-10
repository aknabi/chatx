BINARY := chatx
DIST := dist
VERSION ?= dev

.PHONY: build test race vet fmt-check docs-check check build-all snapshot clean

build:
	go build -ldflags "-X main.version=$(VERSION)" -o $(BINARY) ./cmd/chatx

test:
	go test ./...

race:
	go test -race ./...

vet:
	go vet ./...

docs-check:
	python3 scripts/check-doc-links.py

fmt-check:
	@test -z "$$(gofmt -l .)" || (echo "Run gofmt on:"; gofmt -l .; exit 1)

check: fmt-check docs-check vet test race
	go build ./cmd/chatx

build-all:
	mkdir -p $(DIST)
	CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -o $(DIST)/chatx-darwin-amd64 ./cmd/chatx
	CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -o $(DIST)/chatx-darwin-arm64 ./cmd/chatx
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o $(DIST)/chatx-linux-amd64 ./cmd/chatx
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -o $(DIST)/chatx-linux-arm64 ./cmd/chatx
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -o $(DIST)/chatx-windows-amd64.exe ./cmd/chatx
	CGO_ENABLED=0 GOOS=windows GOARCH=arm64 go build -o $(DIST)/chatx-windows-arm64.exe ./cmd/chatx

snapshot:
	goreleaser release --snapshot --clean

clean:
	rm -rf $(BINARY) $(DIST)
