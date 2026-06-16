package main

import (
	"context"
	"log"
	"net"
	"user/proto"

	"google.golang.org/grpc"
)

var validatedUsers map[int64]bool

type UsersServer struct {
	proto.UnimplementedUsersServer
}

func newUsersServer() *UsersServer {
	return &UsersServer{}
}

func (server *UsersServer) ValidateUser(ctx context.Context, user *proto.ValidateUserRequest) (*proto.Validation, error) {
	success := validatedUsers[user.UserId]
	log.Printf("Got user with id %d and returned validation %t", user.UserId, success)
	return &proto.Validation{Success: success}, nil
}

func main() {
	validatedUsers = make(map[int64]bool)
	validatedUsers[1] = true
	validatedUsers[2] = true
	validatedUsers[3] = true
	validatedUsers[4] = true
	validatedUsers[5] = true

	listener, err := net.Listen("tcp", ":6969")
	if err != nil {
		log.Fatalln(err)
	}

	grpcServer := grpc.NewServer()
	proto.RegisterUsersServer(grpcServer, newUsersServer())
	grpcServer.Serve(listener)
}
