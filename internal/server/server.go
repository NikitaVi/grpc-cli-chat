package server

import (
	"context"
	"fmt"
	chat_grpc "github.com/NikitaVi/chat-grpc/pkg/chatV1/chatV1"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
	"log"
	"sync"
)

type Connection struct {
	id     int64
	stream chat_grpc.ChatV1_CreateStreamServer
	active bool
	err    chan error
}

type ServerPool struct {
	chat_grpc.UnimplementedChatV1Server
	Connections []*Connection
}

func (p *ServerPool) CreateStream(connect *chat_grpc.Connect, stream chat_grpc.ChatV1_CreateStreamServer) error {
	ctx := context.Background()

	conn := &Connection{
		stream: stream,
		id:     connect.User.GetId(),
		active: true,
		err:    make(chan error),
	}

	p.Connections = append(p.Connections, conn)

	newUserMsg := &chat_grpc.Message{
		Text:      "New user has been connected:" + connect.User.GetName(),
		CreatedAt: timestamppb.Now(),
	}

	_, err := p.BroadcastMessage(ctx, newUserMsg)
	if err != nil {
		fmt.Printf("%e", err)
		return err
	}

	return <-conn.err
}

func (p *ServerPool) BroadcastMessage(ctx context.Context, mesg *chat_grpc.Message) (*emptypb.Empty, error) {
	wg := sync.WaitGroup{}
	log.Printf("New message %s", mesg.GetText())

	for _, conn := range p.Connections {
		wg.Add(1)

		go func(conn *Connection, mesg *chat_grpc.Message) {
			defer wg.Done()

			if conn.active {
				err := conn.stream.Send(mesg)
				fmt.Printf("Sending message to connection %d\n", conn.id)

				if err != nil {
					conn.active = false
					conn.err <- err
					log.Printf("Error sending message to connection %d\n", conn.id)
					return
				}
			} else {
				fmt.Printf("Message: %s didn't send to connection %d\n", mesg.GetText(), conn.id)
			}

		}(conn, mesg)
	}

	wg.Wait()

	return &emptypb.Empty{}, nil
}
