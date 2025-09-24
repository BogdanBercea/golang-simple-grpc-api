package main

import (
	"context"
	"log"
	"net"

	"github.com/BogdanBercea/golang-simple-grpc-api/manager"
	"google.golang.org/grpc"
)

type myUserMangerServer struct {
	manager.UnimplementedManagerServer
}

func (s myUserMangerServer) Create(context.Context, *manager.CreateUserRequest) (*manager.CreateUserResponse, error) {

	return &manager.CreateUserResponse{
		FirstName: "Test",
		LastName:  "Test",
		Email:     "test@email.com",
	}, nil
}

func main() {
	lis, err := net.Listen("tcp", ":8089")

	if err != nil {
		log.Fatalf("cannot create listener: %s", err)
	}

	serverRegitrar := grpc.NewServer()
	service := &myUserMangerServer{}

	manager.RegisterManagerServer(serverRegitrar, service)

	err = serverRegitrar.Serve(lis)

	if err != nil {
		log.Fatalf("imposible to serve: %s", err)
	}
}
