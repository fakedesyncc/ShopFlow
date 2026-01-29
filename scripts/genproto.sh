#!/bin/sh
# generate grpc code from proto, xd
set -e
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"
mkdir -p api/gen
protoc -I api/proto \
  --go_out=. --go_opt=module=shopflow.local/backend \
  --go-grpc_out=. --go-grpc_opt=module=shopflow.local/backend \
  api/proto/orders.proto api/proto/products.proto
