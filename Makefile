BINARY   := go-data-parser
BUILD_DIR := ./bin

.PHONY: all build test bench lint clean run-example

all: build

build:
	@mkdir -p $(BUILD_DIR)
	go build -ldflags="-s -w" -o $(BUILD_DIR)/$(BINARY) ./cmd/parser

test:
	go test ./... -v -race -count=1

bench:
	go test ./internal/parser/... -bench=. -benchmem -benchtime=3s

lint:
	@which golangci-lint > /dev/null || (echo "install golangci-lint first: https://golangci-lint.run/usage/install/" && exit 1)
	golangci-lint run ./...

run-example: build testdata/sample.csv
	$(BUILD_DIR)/$(BINARY) \
		--input  testdata/sample.csv \
		--output testdata/output.json \
		--format csv \
		--workers 4 \
		--bench \
		--verbose

clean:
	rm -rf $(BUILD_DIR) testdata/output.json
