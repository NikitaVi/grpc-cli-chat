package main

import (
	"context"
	"fmt"
	"github.com/NikitaVi/chat-grpc/internal/config"
	chat_grpc "github.com/NikitaVi/chat-grpc/pkg/chatV1/chatV1"
	"github.com/brianvoe/gofakeit/v6"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/timestamppb"
	"log"
	"sync"
)

func main() {
	cfg := config.MustLoadConfig()

	conn, err := grpc.Dial("localhost:"+cfg.Port, grpc.WithInsecure())
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	client := chat_grpc.NewChatV1Client(conn)

	ctx := context.Background()

	wg := sync.WaitGroup{}
	wg.Add(2)

	go func() {
		defer wg.Done()

		userConnect := &chat_grpc.Connect{
			User: &chat_grpc.User{
				Name: gofakeit.Name(),
				Id:   gofakeit.Int64(),
			},
		}

		stream, strErr := client.CreateStream(ctx, userConnect)
		if strErr != nil {
			log.Printf("CreateStream: %s", strErr.Error())
			return
		}

		_, err = client.BroadcastMessage(ctx, &chat_grpc.Message{
			CreatedAt: timestamppb.Now(),
			Text:      gofakeit.BeerAlcohol(),
		})

		if err != nil {
			log.Printf("BroadcastMessage: %s", err.Error())
			return
		}

		for {
			msg, respErr := stream.Recv()
			if respErr != nil {
				log.Printf("recv: %s", respErr.Error())
				break
			}
			fmt.Println(msg.Text)
		}
	}()

	go func() {
		defer wg.Done()

		userConnect := &chat_grpc.Connect{
			User: &chat_grpc.User{
				Name: gofakeit.Name(),
				Id:   gofakeit.Int64(),
			},
		}

		stream, strErr := client.CreateStream(ctx, userConnect)
		if strErr != nil {
			log.Printf("CreateStream: %s", strErr.Error())
			return
		}

		for {
			msg, respErr := stream.Recv()
			if respErr != nil {
				log.Printf("recv: %e", respErr)
				break
			}
			fmt.Println(msg.Text)
		}
	}()
	wg.Wait()
}
