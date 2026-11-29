package server

import (
	"context"

	pb "raftimplementation/proto"
	"raftimplementation/raft"
)

type VotingServer struct {
	pb.UnimplementedVotingServiceServer
	RaftNode *raft.RaftNode
}

func NewVotingServer(node *raft.RaftNode) *VotingServer {
	return &VotingServer{
		RaftNode: node,
	}
}

func (s *VotingServer) CastVote(ctx context.Context, req *pb.VoteRequest) (*pb.VoteResponse, error) {
	accepted, err := s.RaftNode.CastVote(req.User, req.Candidate)
	if err != nil {
		return nil, err
	}

	return &pb.VoteResponse{
		Accepted: accepted,
	}, nil
}

func (s *VotingServer) GetResults(ctx context.Context, req *pb.ResultsRequest) (*pb.ResultsResponse, error) {
	results := s.RaftNode.GetResults()
	protoResults := make(map[string]int32)

	for candidate, votes := range results {
		protoResults[candidate] = int32(votes)
	}

	return &pb.ResultsResponse{
		Results: protoResults,
	}, nil
}
