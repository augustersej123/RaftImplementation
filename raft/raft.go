package raft

import (
	"encoding/json"
	"fmt"
	"net"
	"time"

	hraft "github.com/hashicorp/raft"
)

type RaftNode struct {
	Raft *hraft.Raft
	FSM  *VotingFSM
}

func NewRaftNode(nodeID string, raftAddress string) (*RaftNode, error) {
	// Configure Raft
	config := hraft.DefaultConfig()
	config.LocalID = hraft.ServerID(nodeID)

	// Create the FSM
	fsm := NewVotingFSM()

	// Create in-memory storage
	logStore := hraft.NewInmemStore()
	stableStore := hraft.NewInmemStore()
	snapshotStore := hraft.NewInmemSnapshotStore()

	// Create TCP transport
	addr, err := net.ResolveTCPAddr("tcp", raftAddress)
	if err != nil {
		return nil, err
	}

	transport, err := hraft.NewTCPTransport(
		raftAddress,
		addr,
		3,
		10*time.Second,
		nil,
	)
	if err != nil {
		return nil, err
	}

	// Create Raft instance
	raftNode, err := hraft.NewRaft(
		config,
		fsm,
		logStore,
		stableStore,
		snapshotStore,
		transport,
	)
	if err != nil {
		return nil, err
	}

	// Bootstrap a single-node cluster
	configuration := hraft.Configuration{
		Servers: []hraft.Server{
			{
				ID:      hraft.ServerID(nodeID),
				Address: transport.LocalAddr(),
			},
		},
	}

	if err := raftNode.BootstrapCluster(configuration).Error(); err != nil {
		raftNode.Shutdown()
		return nil, fmt.Errorf("failed to bootstrap Raft cluster: %w", err)
	}

	return &RaftNode{
		Raft: raftNode,
		FSM:  fsm,
	}, nil
}

// CastVote submits a voting operation to the Raft log.
func (n *RaftNode) CastVote(user string, candidate string) (bool, error) {
	command := VotingCommand{
		User:      user,
		Candidate: candidate,
	}

	data, err := json.Marshal(command)
	if err != nil {
		return false, err
	}

	future := n.Raft.Apply(data, 5*time.Second)
	if err := future.Error(); err != nil {
		return false, err
	}

	accepted, ok := future.Response().(bool)
	if !ok {
		return false, fmt.Errorf("unexpected response from FSM")
	}

	return accepted, nil
}

// GetResults returns the current voting results.
func (n *RaftNode) GetResults() map[string]int {
	n.FSM.mu.RLock()
	defer n.FSM.mu.RUnlock()

	return copyVotes(n.FSM.State.Votes)
}

// Shutdown stops the Raft node.
func (n *RaftNode) Shutdown() error {
	return n.Raft.Shutdown().Error()
}
