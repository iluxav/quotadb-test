# Simple Makefile for a Go project

# Build the application
all: build test

build:
	@echo "Building..."
	
	
	@go build -o main cmd/api/main.go

# Build for Linux x86_64
build-linux:
	@echo "Building for Linux x86_64..."
	@GOOS=linux GOARCH=amd64 go build -o test cmd/api/main.go

# Build release binaries for all platforms
release:
	@echo "Building release binaries..."
	@mkdir -p dist
	@GOOS=linux GOARCH=amd64 go build -o dist/quotadb-linux-amd64 cmd/api/main.go
	@GOOS=linux GOARCH=arm64 go build -o dist/quotadb-linux-arm64 cmd/api/main.go
	@GOOS=darwin GOARCH=amd64 go build -o dist/quotadb-darwin-amd64 cmd/api/main.go
	@GOOS=darwin GOARCH=arm64 go build -o dist/quotadb-darwin-arm64 cmd/api/main.go
	@echo "Release binaries created in dist/"

# Deploy to remote servers
deploy: build-linux
	@echo "Deploying to servers..."
	@scp test root@64.23.155.53:~
	@scp test root@104.248.21.132:~
	@scp test root@64.227.114.109:~
	@echo "Deploy complete."

# Run the application
run:
	@go run cmd/api/main.go
# Create DB container
docker-run:
	@if docker compose up --build 2>/dev/null; then \
		: ; \
	else \
		echo "Falling back to Docker Compose V1"; \
		docker-compose up --build; \
	fi

# Shutdown DB container
docker-down:
	@if docker compose down 2>/dev/null; then \
		: ; \
	else \
		echo "Falling back to Docker Compose V1"; \
		docker-compose down; \
	fi

# Test the application
test:
	@echo "Testing..."
	@go test ./... -v
# Integrations Tests for the application
itest:
	@echo "Running integration tests..."
	@go test ./internal/database -v

# Clean the binary
clean:
	@echo "Cleaning..."
	@rm -f main

# Live Reload
watch:
	@if command -v air > /dev/null; then \
            air; \
            echo "Watching...";\
        else \
            read -p "Go's 'air' is not installed on your machine. Do you want to install it? [Y/n] " choice; \
            if [ "$$choice" != "n" ] && [ "$$choice" != "N" ]; then \
                go install github.com/air-verse/air@latest; \
                air; \
                echo "Watching...";\
            else \
                echo "You chose not to install air. Exiting..."; \
                exit 1; \
            fi; \
        fi

.PHONY: all build build-linux release deploy run test clean watch docker-run docker-down itest
