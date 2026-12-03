.PHONY: check run mock samples mutation docker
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
mutation:
	python3 scripts/mutation_test.py
docker:
	docker build -t upbeat-bench .
	docker run --rm -p 8080:8080 upbeat-bench
