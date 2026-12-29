package main

import (
	"context"
	"log"
	"net"

	pb "grpc-demo/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type EmployeeServer struct {
	pb.UnimplementedEmployeeServiceServer
}

func (s *EmployeeServer) GetEmployee(
	ctx context.Context,
	req *pb.EmployeeRequest,
) (*pb.EmployeeResponse, error) {

	log.Println("Received employee ID:", req.GetId())

	if req.GetId() != 1 {

		return nil, status.Error(
			codes.NotFound,
			"Employee not found",
		)
	}

	return &pb.EmployeeResponse{
		Id:         1,
		Name:       "John",
		Department: "IT",
	}, nil
}

func main() {

	listener, err := net.Listen(
		"tcp",
		"127.0.0.1:50051",
	)

	if err != nil {
		log.Fatal(err)
	}

	grpcServer := grpc.NewServer()

	pb.RegisterEmployeeServiceServer(
		grpcServer,
		&EmployeeServer{},
	)

	log.Println("gRPC server started on port 50051")

	if err := grpcServer.Serve(listener); err != nil {
		log.Fatal(err)
	}
}
