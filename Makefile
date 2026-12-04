VERSION ?= 0.3.0
GO_IMAGE ?= golang:1.26-bookworm

.PHONY: test vet build docker-test docker-vuln docker-build

test:
	go test -race -count=1 ./...

vet:
	go vet ./...

build:
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X main.version=$(VERSION)" -o bin/muos-observer ./cmd/muos-observer

docker-test:
	docker run --rm -v "$(PWD):/src" -w /src $(GO_IMAGE) sh -c "go vet ./... && go test -race -count=1 ./..."

docker-vuln:
	docker run --rm -v "$(PWD):/src" -w /src $(GO_IMAGE) sh -c "go install golang.org/x/vuln/cmd/govulncheck@latest && govulncheck ./..."

docker-build:
	docker build --build-arg VERSION=$(VERSION) -t muos-observer:$(VERSION) .
