.PHONY: build run test vet clean install

BINARY_NAME=djinn
BUILD_DIR=./cmd/djinn
INSTALL_DIR=$(HOME)/go/bin

build:
	go build -o $(BINARY_NAME) $(BUILD_DIR)

run: build
	./$(BINARY_NAME)

test:
	go test ./...

vet:
	go vet ./...

clean:
	rm -f $(BINARY_NAME)

install: build
	mkdir -p $(INSTALL_DIR)
	cp $(BINARY_NAME) $(INSTALL_DIR)/$(BINARY_NAME)
	@echo "Installed to $(INSTALL_DIR)/$(BINARY_NAME)"

fmt:
	gofmt -s -w .

check: vet fmt
	@echo "All checks passed."
