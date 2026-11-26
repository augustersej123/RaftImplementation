package voting

type VotingState struct {
	Votes  map[string]int
	Voters map[string]bool
}

func NewVotingState() *VotingState {
	return &VotingState{
		Votes:  make(map[string]int),
		Voters: make(map[string]bool),
	}
}

func (v *VotingState) CastVote(user string, candidate string) bool {
	// Check whether the user has already voted
	if v.Voters[user] {
		return false
	}

	// Register the vote
	v.Voters[user] = true
	v.Votes[candidate]++

	return true
}

func (v *VotingState) GetResults() map[string]int {
	return v.Votes
}
