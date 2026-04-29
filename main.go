// Package main - entry point for our Go web server
package main

import (
	"encoding/json" // For JSON encoding/decoding
	"fmt"           // For formatted I/O
	"log"           // For logging server errors
	"net/http"      // HTTP client and server implementation
	"strings"       // String manipulation
	"time"          // Time utilities for logging
)

// GreetingResponse represents the JSON structure we'll return
// Struct tags (backticks) tell Go how to marshal to JSON
type GreetingResponse struct {
	Message   string `json:"message"`
	Timestamp string `json:"timestamp"`
	Success   bool   `json:"success"`
}

// RequestLoggingMiddleware is a function that wraps handlers to log requests
// This demonstrates Go's higher-order function pattern
func RequestLoggingMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Log each incoming request
		log.Printf("[%s] %s %s - %s", 
			time.Now().Format("2006-01-02 15:04:05"), 
			r.Method, 
			r.URL.Path, 
			r.RemoteAddr,
		)
		// Call the actual handler
		next(w, r)
	}
}

// homeHandler - serves the main webpage
// http.ResponseWriter writes the response
// http.Request contains the request details
func homeHandler(w http.ResponseWriter, r *http.Request) {
	// Only handle root path
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	// Set response headers (content type)
	w.Header().Set("Content-Type", "text/html")

	// HTML response with styling
	htmlResponse := `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Go Web Server</title>
    <style>
        body {
            font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif;
            max-width: 800px;
            margin: 50px auto;
            padding: 20px;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            color: white;
        }
        .container {
            background: rgba(255,255,255,0.1);
            border-radius: 20px;
            padding: 30px;
            backdrop-filter: blur(10px);
        }
        h1 {
            color: #fff;
        }
        code {
            background: rgba(0,0,0,0.3);
            padding: 2px 8px;
            border-radius: 5px;
            font-family: monospace;
        }
        .endpoint {
            background: rgba(0,0,0,0.2);
            padding: 10px;
            margin: 10px 0;
            border-radius: 8px;
        }
    </style>
</head>
<body>
    <div class="container">
        <h1>Welcome to the Go Web Server!</h1>
        <p>Your Go web server is running successfully!</p>
        
        <h2>Available Endpoints:</h2>
        <div class="endpoint">
            <strong>GET /</strong> - This HTML page 
        </div>
        <div class="endpoint">
            <strong>GET /api/greet?name=YourName</strong> - Returns a JSON greeting 
        </div>
        <div class="endpoint">
            <strong>GET /api/joke</strong> - Returns a random programming joke 
        </div>
        <div class="endpoint">
            <strong>GET /health</strong> - Health check endpoint 
        </div>
        
        <h2>Try the APIs:</h2>
        <p>Greeting: <code>/api/greet?name=Edwin</code></p>
        <p>Joke API: <code>/api/joke</code></p>
        
        <h2>Server Information:</h2>
        <p>Go Version: 1.21+<br>
        Server Time: ` + time.Now().Format("2006-01-02 15:04:05") + `</p>
    </div>
</body>
</html>`

	fmt.Fprintf(w, htmlResponse)
}

// greetHandler - JSON API endpoint that greets the user by name
func greetHandler(w http.ResponseWriter, r *http.Request) {
	// Only accept GET requests
	if r.Method != http.MethodGet {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusMethodNotAllowed)
		errorResponse := GreetingResponse{
			Message:   "Method not allowed. Use GET.",
			Timestamp: time.Now().Format(time.RFC3339),
			Success:   false,
		}
		json.NewEncoder(w).Encode(errorResponse)
		return
	}

	// Get query parameters
	name := r.URL.Query().Get("name")
	
	// If name is empty, try to get from path
	if name == "" {
		name = "Guest"
	}

	// Clean up name (remove any whitespace)
	name = strings.TrimSpace(name)

	// Determine greeting based on time of day
	hour := time.Now().Hour()
	var greeting string
	if hour < 12 {
		greeting = "Good morning,"
	} else if hour < 18 {
		greeting = "Good afternoon,"
	} else {
		greeting = "Good evening,"
	}

	// Create response
	response := GreetingResponse{
		Message:   fmt.Sprintf("%s %s! Welcome to your Go web server!", greeting, capitalize(name)),
		Timestamp: time.Now().Format(time.RFC3339),
		Success:   true,
	}

	// Set response header to JSON
	w.Header().Set("Content-Type", "application/json")

	// Encode and send response
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Error encoding JSON: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

