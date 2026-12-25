BINARY := prw

.PHONY: build run test vet tidy clean

build:
	go build -trimpath -o $(BINARY) .

run:
	go run .

test:
	go test -race ./...

vet:
	go vet ./...

tidy:
	go mod tidy

clean:
	rm -f $(BINARY) $(BINARY).exe
	rm -rf dist/
