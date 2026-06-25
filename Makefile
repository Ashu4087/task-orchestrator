test:
	go test ./...

run:
	go run cmd/api/main.go

build:
	go build -o bin/task-orchestrator cmd/api/main.go

clean:
	rm -rf bin/
