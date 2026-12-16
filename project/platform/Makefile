PYTHON ?= python

.PHONY: check validate test index build backend frontend

check: validate test build frontend

validate:
	$(PYTHON) tooling/validator/validate.py --root .

index:
	$(PYTHON) tooling/check/consistency.py --write

test: validate
	$(PYTHON) tooling/check/consistency.py
	$(PYTHON) -m unittest discover -s tooling/validator -p "test_*.py"

build:
	cd core && go build -o ../bin/ops-platform ./cmd/ops-platform

backend:
	cd core && go run ./cmd/ops-platform -tree .. -web shell/dist -db ../data/ops-platform.db -schema store/schema/001_init.sql

frontend:
	cd core/shell && npm run build
