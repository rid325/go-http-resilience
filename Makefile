.PHONY: test vet

test:
	go test -race -v ./...

vet:
	go vet ./...
