http:
	go run ./cmd/api/main.go
http-dev:
	DEVELOPMENT=true go run ./cmd/api/main.go
decode:
	go run ./cmd/decode/main.go
decode-dev:
	DEVELOPMENT=true go run ./cmd/decode/main.go
test:
	go test -v
test-dev:
	DEVELOPMENT=true go test -v