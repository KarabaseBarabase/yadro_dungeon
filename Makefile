.PHONY: build run test test-cover vet fmt clean docker-up docker-down

BINARY := dungeon
CONFIG ?= config.json
EVENTS ?= events

build:
	go build -o $(BINARY) ./cmd/dungeon

run:
	go run ./cmd/dungeon -config $(CONFIG) -events $(EVENTS)

test:
	go test ./...

test-cover:
	go test ./... -cover

vet:
	go vet ./...

fmt:
	gofmt -w .

ifeq ($(OS),Windows_NT)
    RM = del /F /Q
else
    RM = rm -f
endif
clean:
	$(RM) dungeon
# 	rm -f $(BINARY)

up:
	docker compose up --build

down:
	docker compose down
