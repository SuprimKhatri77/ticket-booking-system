include .env
export

run:
	cd api && go run ./cmd/server

dev:
	cd api && air

.PHONY: run dev
