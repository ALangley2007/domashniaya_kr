.PHONY: build run test check clean

build:
	mkdir -p bin
	go build -o bin/config26 ./src

run:
	go run ./src

test:
	go test ./...

check:
	go vet ./...
	go test -race ./...

clean:
	rm -rf bin
