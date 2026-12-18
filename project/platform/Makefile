PYTHON ?= python

.PHONY: check quick validate test status index build backend frontend package

check: validate test build frontend

quick:
	powershell -NoProfile -File tooling/check/check.ps1 -Quick

validate:
	$(PYTHON) tooling/validator/validate.py --root .

index:
	$(PYTHON) tooling/check/consistency.py --write

test: validate
	$(PYTHON) tooling/check/consistency.py
	$(PYTHON) -m unittest discover -s tooling/validator -p "test_*.py"

status:
	$(PYTHON) tooling/check/status.py

build:
	cd core && go build -o ../bin/ops-platform ./cmd/ops-platform

backend:
	cd core && go run ./cmd/ops-platform -tree .. -web shell/dist -db ../data/ops-platform.db -schema store/schema/001_init.sql

frontend:
	cd core/shell && npm run build

package: build frontend
	./tooling/deploy/package.sh
