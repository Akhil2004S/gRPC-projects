package main

import (
	"io"
	"log"
	"logStream/proto"
	"net"

	"google.golang.org/grpc"
)

type logStreamServer struct {
	proto.UnimplementedLogStreamServer
}

func NewLogStreamServer() *logStreamServer {
	return &logStreamServer{}
}

func (ls *logStreamServer) StreamLog(stream proto.LogStream_StreamLogServer) error {
	for {
		in, err := stream.Recv()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		log.Println(in)
		protoLog := proto.Log{
			Sender:    "server",
			Timestamp: in.Timestamp,
			Data:      "Received a stream",
		}
		err = stream.Send(&protoLog)
		if err != nil {
			return err
		}
	}
}

func main() {
	listener, err := net.Listen("tcp", ":6969")
	if err != nil {
		log.Fatal(err)
	}

	grpcServer := grpc.NewServer()
	proto.RegisterLogStreamServer(grpcServer, NewLogStreamServer())
	grpcServer.Serve(listener)
}
