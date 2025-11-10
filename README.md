# AU Lokale Finder 🚪

Find ledige lokaler på Aarhus Universitet og se deres skemaer i realtid.

## 🚀 Quick Start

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

## 🔒 Security Notes

- **Never commit `.env` to git** - it contains sensitive secrets
- The `.env` file is already in `.gitignore`
- Use the `setup.sh` script for easy deployment
- Generate a new token for each environment (dev, staging, production)

## 🛠️ Development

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

## 📁 Project Structure

```
.
├── backend/          # Go API server
├── frontend/         # Next.js frontend
├── .env.example      # Environment variables template
├── .env             # Your secrets (not in git)
├── docker-compose.yml
├── setup.sh         # Easy setup script
└── Makefile
```

## 🌐 Deployment

For production deployment, make sure to:
1. Generate a strong secret token
2. Set up proper environment variables
3. Use HTTPS
4. Configure proper CORS settings

## 👨‍💻 Author

Created by [Mikkel Maae Østergaard](https://mikkelmaae.dev)

⚠️ **Not affiliated with Aarhus Universitet**
