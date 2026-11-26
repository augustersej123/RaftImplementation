package client

import (
	"context"
	"time"

	pb "raftimplementation/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type VotingClient struct {
	Conn   *grpc.ClientConn
	Client pb.VotingServiceClient
}

func NewVotingClient(address string) (*VotingClient, error) {
	conn, err := grpc.NewClient(
		address,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, err
	}

	return &VotingClient{
		Conn:   conn,
		Client: pb.NewVotingServiceClient(conn),
	}, nil
}

func (c *VotingClient) CastVote(user string, candidate string) (bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	response, err := c.Client.CastVote(ctx, &pb.VoteRequest{
		User:      user,
		Candidate: candidate,
	})
	if err != nil {
		return false, err
	}

	return response.Accepted, nil
}

func (c *VotingClient) GetResults() (map[string]int32, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	response, err := c.Client.GetResults(ctx, &pb.ResultsRequest{})
	if err != nil {
		return nil, err
	}

	return response.Results, nil
}

func (c *VotingClient) Close() error {
	return c.Conn.Close()
}
