.PHONY: build lint test test-race words

build:
	go build ./...

lint:
	golangci-lint run

test:
	go test ./...

test-race:
	go test -race ./...

words:
	go test ./send -run '^TestWordsFileIsCurrent$$' -update
