BINARY := bin/foundry-autopilot-dashboard

.PHONY: build test fmt vet run
build:
	mkdir -p bin
	go build -trimpath -ldflags="-s -w" -o $(BINARY) ./cmd/dashboard

test:
	go test ./...

fmt:
	gofmt -w $$(find . -name '*.go')

vet:
	go vet ./...

run:
	go run ./cmd/dashboard
