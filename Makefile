build:
	@go build -o bin/


run: build
	@./bin/bank-management-apis-in-go


test:
	@go test -v ./...
