# AU Room Timetable App

Find available rooms at Aarhus University and view their schedules in real-time.

## Quick Start

### Prerequisites
- Docker & Docker Compose
- OpenSSL (for generating secrets)

### Setup

1. **Clone the repository**
   ```bash
   git clone <your-repo-url>
   cd au-timetable-app
   ```

2. **Generate secrets and create .env file**
   ```bash
   make setup
   ```

3. **Start the application**
   ```bash
   make run
   ```

4. **Access the application**
   - Frontend: http://localhost:5080
   - Backend API: http://localhost:8080

### Other Commands

```bash
make stop        # Stop all containers
make logs        # View container logs
make http        # Run backend locally (without Docker)
make test        # Run tests
```

## Development

### Run backend locally
```bash
make http
```

### Run backend in development mode
```bash
make http-dev
```

### Run tests
```bash
make test
```

### Build production binaries
```bash
make build
```

## Project Structure

```
.
├── backend/          # Go API server
├── frontend/         # Next.js frontend
├── .env.example      # Environment variables template
├── docker-compose.yml
└── Makefile
```

## Author

Created by [Mikkel Maae Østergaard](https://mikkelmaae.dev)

**Not affiliated with Aarhus Universitet**
