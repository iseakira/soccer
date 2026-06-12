package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/akira/wcup/internal/model"
	"github.com/akira/wcup/internal/statsbomb"
)

const (
	compID   = 43 // FIFA World Cup
	seasonID = 3  // 2018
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
	client := statsbomb.NewClient()

	// Fetch match metadata
	matches, err := client.Matches(compID, seasonID)
	if err != nil {
		return fmt.Errorf("fetch matches: %w", err)
	}

	var match statsbomb.MatchRaw
	found := false
	for _, m := range matches {
		if m.MatchID == matchID {
			match = m
			found = true
			break
		}
	}
	if !found {
		return fmt.Errorf("match %d not found in competition %d season %d", matchID, compID, seasonID)
	}

	fmt.Printf("  %s vs %s (%s)\n", match.HomeTeamName(), match.AwayTeamName(), match.StageName())

	// Fetch events and lineups in sequence (could parallelize later)
	events, err := client.Events(matchID)
	if err != nil {
		return fmt.Errorf("fetch events: %w", err)
	}
	fmt.Printf("  %d events loaded\n", len(events))

	lineups, err := client.Lineups(matchID)
	if err != nil {
		return fmt.Errorf("fetch lineups: %w", err)
	}
	fmt.Printf("  %d lineup teams loaded\n", len(lineups))

	// Parse
	parsed, err := statsbomb.Parse(match, events, lineups)
	if err != nil {
		return fmt.Errorf("parse: %w", err)
	}

	fmt.Printf("  Goals: %d, Cards: %d, Big chances: %d, Players tracked: %d\n",
		len(parsed.Goals), len(parsed.Cards), len(parsed.BigChances), len(parsed.PlayerStats))

	// Convert to MatchStory
	story := model.Convert(parsed)
	fmt.Printf("  Scenes: %d, Intro slides: %d, Players: %d\n",
		len(story.Scenes), len(story.Intro), len(story.Players))

	// Write output
	outDir := filepath.Join("data", "stories")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return fmt.Errorf("mkdir: %w", err)
	}

	outPath := filepath.Join(outDir, fmt.Sprintf("%d.json", matchID))
	data, err := json.MarshalIndent(story, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal: %w", err)
	}

	if err := os.WriteFile(outPath, data, 0o644); err != nil {
		return fmt.Errorf("write: %w", err)
	}

	return nil
}
