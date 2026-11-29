package main

import (
	"log"
	"net"

	pb "raftimplementation/proto"
	"raftimplementation/raft"
	"raftimplementation/server"

	"google.golang.org/grpc"
)

func main() {
	raftNode, err := raft.NewRaftNode("node1", "localhost:9000")
	if err != nil {
		log.Fatalf("Failed to start Raft node: %v", err)
	}
	defer raftNode.Shutdown()

	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()
	votingServer := server.NewVotingServer(raftNode)
	pb.RegisterVotingServiceServer(grpcServer, votingServer)

	log.Println("Voting server listening on :50051 (Raft on :9000)")

	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}
