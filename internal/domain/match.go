package domain

type Match struct {
	ID         int   `json:"id"`
	LeagueID   int   `json:"leagueId"`
	Week       int   `json:"week"`
	HomeTeamID int   `json:"homeTeamId"`
	AwayTeamID int   `json:"awayTeamId"`
	HomeGoals  *int  `json:"homeGoals,omitempty"`
	AwayGoals  *int  `json:"awayGoals,omitempty"`
	Played     bool  `json:"played"`

	HomeTeam *Team `json:"homeTeam,omitempty"`
	AwayTeam *Team `json:"awayTeam,omitempty"`
}

func (m Match) Result() (homeGoals, awayGoals int, ok bool) {
	if !m.Played || m.HomeGoals == nil || m.AwayGoals == nil {
		return 0, 0, false
	}
	return *m.HomeGoals, *m.AwayGoals, true
}
