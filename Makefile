.PHONY: test-backend

BACKEND_PACKAGES := ./cmd/... ./config/... ./internal/... ./mocks/... ./utils/...

test-backend:
	go test $(BACKEND_PACKAGES)
