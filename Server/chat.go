package Server

import (
	"context"
	"log"

	"google.golang.org/protobuf/types/known/emptypb"

	chatpb "gRPCend/Proto/gRPCend/Proto/chat"
)

type ChatServer struct {
	chatpb.UnimplementedChatServiceServer
}

// эту конструкцию подсмотрел в инете - пишется что б при расширении приложения и добавления новых полей
//не ломать протобаф
// найти можно в grpcшном файлике

func NewChatServer() *ChatServer {
	return &ChatServer{}
}

func (cs *ChatServer) Request(ctx context.Context, req *chatpb.CreateRequest) (*chatpb.CreateResponse, error) {
	log.Printf("Создать чат: %v", req)

	return &chatpb.CreateResponse{
		ID: 1,
	}, nil
}

func (cs *ChatServer) Delete(ctx context.Context, req *chatpb.DeleteRequest) (*emptypb.Empty, error) {
	log.Printf("Удаление чата: %v", req)

	return &emptypb.Empty{}, nil
}

func (cs *ChatServer) SendMessage(ctx context.Context, req *chatpb.SendMessageRequest) (*emptypb.Empty, error) {
	log.Printf("Отправка сообщения: %v", req)

	return &emptypb.Empty{}, nil
}
