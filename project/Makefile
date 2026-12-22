PYTHON ?= python
DIST ?= dist
ARCH ?= amd64

ifeq ($(OS),Windows_NT)
BIN := ops-platform.exe
# cmd.exe needs "set VAR=value&&" chaining; POSIX make uses inline env.
LINUX_ENV := cmd /C "set CGO_ENABLED=0&& set GOOS=linux&& set GOARCH=$(ARCH)&&
LINUX_ENV_SUFFIX := "
else
BIN := ops-platform
LINUX_ENV := CGO_ENABLED=0 GOOS=linux GOARCH=$(ARCH)
LINUX_ENV_SUFFIX :=
endif

.PHONY: index status gate build build-linux build-plan dist-plan product product-linux backend frontend

index:
	$(PYTHON) core/internal/build/check/consistency.py --write

status:
	$(PYTHON) core/internal/build/check/status.py

gate:
	$(PYTHON) core/internal/build/check/gate.py

build:
	go build -o $(DIST)/$(BIN) ./core

# Static Linux binary: CGO disabled so the target needs no libc and no toolchain.
build-linux:
	$(LINUX_ENV) go build -trimpath -ldflags "-s -w" -o $(DIST)/ops-platform ./core$(LINUX_ENV_SUFFIX)

build-plan:
	go run ./core build -tree . -out $(DIST)/start.json -platform 1.0.0

# Rebuild the start manifest inside an already packaged tree.
dist-plan:
	cd $(DIST) && ./$(BIN) build -tree . -out start.json -platform 1.0.0 -packaged

product: frontend
	$(PYTHON) core/internal/build/check/package.py
	$(MAKE) build build-plan

# Single-directory product for a Linux target: build it on Windows or CI, then copy.
product-linux: frontend
	$(PYTHON) core/internal/build/check/package.py
	$(MAKE) build-linux build-plan

backend:
	go run ./core serve -tree . -web core/frontend/dist -db data/ops-platform.db -schema core/internal/store/schema/001_init.sql

frontend:
	cd core/frontend && npm run build
