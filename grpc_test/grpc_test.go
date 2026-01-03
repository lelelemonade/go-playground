package grpctest

import (
	"context"
	"fmt"
	"log"
	"net"
	"testing"
	"time"

	"github.com/lelelemonade/go-playground/grpc_test/greeter"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type GreeterServer struct {
	greeter.UnimplementedGreeterServer
}

func (s *GreeterServer) SayHello(ctx context.Context, req *greeter.HelloRequest) (*greeter.HelloResponse, error) {
	message := fmt.Sprintf("Hello, %s!", req.Name)
	return &greeter.HelloResponse{Message: message}, nil
}

func TestServer(t *testing.T) {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()

	greeter.RegisterGreeterServer(grpcServer, &GreeterServer{})

	fmt.Println("Server is running on port :50051")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}

func TestClient(t *testing.T) {
	conn, err := grpc.NewClient("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()

	client := greeter.NewGreeterClient(conn)

	req := &greeter.HelloRequest{Name: "Zhongli"}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	res, err := client.SayHello(ctx, req)
	if err != nil {
		log.Fatalf("Could not greet: %v", err)
	}

	fmt.Printf("Greeting: %s\n", res.Message)
}
