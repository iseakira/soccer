package statsbomb

// ---------- Competitions ----------

type Competition struct {
	CompetitionID   int    `json:"competition_id"`
	SeasonID        int    `json:"season_id"`
	CompetitionName string `json:"competition_name"`
	SeasonName      string `json:"season_name"`
}

// ---------- Matches ----------

type MatchTeam struct {
	TeamID   int    `json:"home_team_id,omitempty"`
	TeamName string `json:"home_team_name,omitempty"`
}

type MatchRaw struct {
	MatchID          int              `json:"match_id"`
	MatchDate        string           `json:"match_date"`
	HomeTeam         map[string]any   `json:"home_team"`
	AwayTeam         map[string]any   `json:"away_team"`
	HomeScore        int              `json:"home_score"`
	AwayScore        int              `json:"away_score"`
	CompetitionStage map[string]any   `json:"competition_stage"`
	Competition      map[string]any   `json:"competition"`
}

func (m MatchRaw) HomeTeamName() string {
	if v, ok := m.HomeTeam["home_team_name"].(string); ok {
		return v
	}
	return ""
}

func (m MatchRaw) AwayTeamName() string {
	if v, ok := m.AwayTeam["away_team_name"].(string); ok {
		return v
	}
	return ""
}

func (m MatchRaw) HomeTeamID() int {
	if v, ok := m.HomeTeam["home_team_id"].(float64); ok {
		return int(v)
	}
	return 0
}

func (m MatchRaw) AwayTeamID() int {
	if v, ok := m.AwayTeam["away_team_id"].(float64); ok {
		return int(v)
	}
	return 0
}

func (m MatchRaw) StageName() string {
	if v, ok := m.CompetitionStage["name"].(string); ok {
		return v
	}
	return ""
}

func (m MatchRaw) CompetitionName() string {
	if v, ok := m.Competition["competition_name"].(string); ok {
		return v
	}
	return ""
}

// ---------- Events ----------

type Event struct {
	ID        string         `json:"id"`
	Type      NamedRef       `json:"type"`
	Minute    int            `json:"minute"`
	Second    int            `json:"second"`
	Period    int            `json:"period"`
	Team      NamedRef       `json:"team"`
	Player    *NamedRef      `json:"player,omitempty"`
	Location  []float64      `json:"location,omitempty"`
	Tactics   *Tactics       `json:"tactics,omitempty"`
	Shot      *ShotDetail    `json:"shot,omitempty"`
	Foul      *FoulDetail    `json:"foul_committed,omitempty"`
	BadBehav  *BadBehaviour  `json:"bad_behaviour,omitempty"`
	Sub       *Substitution  `json:"substitution,omitempty"`
}

type NamedRef struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type Tactics struct {
	Formation int            `json:"formation"`
	Lineup    []TacticsPlayer `json:"lineup"`
}

type TacticsPlayer struct {
	Player       NamedRef `json:"player"`
	Position     NamedRef `json:"position"`
	JerseyNumber int      `json:"jersey_number"`
}

type ShotDetail struct {
	Outcome     *NamedRef `json:"outcome,omitempty"`
	Type        *NamedRef `json:"type,omitempty"`
	StatsbombXG float64   `json:"statsbomb_xg"`
	EndLocation []float64 `json:"end_location,omitempty"`
}

type FoulDetail struct {
	Card *NamedRef `json:"card,omitempty"`
}

type BadBehaviour struct {
	Card *NamedRef `json:"card,omitempty"`
}

type Substitution struct {
	Replacement NamedRef `json:"replacement"`
}

// ---------- Lineups ----------

type LineupTeam struct {
	TeamID   int            `json:"team_id"`
	TeamName string         `json:"team_name"`
	Lineup   []LineupPlayer `json:"lineup"`
}

type LineupPlayer struct {
	PlayerID       int            `json:"player_id"`
	PlayerName     string         `json:"player_name"`
	PlayerNickname *string        `json:"player_nickname"`
	JerseyNumber   int            `json:"jersey_number"`
	Country        NamedRef       `json:"country"`
	Positions      []LineupPos    `json:"positions"`
}

type LineupPos struct {
	PositionID  int    `json:"position_id"`
	Position    string `json:"position"`
	From        string `json:"from"`
	To          string `json:"to"`
	FromPeriod  int    `json:"from_period"`
	ToPeriod    int    `json:"to_period"`
	StartReason string `json:"start_reason"`
	EndReason   string `json:"end_reason"`
}
