include .env
export

run:
	cd api && go run cmd/server/main.go

.PHONY: run
