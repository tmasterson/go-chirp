.PHONY: fmt-check vet test race fuzz check

fmt-check:
	@test -z "$$(gofmt -l .)" || (echo "gofmt required:"; gofmt -l .; exit 1)

vet:
	go vet ./...

test:
	go test ./...

race:
	go test -race ./...

fuzz:
	go test ./internal/radio -run=^$$ -fuzz=Fuzz -fuzztime=10s

check: fmt-check vet test
