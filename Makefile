SHELL := /usr/bin/env bash
BINARY := ggm
CMD := ./cmd/ggm
PREFIX ?= $(HOME)/.local
BINDIR ?= $(PREFIX)/bin
APPDIR ?= $(PREFIX)/share/applications
UNITDIR ?= $(HOME)/.config/systemd/user
AUTOSTARTDIR ?= $(HOME)/.config/autostart
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo 0.1.0-dev)
COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo none)
DATE ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS := -ldflags "-s -w -X github.com/nicol/ggm/internal/app.Version=$(VERSION) -X github.com/nicol/ggm/internal/app.Commit=$(COMMIT) -X github.com/nicol/ggm/internal/app.Date=$(DATE)"

.PHONY: help dev run build test fmt vet tidy clean install uninstall install-service uninstall-service install-autostart uninstall-autostart

help:
	@echo "Targets:"
	@echo "  make dev             Run in CLI mode (dev)"
	@echo "  make run ARGS=...    Run with arguments (e.g. ARGS='--tray')"
	@echo "  make build           Build release binary to ./bin/$(BINARY)"
	@echo "  make test            Run tests"
	@echo "  make fmt             Format code"
	@echo "  make vet             Vet code"
	@echo "  make install         Install binary for current user (~/.local/bin)"
	@echo "  make install-service Install+enable systemd user service (auto-start on login)"
	@echo "  make install-autostart Install XDG autostart desktop entry (generic desktop auto-start)"
	@echo "  make uninstall       Remove binary + service/autostart files"
	@echo "  make uninstall-service Disable/remove systemd user service"
	@echo "  make uninstall-autostart Remove XDG autostart entry"

dev:
	go run $(CMD)

run:
	go run $(CMD) $(ARGS)

build:
	mkdir -p bin
	go build $(LDFLAGS) -o bin/$(BINARY) $(CMD)
	@echo "Built bin/$(BINARY)"

test:
	go test ./...

fmt:
	gofmt -w $$(find . -name '*.go' -type f)

vet:
	go vet ./...

tidy:
	go mod tidy

clean:
	rm -rf bin

install: build
	install -Dm755 bin/$(BINARY) $(BINDIR)/$(BINARY)
	@echo "Installed $(BINDIR)/$(BINARY)"
	@echo "Make sure $(BINDIR) is in PATH."

install-service: install
	install -Dm644 packaging/systemd/ggm.service $(UNITDIR)/ggm.service
	@mkdir -p $(HOME)/.config/ggm
	@if [ ! -f $(HOME)/.config/ggm/env ]; then install -Dm600 packaging/systemd/ggm.env.example $(HOME)/.config/ggm/env; echo "Created $(HOME)/.config/ggm/env (edit it to set GGM_TOKEN if needed)."; fi
	systemctl --user daemon-reload
	systemctl --user enable --now ggm.service
	@echo "Enabled ggm.service. Check status with: systemctl --user status ggm.service"

uninstall-service:
	-systemctl --user disable --now ggm.service
	rm -f $(UNITDIR)/ggm.service
	-systemctl --user daemon-reload
	@echo "Removed systemd user service (config kept in ~/.config/ggm/env)."

install-autostart: install
	install -Dm644 packaging/autostart/ggm.desktop $(AUTOSTARTDIR)/ggm.desktop
	@echo "Installed autostart entry $(AUTOSTARTDIR)/ggm.desktop"

uninstall-autostart:
	rm -f $(AUTOSTARTDIR)/ggm.desktop
	@echo "Removed autostart entry."

uninstall: uninstall-service uninstall-autostart
	rm -f $(BINDIR)/$(BINARY)
	@echo "Removed $(BINDIR)/$(BINARY)"
