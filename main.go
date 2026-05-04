package main

import (
	"fmt"
	"os"
	"time"

	"github.com/isaacwilkinsonlongden/github-user-activity/internal/ghapi"
)

type config struct {
	ghapiClient ghapi.Client
}

func main() {
	os.Exit(run())
}

func run() int {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "Usage: github-activity <username>")
		return 1
	}

	ghClient := ghapi.NewClient(5 * time.Second)
	cfg := &config{
		ghapiClient: ghClient,
	}

	username := os.Args[1]

	events, err := cfg.ghapiClient.GetUserEvents(username)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error fetching event data:", err)
		return 1
	}

	printEvents(events)

	return 0
}
