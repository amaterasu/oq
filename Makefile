.PHONY: build install uninstall clean

# Binary name
BINARY_NAME=oq

# Installation directory
INSTALL_DIR=/usr/local/bin

# Build the binary
build:
	go build -o $(BINARY_NAME) .

# Install the binary to local system
install: build
	cp $(BINARY_NAME) $(INSTALL_DIR)/$(BINARY_NAME)
	chmod +x $(INSTALL_DIR)/$(BINARY_NAME)
	@echo "$(BINARY_NAME) installed to $(INSTALL_DIR)"

# Uninstall the binary
uninstall:
	rm -f $(INSTALL_DIR)/$(BINARY_NAME)
	@echo "$(BINARY_NAME) removed from $(INSTALL_DIR)"

# Clean build artifacts
clean:
	rm -f $(BINARY_NAME)
	@echo "Cleaned build artifacts"
