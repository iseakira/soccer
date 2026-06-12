package model

import (
	"fmt"
	"sort"
	"strings"

	"github.com/akira/wcup/internal/statsbomb"
)

// TeamMeta holds hardcoded metadata not in StatsBomb data.
type TeamMeta struct {
	Code  string // FIFA 3-letter code
	Color string // primary kit hex color
}

var teamMeta = map[string]TeamMeta{
	"France":    {Code: "FRA", Color: "#003399"},
	"Croatia":   {Code: "CRO", Color: "#cc0000"},
	"Argentina": {Code: "ARG", Color: "#6cb4ee"},
	"Brazil":    {Code: "BRA", Color: "#ffdf00"},
	"Belgium":   {Code: "BEL", Color: "#e30613"},
	"England":   {Code: "ENG", Color: "#ffffff"},
	"Uruguay":   {Code: "URU", Color: "#5ebcd2"},
	"Sweden":    {Code: "SWE", Color: "#ffcc00"},
	"Colombia":  {Code: "COL", Color: "#fcd116"},
	"Japan":     {Code: "JPN", Color: "#00007d"},
	"Russia":    {Code: "RUS", Color: "#d52b1e"},
	"Spain":     {Code: "ESP", Color: "#c60b1e"},
	"Germany":   {Code: "GER", Color: "#000000"},
	"Portugal":  {Code: "POR", Color: "#006600"},
	"Mexico":    {Code: "MEX", Color: "#006847"},
}

func lookupMeta(name string) TeamMeta {
	if m, ok := teamMeta[name]; ok {
		return m
	}
	return TeamMeta{Code: name[:3], Color: "#888888"}
}

// Convert transforms a ParsedMatch into a MatchStory with template narration.
func Convert(pm *statsbomb.ParsedMatch) *MatchStory {
	homeMeta := lookupMeta(pm.Home.Name)
	awayMeta := lookupMeta(pm.Away.Name)

	ms := &MatchStory{
		MatchID:     pm.MatchID,
		Competition: pm.Competition,
		Stage:       pm.Stage,
		Date:        pm.Date,
		Home: TeamInfo{
			Name:  pm.Home.Name,
			Code:  homeMeta.Code,
			Color: homeMeta.Color,
			Score: pm.Home.Score,
		},
		Away: TeamInfo{
			Name:  pm.Away.Name,
			Code:  awayMeta.Code,
			Color: awayMeta.Color,
			Score: pm.Away.Score,
		},
		Attribution: "Data: StatsBomb",
	}

	// --- Intro slides ---
	ms.Intro = buildIntro(pm, ms)

	// --- Scenes ---
	ms.Scenes = buildScenes(pm, ms)

	// --- Players ---
	ms.Players = buildPlayers(pm)

	return ms
}

func buildIntro(pm *statsbomb.ParsedMatch, ms *MatchStory) []Intro {
	intros := make([]Intro, 0, 3)

	// 1. Context
	intros = append(intros, Intro{
		Kind:  "context",
		Title: fmt.Sprintf("%s %s", pm.Competition, pm.Stage),
		Body: fmt.Sprintf(
			"%s %s vs %s %s。%sの%sの一戦。",
			ms.Home.Code, ms.Home.Name,
			ms.Away.Code, ms.Away.Name,
			pm.Date, pm.Stage,
		),
	})

	// 2. Formation
	homeInfo := convertFormation(pm.Formations.Home)
	awayInfo := convertFormation(pm.Formations.Away)
	intros = append(intros, Intro{
		Kind:     "formation",
		Title:    "両チームの布陣",
		Home:     homeInfo,
		Away:     awayInfo,
		HomePlan: fmt.Sprintf("%sは%sを採用。", pm.Home.Name, pm.Formations.Home.Formation),
		AwayPlan: fmt.Sprintf("%sは%sを採用。", pm.Away.Name, pm.Formations.Away.Formation),
	})

	// 3. Keymen - pick top players by goals+assists+xg
	keymenIDs := pickKeymen(pm, 3)
	intros = append(intros, Intro{
		Kind:    "keymen",
		Title:   "注目選手",
		Players: keymenIDs,
	})

	return intros
}

func convertFormation(fd statsbomb.FormationData) *FormationInfo {
	fi := &FormationInfo{Formation: fd.Formation}
	for _, fp := range fd.Players {
		fi.Players = append(fi.Players, FormationSlot{
			Name:   fp.Name,
			Pos:    fp.Position,
			Number: fp.Number,
			X:      fp.X,
			Y:      fp.Y,
		})
	}
	return fi
}

func pickKeymen(pm *statsbomb.ParsedMatch, n int) []int {
	type scored struct {
		id    int
		score float64
	}
	var list []scored
	for id, ps := range pm.PlayerStats {
		s := float64(ps.Goals)*3 + float64(ps.Assists)*2 + ps.XG
		list = append(list, scored{id, s})
	}
	sort.Slice(list, func(i, j int) bool { return list[i].score > list[j].score })
	ids := make([]int, 0, n)
	for i := 0; i < n && i < len(list); i++ {
		ids = append(ids, list[i].id)
	}
	return ids
}

