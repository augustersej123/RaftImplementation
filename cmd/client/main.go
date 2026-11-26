package main

import (
	"flag"
	"fmt"
	"log"

	"raftimplementation/client"
)

func main() {
	// Define command-line flags
	user := flag.String("user", "", "Your voter ID")
	candidate := flag.String("candidate", "", "Candidate to vote for")
	results := flag.Bool("results", false, "Display voting results")

	flag.Parse()

	// Connect to the voting server
	votingClient, err := client.NewVotingClient("localhost:50051")
	if err != nil {
		log.Fatalf("Could not connect to server: %v", err)
	}
	defer votingClient.Close()

	// Retrieve results
	if *results {
		currentResults, err := votingClient.GetResults()
		if err != nil {
			log.Fatalf("Could not retrieve results: %v", err)
		}

		fmt.Println("Current voting results:")
		for candidate, votes := range currentResults {
			fmt.Printf("%s: %d votes\n", candidate, votes)
		}
		return
	}

	// Cast a vote
	if *user == "" || *candidate == "" {
		log.Fatal("Please provide both -user and -candidate, or use -results")
	}

	accepted, err := votingClient.CastVote(*user, *candidate)
	if err != nil {
		log.Fatalf("Could not cast vote: %v", err)
	}

	if accepted {
		fmt.Printf("Vote successfully registered for %s!\n", *candidate)
	} else {
		fmt.Printf("User %s has already voted. Vote rejected.\n", *user)
	}
}
