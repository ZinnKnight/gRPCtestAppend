package main

import (
	chatpb "gRPCend/Proto/gRPCend/Proto/chat"
	userpb "gRPCend/Proto/gRPCend/Proto/user"

	"gRPCend/Server"

	"log"
	"net"

	"google.golang.org/grpc"
)

func main() {
	lis, err := net.Listen("tcp", ":50051")
	// пока не совсем понимаю почему 50051, но подозреваю что это стандартная штука как 8080
	if err != nil {
		log.Fatal(err)
	}

	grpcServer := grpc.NewServer()

	userpb.RegisterUserServiceServer(grpcServer, Server.NewUserServer())
	chatpb.RegisterChatServiceServer(grpcServer, Server.NewChatServer())

	if err := grpcServer.Serve(lis); err != nil {
		log.Fatal(err)
	}
}
