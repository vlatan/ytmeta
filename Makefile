CLI_BINARY=ytmeta
APP_BINARY=ytmeta-web
BUILD_FLAGS = CGO_ENABLED=0 GOOS=linux GOARCH=amd64

.PHONY: build
build:
	@echo "building all binaries..."
	@${BUILD_FLAGS} go build -o ./bin/${CLI_BINARY} ./cmd/${CLI_BINARY}
	@${BUILD_FLAGS} go build -o ./bin/${APP_BINARY} ./cmd/${APP_BINARY}

.PHONY: build-app
build-app:
	@echo "building app..."
	@${BUILD_FLAGS} go build -o ./bin/${APP_BINARY} ./cmd/${APP_BINARY}

.PHONY: build-cli
build-cli:
	@echo "building cli..."
	@${BUILD_FLAGS} go build -o ./bin/${CLI_BINARY} ./cmd/${CLI_BINARY}

.PHONY: run-app 
run-app: build-app
	@./bin/${APP_BINARY}

.PHONY: clean 
clean:
	@echo "cleaning all binaries..."
	@go clean
	@rm -f ./bin/*
	
