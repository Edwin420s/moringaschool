# Go Web Server

A simple yet complete HTTP web server built with Go (Golang).

## Features
- Root endpoint serving styled HTML page
- JSON greeting API endpoint with query parameters
- Themed software engineering joke API endpoint
- Health check endpoint
- Request logging middleware
- Time-based dynamic responses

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
# Root endpoint (HTML page)
curl http://localhost:8080/

# JSON greeting API
curl http://localhost:8080/api/greet?name=Edwin

# Themed joke API
curl http://localhost:8080/api/joke

# Health check
curl http://localhost:8080/health
```

## Expected Server Output
```
========================================
Go Web Server Starting...
========================================
Server listening on: http://localhost:8080
Available endpoints:
 - http://localhost:8080/
 - http://localhost:8080/api/greet?name=YourName
 - http://localhost:8080/api/joke
 - http://localhost:8080/health
========================================
Press Ctrl+C to stop the server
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
