VERSION ?= 1.2.0
GO_IMAGE ?= golang:1.27-trixie

.PHONY: test vet build docker-test docker-vuln docker-gosec docker-build

test:
	go test -race -count=1 ./...

vet:
	go vet ./...

build:
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X main.version=$(VERSION)" -o bin/muos-observer ./cmd/muos-observer

docker-test:
	docker run --rm -v "$(PWD):/src" -w /src $(GO_IMAGE) sh -c "go vet ./... && go test -race -count=1 ./..."

docker-vuln:
	docker run --rm -v "$(PWD):/src" -w /src $(GO_IMAGE) sh -c "go install golang.org/x/vuln/cmd/govulncheck@v1.10.0 && govulncheck ./..."

docker-gosec:
	docker run --rm -v "$(PWD):/src" -w /src $(GO_IMAGE) sh -c "go install github.com/securego/gosec/v2/cmd/gosec@v2.30.0 && gosec -fmt text ./..."

docker-build:
	docker build --build-arg VERSION=$(VERSION) -t muos-observer:$(VERSION) .
