# Onboard-Project-v2

## Description

This is a Go-based REST API project built with a clean architecture structure. The project provides endpoints for managing members and other related functionality. It uses PostgreSQL for data persistence and includes structured logging capabilities.

## Installation

```bash
# Clone the repository
git clone https://github.com/namle-aioz/Onboard-Project-v2.git

# Navigate to the project directory
cd Onboard-Project-v2

# Install dependencies
go mod download
go mod tidy

# Build the project
go build -o bin/api ./cmd/api
```

## Usage

```bash
# Run the API server
go run cmd/api/main.go

# Or run the built binary
./bin/api
```

Configure the database connection and other settings in the configuration files before running.

## License

MIT License
