# ShopFlow

Event-driven e-commerce backend.

## Stack

**Backend:** Go (Gin, Echo, Chi, Gorilla Mux), REST, gRPC, GraphQL  
**Data:** PostgreSQL, Redis, MongoDB, Elasticsearch  
**Messaging:** Apache Kafka, RabbitMQ  
**Infra:** Docker, Docker Compose, Kubernetes, Helm, Jenkins CI/CD  
**Observability:** Prometheus, Grafana  
**Testing:** Testify, gomock  

## Services

| Service        | Framework    | Responsibilities                          |
|----------------|-------------|-------------------------------------------|
| **gateway**    | Chi         | REST + GraphQL, routing, rate limit       |
| **orders**     | Gin         | gRPC + REST, PostgreSQL, Kafka producer   |
| **products**   | Echo        | gRPC, MongoDB, Redis cache                |
| **notifications** | Gorilla Mux | Kafka consumer, RabbitMQ, email queue     |
| **search**     | net/http    | Elasticsearch, product search             |

## Quick Start

```bash
make deps
make docker-up   # postgres, redis, mongo, kafka, rabbitmq, elasticsearch
make build
make run-gateway # etc
```

Or all-in-one (from project root):

```bash
docker compose -f deployments/docker-compose/docker-compose.yaml up --build
```

Prometheus: `http://localhost:9090`, Grafana: `http://localhost:3000` (admin/admin).

## API

- **Gateway:** `http://localhost:8080` (REST + GraphQL at `/graphql`)
- **Orders gRPC:** `:50051`
- **Products gRPC:** `:50052`
- **Search:** `http://localhost:8084/search?q=...`
- **Metrics:** `http://localhost:8080/metrics` (Prometheus)

## K8s / Helm

```bash
helm install shopflow ./deployments/helm/shopflow -n shopflow --create-namespace
```

## Jenkins

Pipeline: `deployments/jenkins/Jenkinsfile`. Build → test → docker build → push → helm upgrade.

## Proto

```bash
make proto   # requires protoc, protoc-gen-go, protoc-gen-go-grpc
```

---

*Production-style layout for portfolio / interviews.*
