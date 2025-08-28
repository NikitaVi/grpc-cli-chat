package main

import (
	"fmt"
	"github.com/NikitaVi/chat-grpc/internal/config"
	"github.com/NikitaVi/chat-grpc/internal/server"
	chat_grpc "github.com/NikitaVi/chat-grpc/pkg/chatV1/chatV1"
	"google.golang.org/grpc"
	"log"
	"net"
)

var conn []*server.Connection

func main() {
	cfg := config.MustLoadConfig()

	log.Printf(cfg.Port)

	grpcServ := grpc.NewServer()

	pool := &server.ServerPool{
		Connections: conn,
	}

	chat_grpc.RegisterChatV1Server(grpcServ, pool)

	lis, err := net.Listen("tcp", fmt.Sprintf(":%s", cfg.Port))
	if err != nil {
		log.Printf("failed to listen: %v", err)
	}

	log.Printf("Server listening on port %s", cfg.Port)
	
	if err = grpcServ.Serve(lis); err != nil {
		log.Printf("failed to serve: %v", err)
	}
}
