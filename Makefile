.PHONY: build install clean test run

BINARY_NAME=nightscout-ops
INSTALL_PATH=/usr/local/bin

build:
	go build -o $(BINARY_NAME) .

install: build
	sudo cp $(BINARY_NAME) $(INSTALL_PATH)/$(BINARY_NAME)
	sudo chmod +x $(INSTALL_PATH)/$(BINARY_NAME)

clean:
	go clean
	rm -f $(BINARY_NAME)

test:
	go test -v ./...

run:
	go run main.go

run-json:
	go run main.go --json

fmt:
	go fmt ./...

run-example:
	@echo "Make sure to set NIGHTSCOUT_URL first:"
	@echo "export NIGHTSCOUT_URL=https://your-nightscout.herokuapp.com"
	@echo "Then run: make run"
