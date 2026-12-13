.PHONY: build test fmt lint doc clean negative-tests

build:
	mkdir -p bin
	cd bootstrap && go build -o ../bin/veyra ./cmd/veyra

test: build
	cd bootstrap && go test -v ./...
	./bin/veyra test
	./scripts/run_negative_tests.sh

fmt: build
	./bin/veyra fmt --check src std compiler examples tests/integration tests/std tests/self_hosting

lint: build
	./bin/veyra lint src std compiler examples tests/integration tests/std tests/self_hosting

doc: build
	./bin/veyra doc std -o docs/api

clean:
	rm -rf bin build .veyra-cache
