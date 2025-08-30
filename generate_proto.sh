#!/bin/bash

echo "Generating Go code from protobuf definitions..."

# API Gateway
protoc --go_out=./api-gateway --go_opt=paths=source_relative \
    --go-grpc_out=./api-gateway --go-grpc_opt=paths=source_relative \
    api-gateway/proto/*.proto

# Product Service
protoc --go_out=./product-service --go_opt=paths=source_relative \
    --go-grpc_out=./product-service --go-grpc_opt=paths=source_relative \
    shared/proto/product.proto

# Order Service
protoc --go_out=./order-service --go_opt=paths=source_relative \
    --go-grpc_out=./order-service --go-grpc_opt=paths=source_relative \
    shared/proto/order.proto

# User Service
protoc --go_out=./user-service --go_opt=paths=source_relative \
    --go-grpc_out=./user-service --go-grpc_opt=paths=source_relative \
    shared/proto/user.proto

echo "Proto code generation completed!"