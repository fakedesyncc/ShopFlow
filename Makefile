# shopflow makefile - wow
.PHONY: deps build run test docker-up docker-down k8s-apply helm-install proto lint

# just fetch deps
deps:
	go mod download
	go mod tidy

# build all services
build:
	go build -o bin/gateway ./cmd/gateway
	go build -o bin/orders ./cmd/orders
	go build -o bin/products ./cmd/products
	go build -o bin/notifications ./cmd/notifications
	go build -o bin/search ./cmd/search

# run locally (need postgres, redis, etc)
run-gateway: build
	./bin/gateway
run-orders: build
	./bin/orders
run-products: build
	./bin/products
run-notifications: build
	./bin/notifications
run-search: build
	./bin/search

# tests
test:
	go test -v -race ./...

# coverage
coverage:
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

# proto generate (need protoc, protoc-gen-go, protoc-gen-go-grpc)
proto:
	@command -v protoc >/dev/null || (echo "need protoc"; exit 1)
	./scripts/genproto.sh

# docker compose
docker-up:
	docker compose -f deployments/docker-compose/docker-compose.yaml up -d

docker-down:
	docker compose -f deployments/docker-compose/docker-compose.yaml down

# k8s
k8s-apply:
	kubectl apply -f deployments/kubernetes/

# helm
helm-install:
	helm install shopflow ./deployments/helm/shopflow -n shopflow --create-namespace

lint:
	golangci-lint run ./...
