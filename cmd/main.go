package main

import (
	"context"
	"fmt"
	"log"
	"net"

	"github.com/kirillApanasiuk/movie-metadata/gen"
	controller "github.com/kirillApanasiuk/movie-metadata/internal/controller/metadata"
	grpcHandler "github.com/kirillApanasiuk/movie-metadata/internal/handler/grpc"
	"github.com/kirillApanasiuk/movie-metadata/internal/repository/memory"
	"google.golang.org/grpc"
)

const (
	portNumber  = 8081
	serviceName = "metadata"
)

func main() {
	_ = context.Background()
	log.Println("Starting the movie metadata service")
	repo := memory.New()
	ctrl := controller.NewController(repo)
	h := grpcHandler.New(ctrl)

	srv := grpc.NewServer()
	gen.RegisterMetadataServiceServer(srv, h)
	lis, err := net.Listen("tcp", fmt.Sprintf("localhost:%v", portNumber))
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	defer lis.Close()
	srv.Serve(lis)
	srv.ServeHTTP()
}
