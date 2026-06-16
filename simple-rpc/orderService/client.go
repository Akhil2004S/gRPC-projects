package main

import (
	"context"
	"log"
	"order/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	var opts []grpc.DialOption
	opts = append(opts, grpc.WithTransportCredentials(insecure.NewCredentials()))
	conn, err := grpc.NewClient(":6969", opts...)
	if err != nil {
		log.Fatalln(err)
	}

	user := &proto.ValidateUserRequest{
		UserId: 10,
	}

	client := proto.NewUsersClient(conn)
	validUser, err := client.ValidateUser(context.Background(), user)
	if err != nil {
		log.Fatalln(err)
	}
	if validUser.Success {
		log.Println("Valid user with ID:", user.UserId)
	} else {
		log.Println("Inavalid user. ID:", user.UserId)
	}
}
