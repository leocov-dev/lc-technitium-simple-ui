APP_NAME := server
OUT_DIR := dist
BIN_PATH := $(OUT_DIR)/$(APP_NAME)

VERSION_TAG ?= dev
LDFLAGS := -X 'lc-technitium-simple-ui/internal/buildinfo.VersionTag=$(VERSION_TAG)'

.PHONY: build clean test run docs

build:
	mkdir -p $(OUT_DIR)
	go build -ldflags "$(LDFLAGS)" -o $(BIN_PATH) ./cmd/server

test:
	go test ./...

run:
	go run -ldflags "$(LDFLAGS)" ./cmd/server

# swag fails if modules are still downloading while it resolves dependencies
docs:
	go mod download
	env -u GOROOT -u GOBIN go run github.com/swaggo/swag/cmd/swag@v1.16.4 init -g cmd/server/main.go -o internal/swaggerdocs --parseDependency --parseInternal

clean:
	rm -rf $(OUT_DIR)
