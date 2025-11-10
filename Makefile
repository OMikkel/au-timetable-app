http:
	cd backend && go run ./cmd/api/main.go
http-dev:
	cd backend && DEVELOPMENT=true && AUTH_TOKEN=development-token go run ./cmd/api/main.go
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
setup:
	@echo "🔐 Generating secure authentication token..."
	@if [ -f .env ]; then \
		echo "⚠️  .env file already exists!"; \
		read -p "Overwrite? (y/N): " answer; \
		if [ "$$answer" != "y" ] && [ "$$answer" != "Y" ]; then \
			echo "Setup cancelled."; \
			exit 1; \
		fi; \
	fi
	@TOKEN=$$(openssl rand -hex 32); \
	echo "# AU Room Schedule Finder - Environment Configuration" > .env; \
	echo "" >> .env; \
	echo "# Authentication" >> .env; \
	echo "AUTH_TOKEN=$$TOKEN" >> .env; \
	echo "" >> .env; \
	echo "# Optional: Backend configuration" >> .env; \
	echo "# DEVELOPMENT=true" >> .env; \
	echo "# LOG_LEVEL=info" >> .env
	@echo "✅ .env file created successfully!"
	@echo "🚀 Run 'make run' to start the application"
run:
	docker compose up --build -d
run-dev:
	DEVELOPMENT=true docker compose up --build
stop:
	docker compose down
logs:
	docker compose logs -f
.PHONY: http http-dev decode decode-dev test test-dev build build-decode clean setup run run-dev stop logs
