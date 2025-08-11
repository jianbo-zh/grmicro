@echo off
@echo off

protoc --proto_path=. -I=./third_party  --go_out=. --go-grpc_out=. parkdata/*.proto