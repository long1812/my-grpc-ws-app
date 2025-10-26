# Makefile

.PHONY: all build run clean proto

all: build

build:
	go build -o my-grpc-ws-app ./cmd/server/main.go

run: build
	./my-grpc-ws-app

clean:
	go clean
	rm -f my-grpc-ws-app

proto:
	C:\Users\thang\Downloads\protoc-33.0-win64\bin\protoc --go_out=. --go-grpc_out=. proto/service.proto