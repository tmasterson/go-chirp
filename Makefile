.PHONY: fmt-check vet test race fuzz profile coverage-check gtk-check check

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
	go test ./internal/driver -run=^$$ -fuzz=Fuzz -fuzztime=10s
	go test ./internal/storage -run=^$$ -fuzz=Fuzz -fuzztime=10s

profile:
	go test ./internal/driver ./internal/storage -run=^$$ -bench=. -benchmem -benchtime=2s

coverage-check:
	go test ./internal/compat -run 'Test(PilotFixtureManifest|M2CoverageMatrixIsComplete)'

gtk-check:
	go test ./internal/ui ./cmd/chirp

check: fmt-check vet test
