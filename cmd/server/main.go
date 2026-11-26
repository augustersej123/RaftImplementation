package main

import (
	"log"
	"net"

	pb "raftimplementation/proto"
	"raftimplementation/server"

	"google.golang.org/grpc"
)

func main() {
	// Listen for incoming connections on port 50051
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	// Create a new gRPC server
	grpcServer := grpc.NewServer()

	// Create and register our voting service
	votingServer := server.NewVotingServer()
	pb.RegisterVotingServiceServer(grpcServer, votingServer)

	log.Println("Voting server listening on port 50051")

	// Start serving incoming requests
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}
