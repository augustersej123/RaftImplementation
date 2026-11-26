package raft

import (
	"encoding/json"
	"io"
	"sync"

	"raftimplementation/voting"

	hraft "github.com/hashicorp/raft"
)

// VotingCommand represents an operation submitted to Raft.
type VotingCommand struct {
	User      string `json:"user"`
	Candidate string `json:"candidate"`
}

// VotingFSM is the state machine replicated by Raft.
type VotingFSM struct {
	mu    sync.RWMutex
	State *voting.VotingState
}

// NewVotingFSM creates a new voting state machine.
func NewVotingFSM() *VotingFSM {
	return &VotingFSM{
		State: voting.NewVotingState(),
	}
}

// Apply processes a committed Raft log entry.
func (f *VotingFSM) Apply(log *hraft.Log) interface{} {
	var command VotingCommand

	if err := json.Unmarshal(log.Data, &command); err != nil {
		return err
	}

	f.mu.Lock()
	defer f.mu.Unlock()

	accepted := f.State.CastVote(command.User, command.Candidate)

	return accepted
}

// Snapshot creates a snapshot of the current voting state.
func (f *VotingFSM) Snapshot() (hraft.FSMSnapshot, error) {
	f.mu.RLock()
	defer f.mu.RUnlock()

	snapshot := &VotingSnapshot{
		Votes:  copyVotes(f.State.Votes),
		Voters: copyVoters(f.State.Voters),
	}

	return snapshot, nil
}

// Restore replaces the current state with a snapshot.
func (f *VotingFSM) Restore(snapshot io.ReadCloser) error {
	defer snapshot.Close()

	var restored voting.VotingState

	if err := json.NewDecoder(snapshot).Decode(&restored); err != nil {
		return err
	}

	if restored.Votes == nil {
		restored.Votes = make(map[string]int)
	}

	if restored.Voters == nil {
		restored.Voters = make(map[string]bool)
	}

	f.mu.Lock()
	defer f.mu.Unlock()

	f.State = &restored

	return nil
}

// VotingSnapshot represents a saved voting state.
type VotingSnapshot struct {
	Votes  map[string]int  `json:"votes"`
	Voters map[string]bool `json:"voters"`
}

// Persist writes the snapshot to the supplied Raft snapshot sink.
func (s *VotingSnapshot) Persist(sink hraft.SnapshotSink) error {
	data, err := json.Marshal(s)
	if err != nil {
		sink.Cancel()
		return err
	}

	if _, err := sink.Write(data); err != nil {
		sink.Cancel()
		return err
	}

	return sink.Close()
}

// Release is called when Raft no longer needs the snapshot.
func (s *VotingSnapshot) Release() {
}

// Helper functions to copy maps safely.
func copyVotes(original map[string]int) map[string]int {
	copied := make(map[string]int, len(original))

	for candidate, votes := range original {
		copied[candidate] = votes
	}

	return copied
}

func copyVoters(original map[string]bool) map[string]bool {
	copied := make(map[string]bool, len(original))

	for voter, voted := range original {
		copied[voter] = voted
	}

	return copied
}
