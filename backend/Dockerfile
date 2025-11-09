FROM golang:1.23.3

WORKDIR /app

# Copy go mod files first for better caching
COPY go.mod go.sum* ./
RUN go mod download

# Copy the rest of the application
COPY . .

# Build the API binary
RUN go build -o main ./cmd/api/main.go

EXPOSE 8080

CMD ["./main"]