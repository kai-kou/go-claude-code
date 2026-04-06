.PHONY: build test lint clean coverage

BINARY := claude-cli
CMD := ./cmd/claude-cli

build:
	go build -o $(BINARY) $(CMD)

test:
	go test ./... -count=1

coverage:
	go test ./... -count=1 -coverprofile=coverage.out
	go tool cover -func=coverage.out

lint:
	golangci-lint run ./...

clean:
	rm -f $(BINARY) coverage.out

install: build
	mv $(BINARY) $(GOPATH)/bin/$(BINARY)
