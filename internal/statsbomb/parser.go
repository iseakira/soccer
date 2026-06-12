package statsbomb

import (
	"fmt"
	"strings"
)

// ---------- Parsed output types ----------

type ParsedMatch struct {
	MatchID    int              `json:"match_id"`
	Home       ParsedTeam       `json:"home"`
	Away       ParsedTeam       `json:"away"`
	Date       string           `json:"date"`
	Stage      string           `json:"stage"`
	Competition string          `json:"competition"`
	Formations FormationPair    `json:"formations"`
	Goals      []GoalEvent      `json:"goals"`
	Cards      []CardEvent      `json:"cards"`
	BigChances []BigChanceEvent `json:"big_chances"`
	PlayerStats map[int]*PlayerStat `json:"player_stats"`
}

type ParsedTeam struct {
	Name  string `json:"name"`
	ID    int    `json:"id"`
	Score int    `json:"score"`
}

type FormationPair struct {
	Home FormationData `json:"home"`
	Away FormationData `json:"away"`
}

type FormationData struct {
	Formation string           `json:"formation"`
	Players   []FormationPlayer `json:"players"`
}

type FormationPlayer struct {
	Name     string  `json:"name"`
	Number   int     `json:"number"`
	Position string  `json:"pos"`
	X        float64 `json:"x"`
	Y        float64 `json:"y"`
}

type GoalEvent struct {
	Minute   int       `json:"minute"`
	Second   int       `json:"second"`
	Player   string    `json:"player"`
	PlayerID int       `json:"player_id"`
	Team     string    `json:"team"` // "home" or "away"
	TeamName string    `json:"team_name"`
	Type     string    `json:"type"` // "open_play", "penalty", "free_kick", "own_goal"
	XG       float64   `json:"xg"`
	Location []float64 `json:"location,omitempty"`
}

type CardEvent struct {
	Minute   int    `json:"minute"`
	Second   int    `json:"second"`
	Player   string `json:"player"`
	PlayerID int    `json:"player_id"`
	Team     string `json:"team"`
	TeamName string `json:"team_name"`
	Card     string `json:"card"` // "Yellow Card", "Second Yellow", "Red Card"
}

type BigChanceEvent struct {
	Minute   int       `json:"minute"`
	Second   int       `json:"second"`
	Player   string    `json:"player"`
	PlayerID int       `json:"player_id"`
	Team     string    `json:"team"`
	TeamName string    `json:"team_name"`
	XG       float64   `json:"xg"`
	Outcome  string    `json:"outcome"` // "Saved", "Off T", "Blocked", etc.
	Location []float64 `json:"location,omitempty"`
}

type PlayerStat struct {
	PlayerID int     `json:"player_id"`
	Name     string  `json:"name"`
	Team     string  `json:"team"`
	TeamName string  `json:"team_name"`
	Number   int     `json:"number"`
	Position string  `json:"position"`
	Goals    int     `json:"goals"`
	Assists  int     `json:"assists"`
	Shots    int     `json:"shots"`
	XG       float64 `json:"xg"`
}

// ---------- Parser ----------

const bigChanceXGThreshold = 0.3

