VERSION ?= $(shell git describe --tags --exact-match --match 'v*' 2>/dev/null | sed 's/^v//')
VERSION := $(if $(strip $(VERSION)),$(VERSION),dev)
LDFLAGS := -s -w -X main.Version=$(VERSION)
BIN_DIR = dist
BINARY_NAME = token-analyzer

.PHONY: all build test clean release desktop desktop-dev desktop-test

all: test build


# WebUI 唯一源码是 internal/server/webui.html（Go embed 直引），无 copy/sync。
build:
	@mkdir -p $(BIN_DIR)
	go build -ldflags "$(LDFLAGS)" -o $(BIN_DIR)/$(BINARY_NAME) ./cmd/token-analyzer
	@echo "Build successful: $(BIN_DIR)/$(BINARY_NAME)"

# 桌面 App：MyGo 原生 UI，独立子模块（Go 1.27.3+），产物在 desktop/build/。
desktop:
	go -C desktop tool mygo build

desktop-dev:
	go -C desktop tool mygo dev

desktop-test:
	go -C desktop test ./...

test:
	go test -v ./...

clean:
	rm -rf $(BIN_DIR)/token-analyzer* desktop/build desktop/.mygo

release:
	@mkdir -p $(BIN_DIR)
	GOOS=linux GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -o $(BIN_DIR)/token-analyzer-linux-amd64 ./cmd/token-analyzer
	GOOS=linux GOARCH=arm64 go build -ldflags "$(LDFLAGS)" -o $(BIN_DIR)/token-analyzer-linux-arm64 ./cmd/token-analyzer
	GOOS=darwin GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -o $(BIN_DIR)/token-analyzer-darwin-amd64 ./cmd/token-analyzer
	GOOS=darwin GOARCH=arm64 go build -ldflags "$(LDFLAGS)" -o $(BIN_DIR)/token-analyzer-darwin-arm64 ./cmd/token-analyzer
	GOOS=windows GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -o $(BIN_DIR)/token-analyzer-windows-amd64.exe ./cmd/token-analyzer
	@echo "Cross-compilation release builds completed in $(BIN_DIR)/"
