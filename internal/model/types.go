package model

// MatchStory is the contract between backend and frontend.
type MatchStory struct {
	MatchID     int       `json:"matchId"`
	Competition string    `json:"competition"`
	Stage       string    `json:"stage"`
	Date        string    `json:"date"`
	Home        TeamInfo  `json:"home"`
	Away        TeamInfo  `json:"away"`
	Intro       []Intro   `json:"intro"`
	Scenes      []Scene   `json:"scenes"`
	Players     []Player  `json:"players"`
	Attribution string    `json:"attribution"`
}

type TeamInfo struct {
	Name  string `json:"name"`
	Code  string `json:"code"`
	Color string `json:"color"`
	Score int    `json:"score"`
}

// Intro slides: context, formation, keymen
type Intro struct {
	Kind     string         `json:"kind"` // "context", "formation", "keymen"
	Title    string         `json:"title,omitempty"`
	Body     string         `json:"body,omitempty"`
	Home     *FormationInfo `json:"home,omitempty"`
	Away     *FormationInfo `json:"away,omitempty"`
	HomePlan string         `json:"homePlan,omitempty"`
	AwayPlan string         `json:"awayPlan,omitempty"`
	Players  []int          `json:"playerIds,omitempty"`
}

type FormationInfo struct {
	Formation string           `json:"formation"`
	Players   []FormationSlot  `json:"players"`
}

type FormationSlot struct {
	Name   string  `json:"name"`
	Pos    string  `json:"pos"`
	Number int     `json:"number"`
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
}

// Scene is one moment in the match story timeline
type Scene struct {
	Minute    int      `json:"minute"`
	Type      string   `json:"type"` // "goal","red","yellow","penalty","bigchance","save"
	Team      string   `json:"team"` // "home" or "away"
	Title     string   `json:"title"`
	Narration string   `json:"narration"`
	PlayerIDs []int    `json:"playerIds"`
	Viz       *SceneViz `json:"viz,omitempty"`
}

type SceneViz struct {
	Type           string    `json:"type"` // "goal","red","score","formation"
	Location       []float64 `json:"location,omitempty"`
	AssistLocation []float64 `json:"assistLocation,omitempty"`
}

// Player in the match story
type Player struct {
	ID         int          `json:"id"`
	Name       string       `json:"name"`
	Pos        string       `json:"pos"`
	Team       string       `json:"team"` // "home" or "away"
	Number     int          `json:"number"`
	MatchStats MatchStats   `json:"matchStats"`
	Facts      []Fact       `json:"facts"`
	Spotlight  []Spotlight  `json:"spotlight"`
}

type MatchStats struct {
	Goals   int     `json:"goals"`
	Assists int     `json:"assists"`
	Shots   int     `json:"shots"`
	XG      float64 `json:"xg"`
}

type Fact struct {
	Text   string `json:"text"`
	Source string `json:"source"`
}

type Spotlight struct {
	Title     string `json:"title"`
	Narration string `json:"narration"`
}