func Parse(match MatchRaw, events []Event, lineups []LineupTeam) (*ParsedMatch, error) {
	homeID := match.HomeTeamID()
	awayID := match.AwayTeamID()

	pm := &ParsedMatch{
		MatchID:     match.MatchID,
		Date:        match.MatchDate,
		Stage:       match.StageName(),
		Competition: match.CompetitionName(),
		Home: ParsedTeam{
			Name:  match.HomeTeamName(),
			ID:    homeID,
			Score: match.HomeScore,
		},
		Away: ParsedTeam{
			Name:  match.AwayTeamName(),
			ID:    awayID,
			Score: match.AwayScore,
		},
		PlayerStats: make(map[int]*PlayerStat),
		Goals:       []GoalEvent{},
		Cards:       []CardEvent{},
		BigChances:  []BigChanceEvent{},
	}

	teamSide := func(teamID int) string {
		if teamID == homeID {
			return "home"
		}
		return "away"
	}

	// Build player number/position lookup from lineups
	playerNumbers := map[int]int{}
	playerPositions := map[int]string{}
	playerTeams := map[int]int{}
	for _, lt := range lineups {
		for _, lp := range lt.Lineup {
			playerNumbers[lp.PlayerID] = lp.JerseyNumber
			playerTeams[lp.PlayerID] = lt.TeamID
			if len(lp.Positions) > 0 {
				playerPositions[lp.PlayerID] = lp.Positions[0].Position
			}
		}
	}

	ensurePlayerStat := func(playerID int, name string, teamID int, teamName string) *PlayerStat {
		ps, ok := pm.PlayerStats[playerID]
		if !ok {
			ps = &PlayerStat{
				PlayerID: playerID,
				Name:     name,
				Team:     teamSide(teamID),
				TeamName: teamName,
				Number:   playerNumbers[playerID],
				Position: playerPositions[playerID],
			}
			pm.PlayerStats[playerID] = ps
		}
		return ps
	}

	for _, ev := range events {
		switch ev.Type.Name {
		case "Starting XI":
			if ev.Tactics == nil {
				continue
			}
			fd := FormationData{
				Formation: formatFormation(ev.Tactics.Formation),
			}
			for _, tp := range ev.Tactics.Lineup {
				fp := FormationPlayer{
					Name:     tp.Player.Name,
					Number:   tp.JerseyNumber,
					Position: tp.Position.Name,
				}
				fp.X, fp.Y = positionToCoords(tp.Position.Name)
				fd.Players = append(fd.Players, fp)
			}
			if teamSide(ev.Team.ID) == "home" {
				pm.Formations.Home = fd
			} else {
				pm.Formations.Away = fd
			}

		case "Shot":
			if ev.Player == nil || ev.Shot == nil {
				continue
			}
			ps := ensurePlayerStat(ev.Player.ID, ev.Player.Name, ev.Team.ID, ev.Team.Name)
			ps.Shots++
			ps.XG += ev.Shot.StatsbombXG

			if ev.Shot.Outcome != nil && ev.Shot.Outcome.Name == "Goal" {
				ps.Goals++
				goalType := "open_play"
				if ev.Shot.Type != nil {
					switch ev.Shot.Type.Name {
					case "Penalty":
						goalType = "penalty"
					case "Free Kick":
						goalType = "free_kick"
					}
				}
				pm.Goals = append(pm.Goals, GoalEvent{
					Minute:   ev.Minute,
					Second:   ev.Second,
					Player:   ev.Player.Name,
					PlayerID: ev.Player.ID,
					Team:     teamSide(ev.Team.ID),
					TeamName: ev.Team.Name,
					Type:     goalType,
					XG:       ev.Shot.StatsbombXG,
					Location: ev.Location,
				})
			} else if ev.Shot.StatsbombXG >= bigChanceXGThreshold {
				outcome := ""
				if ev.Shot.Outcome != nil {
					outcome = ev.Shot.Outcome.Name
				}
				pm.BigChances = append(pm.BigChances, BigChanceEvent{
					Minute:   ev.Minute,
					Second:   ev.Second,
					Player:   ev.Player.Name,
					PlayerID: ev.Player.ID,
					Team:     teamSide(ev.Team.ID),
					TeamName: ev.Team.Name,
					XG:       ev.Shot.StatsbombXG,
					Outcome:  outcome,
					Location: ev.Location,
				})
			}

		case "Own Goal Against":
			if ev.Player == nil {
				continue
			}
			// Own goal: the player's team concedes, so the scoring team is the opposite
			scoringTeam := "away"
			scoringTeamName := match.AwayTeamName()
			if teamSide(ev.Team.ID) == "away" {
				scoringTeam = "home"
				scoringTeamName = match.HomeTeamName()
			}
			pm.Goals = append(pm.Goals, GoalEvent{
				Minute:   ev.Minute,
				Second:   ev.Second,
				Player:   ev.Player.Name,
				PlayerID: ev.Player.ID,
				Team:     scoringTeam,
				TeamName: scoringTeamName,
				Type:     "own_goal",
				Location: ev.Location,
			})

		case "Foul Committed":
			if ev.Foul != nil && ev.Foul.Card != nil && ev.Player != nil {
				pm.Cards = append(pm.Cards, CardEvent{
					Minute:   ev.Minute,
					Second:   ev.Second,
					Player:   ev.Player.Name,
					PlayerID: ev.Player.ID,
					Team:     teamSide(ev.Team.ID),
					TeamName: ev.Team.Name,
					Card:     ev.Foul.Card.Name,
				})
			}

		case "Bad Behaviour":
			if ev.BadBehav != nil && ev.BadBehav.Card != nil && ev.Player != nil {
				pm.Cards = append(pm.Cards, CardEvent{
					Minute:   ev.Minute,
					Second:   ev.Second,
					Player:   ev.Player.Name,
					PlayerID: ev.Player.ID,
					Team:     teamSide(ev.Team.ID),
					TeamName: ev.Team.Name,
					Card:     ev.BadBehav.Card.Name,
				})
			}
		}
	}

	// Extract assists from goal-related events (pass before goal)
	extractAssists(events, pm, homeID)

	return pm, nil
}

