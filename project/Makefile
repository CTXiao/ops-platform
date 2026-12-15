PYTHON ?= python

.PHONY: validate test backend frontend

validate:
	$(PYTHON) platform/docs/validator/validate.py --root .

test: validate
	$(PYTHON) -m unittest discover -s platform/docs/validator -p "test_*.py"

backend:
	cd platform/backend && go run ./cmd/ops-platform -tree ../../tree -web ../frontend-shell/dist

frontend:
	cd platform/frontend-shell && npm run build
