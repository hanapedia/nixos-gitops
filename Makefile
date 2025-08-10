# ---- Configurable vars ------------------------------------------------------

GO            ?= go
BINARY        ?= nixos-gitopsd
CMD_PATH      ?= ./cmd/
OUT_DIR       ?= ./bin
PREFIX        ?= /usr/local
SBIN_DIR      ?= $(PREFIX)/bin

CONFIG_DIR    ?= /etc/nixos-gitops
CONFIG_PATH   ?= $(CONFIG_DIR)/config.yaml

SUDO          ?= sudo

IMAGE         ?= nixos-server-r596/hanapedia/nixos-gitops
TAG           ?= dev
CONTAINERFILE ?= Dockerfile


# Version info for -ldflags (pkg/version)
VERSION  ?= $(shell git describe --tags --always --dirty=-dev 2>/dev/null || echo dev)
COMMIT   ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo none)
BUILDDATE?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)

LDFLAGS := -X github.com/hanapedia/nixos-gitops/pkg/version.Version=$(VERSION) \
           -X github.com/hanapedia/nixos-gitops/pkg/version.Commit=$(COMMIT) \
           -X github.com/hanapedia/nixos-gitops/pkg/version.BuildDate=$(BUILDDATE)

# ---- Phonies ----------------------------------------------------------------
.PHONY: build clean install-config image push

.DEFAULT_GOAL := build

# ---- Build ------------------------------------------------------------------

build:
	@mkdir -p $(OUT_DIR)
	$(GO) build -ldflags '$(LDFLAGS)' -o $(OUT_DIR)/$(BINARY) $(CMD_PATH)

clean:
	rm -rf $(OUT_DIR)

# Copies examples/config.yaml to /etc/nixos-gitops/config.yaml if it doesn't exist
install-config:
	@$(SUDO) mkdir -p $(CONFIG_DIR)
	$(SUDO) install -m 0644 -D examples/config.yaml $(CONFIG_PATH); 
	echo "Installed example config to $(CONFIG_PATH)"; 

image: build
	podman build -t $(IMAGE):$(TAG) -f $(CONTAINERFILE) .

push:
	podman push $(IMAGE):$(TAG)
