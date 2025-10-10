install-tools:
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

proto:
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		pkg/proto/gophkeeper.proto

build: proto
	go build -o bin/server cmd/server/main.go
	go build -ldflags "-X main.buildVersion=v1.0.0 -X 'main.buildDate=$$(date)'" -o bin/client cmd/client/main.go

build-all: proto
	GOOS=linux GOARCH=amd64 go build -ldflags "-X main.buildVersion=v1.0.0 -X 'main.buildDate=$$(date)'" -o bin/client-linux-amd64 cmd/client/main.go
	GOOS=darwin GOARCH=amd64 go build -ldflags "-X main.buildVersion=v1.0.0 -X 'main.buildDate=$$(date)'" -o bin/client-darwin-amd64 cmd/client/main.go
	GOOS=darwin GOARCH=arm64 go build -ldflags "-X main.buildVersion=v1.0.0 -X 'main.buildDate=$$(date)'" -o bin/client-darwin-arm64 cmd/client/main.go
	GOOS=windows GOARCH=amd64 go build -ldflags "-X main.buildVersion=v1.0.0 -X 'main.buildDate=$$(date)'" -o bin/client-windows-amd64.exe cmd/client/main.go
	GOOS=linux GOARCH=amd64 go build -o bin/server-linux-amd64 cmd/server/main.go
	GOOS=darwin GOARCH=amd64 go build -o bin/server-darwin-amd64 cmd/server/main.go
	GOOS=darwin GOARCH=arm64 go build -o bin/server-darwin-arm64 cmd/server/main.go

server:
	go run cmd/server/main.go

client:
	go run cmd/client/main.go

test:
	go test -v -race -coverprofile=coverage.out -covermode=atomic ./...

test-coverage:
	go test -v -race -coverprofile=coverage.out -covermode=atomic ./...
	go tool cover -html=coverage.out -o coverage.html
	go tool cover -func=coverage.out

migrate-up:
	psql -h localhost -U postgres -d gophkeeper -f migrations/001_initial_schema.sql

migrate-down:
	psql -h localhost -U postgres -d gophkeeper -f migrations/002_down.sql

clean:
	rm -rf bin/
	rm -f coverage.out coverage.html

deps:
	go mod download
	go mod tidy

