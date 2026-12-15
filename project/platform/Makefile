PYTHON ?= python

.PHONY: check validate test build backend frontend

check: validate test build frontend

validate:
	$(PYTHON) core-validator/validate.py --root .

test: validate
	$(PYTHON) -m unittest discover -s core-validator -p "test_*.py"

build:
	cd core-backend && go build -o ../bin/ops-platform ./cmd/ops-platform

backend:
	cd core-backend && go run ./cmd/ops-platform -tree .. -web ../core-frontend/dist

frontend:
	cd core-frontend && npm run build
