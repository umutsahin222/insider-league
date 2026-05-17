package domain

type LeagueStatus string

const (
	LeaguePending    LeagueStatus = "pending"
	LeagueInProgress LeagueStatus = "in_progress"
	LeagueCompleted  LeagueStatus = "completed"
)

type League struct {
	ID          int          `json:"id"`
	Name        string       `json:"name"`
	CurrentWeek int          `json:"currentWeek"`
	TotalWeeks  int          `json:"totalWeeks"`
	Status      LeagueStatus `json:"status"`
}
