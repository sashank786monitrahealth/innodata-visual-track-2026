.PHONY: check run mock samples
check:
	test -z "$$(gofmt -l .)"
	go vet ./...
	go test ./...
run:
	go run ./cmd/server
mock:
	go run ./cmd/factory eval -mode mock -seed 42 -pairs 5 -out out/mock
samples:
	rm -rf samples/seed42
	go run ./cmd/factory eval -mode mock -seed 42 -pairs 1 -out samples/seed42
