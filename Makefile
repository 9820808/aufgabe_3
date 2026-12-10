.PHONY: run test test-race bench fmt vet

run:
	go run .

# S-T1: komplette Test-Suite mit ausführlicher Ausgabe und Coverage
test:
	go test -v -cover ./...

test-race:
	go test -race -short -cover ./...

# S-T3: Performancevergleich norvig vs. 2darray
bench:
	go test -run '^$$' -bench . -benchmem ./internal/domain/

fmt:
	gofmt -w .

vet:
	go vet ./...
