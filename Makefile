all: lint build test

build:
	go build ./...

install:
	./scripts/make-install.sh

lint: fmt vet staticcheck misspell

fmt:
	./scripts/gofmt.sh

vet:
	go vet ./...

staticcheck:
	@command -v staticcheck >/dev/null || go install tool
	staticcheck ./...

test:
	go test -cover ./...

start:
	go run .

misspell:
	@command -v misspell >/dev/null || go install tool
	find . -name '*.go' -not -path './_repos/*' -not -path './download/test_downloads/*' -not -path './check/testdata/*' -print0 | xargs -0 misspell -error
