LOCAL_BIN:=$(CURDIR)/bin
PROTOC = PATH=$(LOCAL_BIN):$$PATH protoc

install-deps:
	GOBIN=$(LOCAL_BIN) go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.28.1
	GOBIN=$(LOCAL_BIN) go install -mod=mod google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.2

get-deps:
	go get -u google.golang.org/protobuf/cmd/protoc-gen-go
	go get -u google.golang.org/grpc/cmd/protoc-gen-go-grpc

generate:
	mkdir -p pkg/chatV1
	$(PROTOC) -I api api/chatV1/chatV1.proto \
	  --go_out=./pkg/chatV1 --go_opt=paths=source_relative \
	  --go-grpc_out=./pkg/chatV1 --go-grpc_opt=paths=source_relative