package main

import (
	"flag"
	"fmt"
	"os"
)

// MVP allowlist: 2018 World Cup
var allowlist = []int{8658, 7580, 8650}

func main() {
	matchID := flag.Int("match", 0, "Single match ID to ingest")
	all := flag.Bool("all", false, "Ingest all allowlisted matches")
	flag.Parse()

	var targets []int
	if *all {
		targets = allowlist
	} else if *matchID != 0 {
		targets = []int{*matchID}
	} else {
		fmt.Fprintln(os.Stderr, "Usage: ingest -match=<id> | -all")
		os.Exit(1)
	}

	for _, id := range targets {
		fmt.Printf("Ingesting match %d...\n", id)
		if err := ingestMatch(id); err != nil {
			fmt.Fprintf(os.Stderr, "Error ingesting match %d: %v\n", id, err)
			os.Exit(1)
		}
		fmt.Printf("Done: data/stories/%d.json\n", id)
	}
}

func ingestMatch(matchID int) error {
	// TODO: implement in Phase 1
	_ = matchID
	return fmt.Errorf("not yet implemented")
}
