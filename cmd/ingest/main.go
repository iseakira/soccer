package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/akira/wcup/internal/model"
	"github.com/akira/wcup/internal/narrator"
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
	noLLM := flag.Bool("no-llm", false, "Skip LLM narration (use templates only)")
	flag.Parse()

	var targets []int
	if *all {
		targets = allowlist
	} else if *matchID != 0 {
		targets = []int{*matchID}
	} else {
		fmt.Fprintln(os.Stderr, "Usage: ingest -match=<id> | -all [-no-llm]")
		os.Exit(1)
	}

	// Initialize narrator (nil if no API key)
	var narr *narrator.Narrator
	if !*noLLM {
		narr = narrator.New()
		if narr == nil {
			fmt.Println("ANTHROPIC_API_KEY not set — using template narration")
		} else {
			fmt.Println("Claude API enabled for narration")
		}
	} else {
		fmt.Println("LLM narration skipped (--no-llm)")
	}

	for _, id := range targets {
		fmt.Printf("\nIngesting match %d...\n", id)
		if err := ingestMatch(id, narr); err != nil {
			fmt.Fprintf(os.Stderr, "Error ingesting match %d: %v\n", id, err)
			os.Exit(1)
		}
		fmt.Printf("Done: data/stories/%d.json\n", id)
	}
}

func ingestMatch(matchID int, narr *narrator.Narrator) error {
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

	parsed, err := statsbomb.Parse(match, events, lineups)
	if err != nil {
		return fmt.Errorf("parse: %w", err)
	}

	fmt.Printf("  Goals: %d, Cards: %d, Big chances: %d, Players tracked: %d\n",
		len(parsed.Goals), len(parsed.Cards), len(parsed.BigChances), len(parsed.PlayerStats))

	// Convert to MatchStory (template narration)
	story := model.Convert(parsed)
	fmt.Printf("  Scenes: %d, Intro slides: %d, Players: %d\n",
		len(story.Scenes), len(story.Intro), len(story.Players))

	// Load player facts
	loadPlayerFacts(story, matchID)

	// Apply LLM narration if available
	if narr != nil {
		fmt.Println("  Generating Claude narration...")
		result, err := narr.GenerateNarration(story)
		if err != nil {
			fmt.Printf("  WARNING: LLM narration failed, using templates: %v\n", err)
		} else {
			applyNarration(story, result)
			fmt.Println("  Claude narration applied")
		}
	}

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

func applyNarration(story *model.MatchStory, result *narrator.NarrationResult) {
	// Apply intro context narration
	if result.Intro != "" {
		for i := range story.Intro {
			if story.Intro[i].Kind == "context" {
				story.Intro[i].Body = result.Intro
				break
			}
		}
	}

	// Apply scene narrations
	for i := 0; i < len(story.Scenes) && i < len(result.Scenes); i++ {
		if result.Scenes[i].Title != "" {
			story.Scenes[i].Title = result.Scenes[i].Title
		}
		if result.Scenes[i].Narration != "" {
			story.Scenes[i].Narration = result.Scenes[i].Narration
		}
	}
}

func loadPlayerFacts(story *model.MatchStory, matchID int) {
	factsDir := filepath.Join("data", "players")
	entries, err := os.ReadDir(factsDir)
	if err != nil {
		return
	}

	// Load all player fact files
	type playerFactFile struct {
		PlayerID int          `json:"player_id"`
		Name     string       `json:"name"`
		Facts    []model.Fact `json:"facts"`
	}

	factDB := map[int][]model.Fact{}
	for _, e := range entries {
		if filepath.Ext(e.Name()) != ".json" {
			continue
		}
		data, err := os.ReadFile(filepath.Join(factsDir, e.Name()))
		if err != nil {
			continue
		}
		var pf playerFactFile
		if err := json.Unmarshal(data, &pf); err != nil {
			continue
		}
		factDB[pf.PlayerID] = pf.Facts
	}

	// Apply facts to players
	for i := range story.Players {
		if facts, ok := factDB[story.Players[i].ID]; ok {
			story.Players[i].Facts = facts
		}
	}
}
