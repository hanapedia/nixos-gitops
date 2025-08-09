# ---- Configurable vars ------------------------------------------------------

GO           ?= go
BINARY       ?= nixos-gitopsd
CMD_PATH     ?= ./cmd/
OUT_DIR      ?= ./bin
PREFIX       ?= /usr/local
SBIN_DIR     ?= $(PREFIX)/bin

SYSTEMD_DIR  ?= /etc/systemd/system
SERVICE_NAME ?= nixos-gitopsd.service

CONFIG_DIR   ?= /etc/nixos-gitops
CONFIG_PATH  ?= $(CONFIG_DIR)/config.yaml

SUDO         ?= sudo
SYSTEMCTL    ?= $(SUDO) systemctl

# Version info for -ldflags (pkg/version)
VERSION  ?= $(shell git describe --tags --always --dirty=-dev 2>/dev/null || echo dev)
COMMIT   ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo none)
BUILDDATE?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)

LDFLAGS := -X github.com/hanapedia/nixos-gitops/pkg/version.Version=$(VERSION) \
           -X github.com/hanapedia/nixos-gitops/pkg/version.Commit=$(COMMIT) \
           -X github.com/hanapedia/nixos-gitops/pkg/version.BuildDate=$(BUILDDATE)

# ---- Phonies ----------------------------------------------------------------
.PHONY: all build clean install install-binary install-service install-config \
        reload enable start stop status uninstall-service run

.DEFAULT_GOAL := build

# ---- Build ------------------------------------------------------------------

build:
	@mkdir -p $(OUT_DIR)
	$(GO) build -ldflags '$(LDFLAGS)' -o $(OUT_DIR)/$(BINARY) $(CMD_PATH)

clean:
	rm -rf $(OUT_DIR)

# ---- Install ----------------------------------------------------------------

install: install-binary install-config install-service reload enable start

install-binary: build
	$(SUDO) install -m 0755 -D $(OUT_DIR)/$(BINARY) $(SBIN_DIR)/$(BINARY)

# Copies examples/config.yaml to /etc/nixos-gitops/config.yaml if it doesn't exist
install-config:
	@$(SUDO) mkdir -p $(CONFIG_DIR)
	@if [ -f "$(CONFIG_PATH)" ]; then \
		echo "Config exists at $(CONFIG_PATH) — skipping"; \
	else \
		$(SUDO) install -m 0644 -D examples/config.yaml $(CONFIG_PATH); \
		echo "Installed example config to $(CONFIG_PATH)"; \
	fi

# Copies the service unit from examples; adjust if you keep it elsewhere
install-service:
	$(SUDO) install -m 0644 -D examples/systemd/$(SERVICE_NAME) $(SYSTEMD_DIR)/$(SERVICE_NAME)

reload:
	$(SYSTEMCTL) daemon-reload

enable:
	$(SYSTEMCTL) enable $(SERVICE_NAME)

start:
	$(SYSTEMCTL) start $(SERVICE_NAME)

stop:
	$(SYSTEMCTL) stop $(SERVICE_NAME) || true

status:
	$(SYSTEMCTL) status $(SERVICE_NAME) --no-pager || true

uninstall-service: stop
	$(SYSTEMCTL) disable $(SERVICE_NAME) || true
	$(SUDO) rm -f $(SYSTEMD_DIR)/$(SERVICE_NAME)
	$(SYSTEMCTL) daemon-reload

# ---- Run locally (without systemd) ------------------------------------------

# Uses the default config path installed above. Override with CONFIG_PATH=/path
run: build
	$(OUT_DIR)/$(BINARY) daemon --config $(CONFIG_PATH)
