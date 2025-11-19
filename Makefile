
.PHONY: all build clean install uninstall test help

BINARY_NAME=grut
INSTALL_PATH=/usr/local/bin
GO=go
GOFLAGS=-ldflags="-s -w"

all: build

# Build the binary
build:
	@echo "Building $(BINARY_NAME)..."
	$(GO) build $(GOFLAGS) -o $(BINARY_NAME) main.go
	@echo "Build complete: $(BINARY_NAME)"

# Clean build artifacts
clean:
	@echo "Cleaning..."
	@rm -f $(BINARY_NAME)
	@rm -f test_output.txt
	@echo "Clean complete"

# Install the binary to system path
install: build
	@echo "Installing $(BINARY_NAME) to $(INSTALL_PATH)..."
	@sudo cp $(BINARY_NAME) $(INSTALL_PATH)/$(BINARY_NAME)
	@sudo chmod +x $(INSTALL_PATH)/$(BINARY_NAME)
	@echo "Installation complete"

# Uninstall the binary from system path
uninstall:
	@echo "Uninstalling $(BINARY_NAME) from $(INSTALL_PATH)..."
	@sudo rm -f $(INSTALL_PATH)/$(BINARY_NAME)
	@echo "Uninstall complete"

# Run basic tests
test: build
	@echo "Running tests..."
	@echo "Creating test file..."
	@printf "line 1\nSTART HERE\nline 2\nline 3\nEND HERE\nline 4\n" > test_input.txt
	@echo "\nTest 1: Extract chunk to stdout"
	@./$(BINARY_NAME) -f test_input.txt -s "START" -e "END"
	@echo "\nTest 2: Extract chunk to file"
	@./$(BINARY_NAME) -f test_input.txt -s "START" -e "END" -o test_output.txt
	@cat test_output.txt
	@echo "\nTest 3: Case insensitive matching"
	@./$(BINARY_NAME) -f test_input.txt -s "start" -e "end" -i
	@echo "\nTest 4: Regex pattern matching"
	@./$(BINARY_NAME) -f test_input.txt -s "START.*" -e "END.*" -P
	@echo "\nTest 5: Read from stdin"
	@cat test_input.txt | ./$(BINARY_NAME) -s "START" -e "END"
	@rm -f test_input.txt test_output.txt
	@echo "\nTests complete"

# Show help
help:
	@echo "Makefile for $(BINARY_NAME)"
	@echo ""
	@echo "Usage:"
	@echo "  make build      - Build the binary"
	@echo "  make clean      - Remove build artifacts"
	@echo "  make install    - Install to $(INSTALL_PATH) (requires sudo)"
	@echo "  make uninstall  - Remove from $(INSTALL_PATH) (requires sudo)"
	@echo "  make test       - Run basic tests"
	@echo "  make help       - Show this help message"
