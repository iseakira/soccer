.PHONY: ingest ingest-all server frontend-dev frontend-build clean

MATCH ?= 8658

ingest:
	go run ./cmd/ingest -match=$(MATCH)

ingest-all:
	go run ./cmd/ingest -all

server:
	go run ./cmd/server

frontend-dev:
	cd frontend && npm run dev

frontend-build:
	cd frontend && npm run build

clean:
	rm -f data/stories/*.json
