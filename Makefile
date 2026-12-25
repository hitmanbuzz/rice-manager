.PHONY: build

BUILD_DIR=build
BINARY_NAME=rice_manager

build:
	@CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o ${BUILD_DIR}/${BINARY_NAME} .

clean:
	@rm -f ${BUILD_DIR}/${BINARY_NAME}
