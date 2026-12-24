.PHONY: fmt-check vet test race fuzz coverage-check gtk-check check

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

coverage-check:
	go test ./internal/compat -run 'Test(PilotFixtureManifest|M2CoverageMatrixIsComplete)'

gtk-check:
	go test -tags gtk ./internal/ui ./cmd/chirp

check: fmt-check vet test
