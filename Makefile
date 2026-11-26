ifneq (,$(wildcard ./.env))
    include .env
    export
endif

BINARY_NAME=clerckbot

.PHONY: build run prepare fmt tidy vet 

prepare: fmt tidy vet

fmt:
	go fmt ./...

tidy:
	go mod tidy

vet:
	go vet ./...

build_tg: prepare
	mkdir -p bin
	go build -o bin/$(BINARY_NAME) ./cmd/tg

run_tg: build_tg
	./bin/$(BINARY_NAME)

