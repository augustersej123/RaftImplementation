package server

import (
	"context"

	pb "raftimplementation/proto"
	"raftimplementation/voting"
)

type VotingServer struct {
	pb.UnimplementedVotingServiceServer
	State *voting.VotingState
}

func NewVotingServer() *VotingServer {
	return &VotingServer{
		State: voting.NewVotingState(),
	}
}

func (s *VotingServer) CastVote(ctx context.Context, req *pb.VoteRequest) (*pb.VoteResponse, error) {
	accepted := s.State.CastVote(req.User, req.Candidate)

	return &pb.VoteResponse{
		Accepted: accepted,
	}, nil
}

func (s *VotingServer) GetResults(ctx context.Context, req *pb.ResultsRequest) (*pb.ResultsResponse, error) {
	results := s.State.GetResults()
	protoResults := make(map[string]int32)

	for candidate, votes := range results {
		protoResults[candidate] = int32(votes)
	}

	return &pb.ResultsResponse{
		Results: protoResults,
	}, nil
}
