.PHONY: swagger run

SWAG ?= swag
GOCACHE ?= /tmp/go-build

swagger:
	GOCACHE=$(GOCACHE) $(SWAG) init --generalInfo main.go --dir cmd/api,internal/handlers,internal/models,internal/data_access,internal/services,internal/auth --parseInternal --output docs

run:
	GOCACHE=$(GOCACHE) go run ./cmd/api
