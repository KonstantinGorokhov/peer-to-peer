#!/bin/bash

set -e

cd "$(dirname "$0")/.." || exit

mkdir -p ./internal/pb/swagger

# Генерация gRPC кода
# Генерация gRPC кода
protoc -I ./api \
  --go_out=./internal/pb \
  --go_opt=paths=source_relative \
  --go-grpc_out=./internal/pb \
  --go-grpc_opt=paths=source_relative \
  ./api/p2p_api/p2p.proto \
  ./api/models/offer_model.proto

# Генерация gRPC-Gateway
protoc -I ./api \
  --grpc-gateway_out=./internal/pb \
  --grpc-gateway_opt paths=source_relative \
  ./api/p2p_api/p2p.proto

# Генерация OpenAPI
protoc -I ./api \
  --openapiv2_out=./internal/pb/swagger \
  ./api/p2p_api/p2p.proto