// extractAssists finds the pass/cross that led to each goal
func extractAssists(events []Event, pm *ParsedMatch, homeID int) {
	teamSide := func(teamID int) string {
		if teamID == homeID {
			return "home"
		}
		return "away"
	}

	// Find Shot events that were goals and look for related_events or preceding pass
	for i, ev := range events {
		if ev.Type.Name != "Shot" || ev.Shot == nil || ev.Shot.Outcome == nil || ev.Shot.Outcome.Name != "Goal" {
			continue
		}
		// Look backwards for the assist pass (typically within last few events of same team)
		for j := i - 1; j >= 0 && j >= i-5; j-- {
			prev := events[j]
			if prev.Team.ID != ev.Team.ID {
				continue
			}
			if prev.Type.Name == "Pass" && prev.Player != nil {
				ps, ok := pm.PlayerStats[prev.Player.ID]
				if !ok {
					ps = &PlayerStat{
						PlayerID: prev.Player.ID,
						Name:     prev.Player.Name,
						Team:     teamSide(prev.Team.ID),
						TeamName: prev.Team.Name,
					}
					pm.PlayerStats[prev.Player.ID] = ps
				}
				ps.Assists++
				break
			}
		}
	}
}

// formatFormation converts 442 -> "4-4-2", 4231 -> "4-2-3-1"
func formatFormation(f int) string {
	s := fmt.Sprintf("%d", f)
	parts := make([]string, len(s))
	for i, c := range s {
		parts[i] = string(c)
	}
	return strings.Join(parts, "-")
}

// positionToCoords maps position names to x,y on a 120x80 pitch (home attacks right)
func positionToCoords(pos string) (float64, float64) {
	coords := map[string][2]float64{
		"Goalkeeper":            {6, 40},
		"Right Back":            {30, 8},
		"Right Center Back":     {25, 25},
		"Center Back":           {25, 40},
		"Left Center Back":      {25, 55},
		"Left Back":             {30, 72},
		"Right Wing Back":       {40, 8},
		"Left Wing Back":        {40, 72},
		"Right Defensive Midfield": {45, 25},
		"Center Defensive Midfield": {45, 40},
		"Left Defensive Midfield":  {45, 55},
		"Right Center Midfield":  {55, 25},
		"Center Midfield":        {55, 40},
		"Left Center Midfield":   {55, 55},
		"Right Midfield":         {55, 8},
		"Left Midfield":          {55, 72},
		"Right Wing":             {80, 12},
		"Right Attacking Midfield": {75, 25},
		"Center Attacking Midfield": {75, 40},
		"Left Attacking Midfield":  {75, 55},
		"Left Wing":              {80, 68},
		"Right Center Forward":   {95, 30},
		"Striker":                {95, 40},
		"Center Forward":         {95, 40},
		"Left Center Forward":    {95, 50},
	}
	if c, ok := coords[pos]; ok {
		return c[0], c[1]
	}
	return 60, 40 // center fallback
}
