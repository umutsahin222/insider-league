package domain

type Standing struct {
	TeamID         int    `json:"teamId"`
	TeamName       string `json:"teamName"`
	Played         int    `json:"played"`
	Won            int    `json:"won"`
	Drawn          int    `json:"drawn"`
	Lost           int    `json:"lost"`
	GoalsFor       int    `json:"goalsFor"`
	GoalsAgainst   int    `json:"goalsAgainst"`
	GoalDifference int    `json:"goalDifference"`
	Points         int    `json:"points"`
}

type ChampionshipOdds struct {
	TeamID     int     `json:"teamId"`
	TeamName   string  `json:"teamName"`
	Percentage float64 `json:"percentage"`
}
