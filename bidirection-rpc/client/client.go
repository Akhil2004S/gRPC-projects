package main

import (
	"client/proto"
	"context"
	"io"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func main() {
	var opts []grpc.DialOption

	opts = append(opts, grpc.WithTransportCredentials(insecure.NewCredentials()))

	conn, err := grpc.NewClient(":6969", opts...)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()
	client := proto.NewLogStreamClient(conn)

	stream, err := client.StreamLog(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	go func() {
		for {
			receivedLog, err := stream.Recv()
			if err == io.EOF {
				return
			}
			if err != nil {
				log.Fatal(err)
			}
			log.Println("Received:", receivedLog)
		}

	}()

	go func() {
		for {
			time.Sleep(500 * time.Millisecond)
			logData := proto.Log{
				Sender:    "Client",
				Timestamp: timestamppb.Now(),
				Data:      "Client message",
			}
			err := stream.Send(&logData)
			if err == io.EOF {
				return
			}
			if err != nil {
				log.Fatal(err)
			}
		}
	}()
	log.Println(stream)
	select {}
}
