.PHONY: build pack install uninstall clean
.DEFAULT_GOAL := build

# Output binary
BINARY := openvpn-ui

# Version info

# Directory of this Makefile
MAKEFILE_DIR := $(dir $(abspath $(lastword $(MAKEFILE_LIST))))

# Install paths

# Default target: build with all optimizations
build:
	go env -w GOFLAGS="-buildvcs=false" GO111MODULE='auto' CGO_ENABLED=1 CC=musl-gcc
	go build

pack:
	bee pack -exr='^vendor|^ace.tar.bz2|^data.db|^build|^KODA.md|^docs|Makefile|^internal'

# Install as systemd service
install: build

# Uninstall
uninstall:

# Clean build artifacts
clean:
	rn -f openvpn-ui openvpn-ui.tar.gz

# Format and lint
fmt:
	go fmt ./...
	go vet ./...

# Update dependencies
deps:
	go mod tidy
	go mod download
