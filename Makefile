.PHONY: all run repl verify build clean help

# Default target
all: run

# Run the web server (Frontend + Backend)
# The server serves the HTML/JS frontend at http://localhost:8080
run:
	@echo "Starting GodDB Server..."
	@echo "Open http://localhost:8080 in your browser"
	go run cmd/godb-server/main.go

# Run the Interactive REPL
repl:
	@echo "Starting GoDB REPL..."
	go run cmd/godb-repl/main.go

# Run the verification/test script
verify:
	@echo "Running verification suite..."
	go run verify_run.go

# Build binaries into /bin
build:
	mkdir -p bin
	go build -o bin/godb-server cmd/godb-server/main.go
	go build -o bin/godb-repl cmd/godb-repl/main.go
	@echo "Build successful. Binaries in ./bin/"

# Clean build artifacts
clean:
	rm -rf bin
	@echo "Cleaned."

# Help
help:
	@echo "Available commands:"
	@echo "  make run      - Start the Web Server and Frontend (Default)"
	@echo "  make repl     - Start the Interactive CLI REPL"
	@echo "  make verify   - Run the automated verification script"
	@echo "  make build    - Compile binaries to ./bin"
	@echo "  make clean    - Remove build artifacts"
