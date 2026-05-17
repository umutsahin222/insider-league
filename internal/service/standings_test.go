package service

import (
	"testing"

	"github.com/umut/insider-league/internal/domain"
)

func TestStandings_PremierLeagueRules(t *testing.T) {
	teams := []domain.Team{
		{ID: 1, Name: "Alpha"},
		{ID: 2, Name: "Bravo"},
		{ID: 3, Name: "Charlie"},
	}

	hg := func(x int) *int { return &x }

	matches := []domain.Match{
		// Alpha beats Bravo 3-1
		{ID: 1, LeagueID: 1, Week: 1, HomeTeamID: 1, AwayTeamID: 2, HomeGoals: hg(3), AwayGoals: hg(1), Played: true},
		// Charlie draws Alpha 2-2
		{ID: 2, LeagueID: 1, Week: 1, HomeTeamID: 3, AwayTeamID: 1, HomeGoals: hg(2), AwayGoals: hg(2), Played: true},
		// Bravo beats Charlie 1-0
		{ID: 3, LeagueID: 1, Week: 2, HomeTeamID: 2, AwayTeamID: 3, HomeGoals: hg(1), AwayGoals: hg(0), Played: true},
	}

	calc := NewStandingsCalculator()
	got := calc.Calculate(teams, matches)

	if len(got) != 3 {
		t.Fatalf("expected 3 rows, got %d", len(got))
	}

	// Expected: Alpha 4pts (W,D), Bravo 3pts (W,L), Charlie 1pt (D,L)
	want := []struct {
		name   string
		pts    int
		played int
	}{
		{"Alpha", 4, 2},
		{"Bravo", 3, 2},
		{"Charlie", 1, 2},
	}

	for i, w := range want {
		if got[i].TeamName != w.name {
			t.Errorf("row %d: name = %q, want %q", i, got[i].TeamName, w.name)
		}
		if got[i].Points != w.pts {
			t.Errorf("row %d (%s): points = %d, want %d", i, w.name, got[i].Points, w.pts)
		}
		if got[i].Played != w.played {
			t.Errorf("row %d (%s): played = %d, want %d", i, w.name, got[i].Played, w.played)
		}
	}

	gdSum := 0
	for _, s := range got {
		gdSum += s.GoalDifference
	}
	if gdSum != 0 {
		t.Errorf("sum of GD = %d, want 0", gdSum)
	}
}
