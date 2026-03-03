package Server

import (
	"context"
	userpb "gRPCend/Proto/gRPCend/Proto/user"
	"log"
	"time"

	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type UserServer struct {
	userpb.UnimplementedUserServiceServer
}

func NewUserServer() *UserServer {
	return &UserServer{}
}

func (u *UserServer) Create(ctx context.Context, req *userpb.CreateUserRequest) (*userpb.CreateUserResponse, error) {
	log.Printf("Запрос от юзера: %v", req)

	return &userpb.CreateUserResponse{
		// если правильно разобрался - 1 это для конекта с протобафом, что б мы поняли что ему передть
		User_ID: 1,
	}, nil
}

func (u *UserServer) Get(ctx context.Context, req *userpb.GetUserRequest) (*userpb.GetUserResponse, error) {
	log.Printf("Ответ от юзера: %v", req)

	return &userpb.GetUserResponse{
		User_ID:   req.User_ID,
		Name:      "Тестовое",
		Email:     "Тестовый@mail.com",
		Role:      userpb.Roles_ROLE_USER,
		CreatedAt: timestamppb.New(time.Now()),
		UpdatedAt: timestamppb.New(time.Now()),
	}, nil
}

func (u *UserServer) Update(ctx context.Context, req *userpb.UpdateUserRequest) (*emptypb.Empty, error) {
	log.Printf("Обновить зпрос юзера: %v", req)

	return &emptypb.Empty{}, nil
}

func (u *UserServer) Delete(ctx context.Context, req *userpb.DeleteUserRequest) (*emptypb.Empty, error) {
	log.Printf("Удалить запрос юзера: %v", req)

	return &emptypb.Empty{}, nil
}
