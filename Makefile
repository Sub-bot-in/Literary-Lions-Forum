# note: please do not run `make` with -j argument, since we 
# need to execute migration job before running the forum app
.PHONY: all migrate seed run vet

all: migrate run

migrate:
	go run ./cmd/migrate up

seed:
	go run ./cmd/migrate seed

run:
	go run ./cmd/forum

vet:
	go vet ./...
	golangci-lint-v2 run
