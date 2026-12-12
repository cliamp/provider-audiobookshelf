.PHONY: build test check install

build:
	cliamp plugins build .

test:
	go test ./...

check: test build
	cliamp plugins check audiobookshelf.wasm
	cliamp plugins test audiobookshelf.wasm

install: check
	cliamp plugins install ./audiobookshelf.wasm
