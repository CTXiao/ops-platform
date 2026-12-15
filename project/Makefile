PYTHON ?= python

.PHONY: validate test build backend frontend

validate:
	$(PYTHON) platform/validator/validate.py --root .

test: validate
	$(PYTHON) -m unittest discover -s platform/validator -p "test_*.py"

build:
	cd platform/backend && go build -o ../../bin/ops-platform ./cmd/ops-platform

backend:
	cd platform/backend && go run ./cmd/ops-platform -tree ../.. -web ../frontend-shell/dist

frontend:
	cd platform/frontend-shell && npm run build
