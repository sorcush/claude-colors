.PHONY: build test vet install

build:
	go build -o claude-colors .

test:
	go test ./...

vet:
	go vet ./...

install: build
	cp claude-colors /usr/local/bin/claude-colors
