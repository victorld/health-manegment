.PHONY: run build test vet tidy smoke

run:
	go run ./cmd/server

build:
	go build -o bin/health-server ./cmd/server

test:
	go test ./... -count=1

vet:
	go vet ./...

tidy:
	go mod tidy

smoke:
	bash scripts/smoke.sh