// healthHandler - simple health check endpoint
func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	response := map[string]interface{}{
		"status":  "healthy",
		"time":    time.Now().Format(time.RFC3339),
		"service": "my-first-server",
	}
	json.NewEncoder(w).Encode(response)
}

// jokeHandler - themed software engineering joke API endpoint
func jokeHandler(w http.ResponseWriter, r *http.Request) {
	// Only accept GET requests
	if r.Method != http.MethodGet {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusMethodNotAllowed)
		errorResponse := map[string]interface{}{
			"message":   "Method not allowed. Use GET.",
			"timestamp": time.Now().Format(time.RFC3339),
			"success":   false,
		}
		json.NewEncoder(w).Encode(errorResponse)
		return
	}

	// Collection of software engineering jokes
	jokes := []string{
		"Why do programmers prefer dark mode? Because light attracts bugs!",
		"Why do Java developers wear glasses? Because they don't C#!",
		"How many programmers does it take to change a light bulb? None, that's a hardware problem!",
		"Why do programmers always mix up Christmas and Halloween? Because Oct 31 equals Dec 25!",
		"What's the object-oriented way to become wealthy? Inheritance!",
		"Why do programmers hate nature? It has too many bugs!",
		"What do you call a programmer from Finland? Nerdic!",
		"Why did the programmer quit his job? He didn't get arrays!",
		"What's a programmer's favorite hangout? The Foo Bar!",
		"Why do programmers prefer iOS development? Because they hate Windows!",
	}

	// Select a random joke
	randomIndex := time.Now().UnixNano() % int64(len(jokes))
	selectedJoke := jokes[randomIndex]

	// Create response
	response := map[string]interface{}{
		"joke":      selectedJoke,
		"timestamp": time.Now().Format(time.RFC3339),
		"success":   true,
		"category":  "software-engineering",
		"joke_id":   randomIndex + 1,
	}

	// Set response header to JSON
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// Helper function to capitalize names
func capitalize(s string) string {
	if len(s) == 0 {
		return s
	}
	return strings.ToUpper(s[:1]) + strings.ToLower(s[1:])
}

func main() {
	// Register route handlers with logging middleware
	http.HandleFunc("/", RequestLoggingMiddleware(homeHandler))
	http.HandleFunc("/api/greet", RequestLoggingMiddleware(greetHandler))
	http.HandleFunc("/health", RequestLoggingMiddleware(healthHandler))
	http.HandleFunc("/api/joke", RequestLoggingMiddleware(jokeHandler))

	// Server configuration
	serverAddr := ":8080"

	// Print startup information
	fmt.Println("========================================")
	fmt.Println("Go Web Server Starting...")
	fmt.Println("========================================")
	fmt.Printf("Server listening on: http://localhost%s\n", serverAddr)
	fmt.Println("Available endpoints:")
	fmt.Println(" - http://localhost:8080/")
	fmt.Println(" - http://localhost:8080/api/greet?name=YourName")
	fmt.Println(" - http://localhost:8080/api/joke")
	fmt.Println(" - http://localhost:8080/health")
	fmt.Println("========================================")
	fmt.Println("Press Ctrl+C to stop the server")

	// Start the server
	err := http.ListenAndServe(serverAddr, nil)
	if err != nil {
		log.Fatal("Server failed to start:", err)
	}
}
