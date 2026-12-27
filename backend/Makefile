.PHONY: help build run test lint format tidy

VERSION ?= 0.0.0-dev

help:
	@echo "  build            build ./bin/opencloud-cast"
	@echo "  build-linux-ARCH build the binary for the Docker image, like build-linux-arm64"
	@echo "  run              build + run the server with OC_URL=https://localhost:9200 insecure"
	@echo "  test             go test ./..."
	@echo "  lint             golangci-lint run"
	@echo "  format           gofmt -w ."
	@echo "  tidy             go mod tidy"

build:
	CGO_ENABLED=0 go build -o bin/opencloud-cast ./cmd/cast

build-linux-%:
	CGO_ENABLED=0 GOOS=linux GOARCH=$* go build \
		-ldflags "-X github.com/dschmidt/opencloud-cast/backend/pkg/version.String=$(VERSION)" \
		-o bin/linux-$*/opencloud-cast ./cmd/cast

run: build
	CAST_HTTP_ADDR=:9112 OC_URL=https://localhost:9200 OC_INSECURE=true ./bin/opencloud-cast server

test:
	go test ./...

lint:
	golangci-lint run

format:
	gofmt -w .

tidy:
	go mod tidy
