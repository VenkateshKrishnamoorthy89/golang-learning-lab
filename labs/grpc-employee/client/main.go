package main

import (
	"context"
	"log"
	"time"

	pb "grpc-demo/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

func main() {

	conn, err := grpc.NewClient(
		"localhost:50051",
		grpc.WithTransportCredentials(
			insecure.NewCredentials(),
		),
	)

	if err != nil {
		log.Fatal(err)
	}

	defer conn.Close()

	client := pb.NewEmployeeServiceClient(conn)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)

	defer cancel()

	request := &pb.EmployeeRequest{
		Id: 5,
	}

	response, err := client.GetEmployee(
		ctx,
		request,
	)

	if err != nil {

		log.Println("gRPC error code:", status.Code(err))

		log.Println("Error:", err)

		return
	}

	log.Println("Employee ID:", response.GetId())

	log.Println("Employee Name:", response.GetName())

	log.Println("Department:", response.GetDepartment())
}
