run:
	go run cmd/api/main.go

proto:
	protoc --go_out=. --go-grpc_out=. protos/click.proto
	protoc --go_out=. --go-grpc_out=. protos/payment.proto

tidy:
	go mod tidy