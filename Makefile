http:
	cd backend && go run ./cmd/api/main.go
http-dev:
	cd backend && DEVELOPMENT=true go run ./cmd/api/main.go
decode:
	cd backend && go run ./cmd/decode/main.go
decode-dev:
	cd backend && DEVELOPMENT=true go run ./cmd/decode/main.go
test:
	cd backend && go test ./...
test-dev:
	cd backend && DEVELOPMENT=true go test ./...
build:
	cd backend && go build -o ../bin/api ./cmd/api/main.go
build-decode:
	cd backend && go build -o ../bin/decode ./cmd/decode/main.go
clean:
	rm -rf bin/
run:
	docker compose up --build -d
run-dev:
	DEVELOPMENT=true docker compose up --build
.PHONY: http http-dev decode decode-dev test test-dev build build-decode clean run run-dev
