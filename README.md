# Go Web Server

A simple yet complete HTTP web server built with Go (Golang).

## Features
- 🚀 Root endpoint serving styled HTML page
- 📡 JSON API endpoint with query parameters
- ❤️ Health check endpoint
- 📝 Request logging middleware
- ⏰ Time-based dynamic responses

## Prerequisites
- Go 1.21 or higher

## Installation
```bash
git clone <repository-url>
cd my-first-server
go mod init my-first-server
```

## Running the Server
```bash
go run main.go
```

## Testing the API
```bash
# Root endpoint
curl http://localhost:8080/

# JSON API
curl http://localhost:8080/api/greet?name=Edwin

# Health check
curl http://localhost:8080/health
```

## Building Executable
```bash
# Build for current platform
go build -o server

# Cross-compile for Linux (from Windows)
GOOS=linux GOARCH=amd64 go build
```

## License
MIT