func buildScenes(pm *statsbomb.ParsedMatch, ms *MatchStory) []Scene {
	var scenes []Scene

	// Track running score for narration
	homeRunning, awayRunning := 0, 0

	// Goals - sort by minute first for running score
	sortedGoals := make([]statsbomb.GoalEvent, len(pm.Goals))
	copy(sortedGoals, pm.Goals)
	sort.Slice(sortedGoals, func(i, j int) bool { return sortedGoals[i].Minute < sortedGoals[j].Minute })

	for _, g := range sortedGoals {
		if g.Team == "home" {
			homeRunning++
		} else {
			awayRunning++
		}

		sceneType := "goal"
		if g.Type == "penalty" {
			sceneType = "penalty"
		}

		title := templateGoalTitle(g)
		narration := templateGoalNarration(g, ms, homeRunning, awayRunning)

		scenes = append(scenes, Scene{
			Minute:    g.Minute,
			Type:      sceneType,
			Team:      g.Team,
			Title:     title,
			Narration: narration,
			PlayerIDs: []int{g.PlayerID},
			Viz: &SceneViz{
				Type:     "goal",
				Location: g.Location,
			},
		})
	}

	// Cards
	for _, c := range pm.Cards {
		cardType := "yellow"
		if strings.Contains(c.Card, "Red") {
			cardType = "red"
		}
		teamName := teamDisplayName(c.Team, ms)
		scenes = append(scenes, Scene{
			Minute:    c.Minute,
			Type:      cardType,
			Team:      c.Team,
			Title:     fmt.Sprintf("%sに%s", c.Player, cardJP(c.Card)),
			Narration: fmt.Sprintf("%s'、%sの%sに%sが提示された。", fmtMin(c.Minute), teamName, c.Player, cardJP(c.Card)),
			PlayerIDs: []int{c.PlayerID},
		})
	}

	// Big chances
	for _, b := range pm.BigChances {
		teamName := teamDisplayName(b.Team, ms)
		scenes = append(scenes, Scene{
			Minute:    b.Minute,
			Type:      "bigchance",
			Team:      b.Team,
			Title:     fmt.Sprintf("%sの決定機", b.Player),
			Narration: fmt.Sprintf("%s'、%sの%sが決定機（xG %.2f）を迎えるも%s。", fmtMin(b.Minute), teamName, b.Player, b.XG, b.Outcome),
			PlayerIDs: []int{b.PlayerID},
			Viz: &SceneViz{
				Type:     "goal",
				Location: b.Location,
			},
		})
	}

	// Sort by minute
	sort.Slice(scenes, func(i, j int) bool {
		return scenes[i].Minute < scenes[j].Minute
	})

	return scenes
}

func templateGoalTitle(g statsbomb.GoalEvent) string {
	switch g.Type {
	case "own_goal":
		return fmt.Sprintf("オウンゴール（%s）", g.Player)
	case "penalty":
		return fmt.Sprintf("%sがPK成功", g.Player)
	default:
		return fmt.Sprintf("%sがゴール！", g.Player)
	}
}

func templateGoalNarration(g statsbomb.GoalEvent, ms *MatchStory, homeScore, awayScore int) string {
	teamName := teamDisplayName(g.Team, ms)
	min := fmtMin(g.Minute)

	switch g.Type {
	case "own_goal":
		return fmt.Sprintf("%s'、%sのオウンゴール。%sに得点が記録され、スコアは%d-%dに。",
			min, g.Player, teamName, homeScore, awayScore)
	case "penalty":
		return fmt.Sprintf("%s'、%sの%sがPKを決める。スコアは%d-%dに。",
			min, teamName, g.Player, homeScore, awayScore)
	default:
		return fmt.Sprintf("%s'、%sの%sがゴール（xG %.2f）。スコアは%d-%dに。",
			min, teamName, g.Player, g.XG, homeScore, awayScore)
	}
}

func buildPlayers(pm *statsbomb.ParsedMatch) []Player {
	var players []Player
	for _, ps := range pm.PlayerStats {
		players = append(players, Player{
			ID:     ps.PlayerID,
			Name:   ps.Name,
			Pos:    ps.Position,
			Team:   ps.Team,
			Number: ps.Number,
			MatchStats: MatchStats{
				Goals:   ps.Goals,
				Assists: ps.Assists,
				Shots:   ps.Shots,
				XG:      ps.XG,
			},
			Facts:     []Fact{},
			Spotlight: []Spotlight{},
		})
	}
	// Sort: more goals first, then by name
	sort.Slice(players, func(i, j int) bool {
		if players[i].MatchStats.Goals != players[j].MatchStats.Goals {
			return players[i].MatchStats.Goals > players[j].MatchStats.Goals
		}
		return players[i].Name < players[j].Name
	})
	return players
}

func teamDisplayName(side string, ms *MatchStory) string {
	if side == "home" {
		return ms.Home.Name
	}
	return ms.Away.Name
}

func cardJP(card string) string {
	switch card {
	case "Yellow Card":
		return "イエローカード"
	case "Second Yellow":
		return "2枚目のイエロー（退場）"
	case "Red Card":
		return "レッドカード"
	default:
		return card
	}
}

func fmtMin(m int) string {
	return fmt.Sprintf("%d", m)
}
