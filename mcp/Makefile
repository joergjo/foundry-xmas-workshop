IMAGE_NAME ?= joergjo/santa-mcp
IMAGE_TAG ?= $(shell git rev-parse --short HEAD)

.PHONY: build test fmt vet release deploy clean

build:
	go build .

test:
	go test -shuffle=on -race ./...

fmt:
	go fmt ./...

vet:
	go vet ./...

release:
	docker buildx build --platform linux/amd64 -t $(IMAGE_NAME):$(IMAGE_TAG) -t $(IMAGE_NAME):latest --push .

deploy:
	bash deploy.sh

clean:
	rm -f mcp santa-mcp
