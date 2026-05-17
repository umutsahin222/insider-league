package service

import "testing"

func TestFixtureGenerator_DoubleRoundRobin(t *testing.T) {
	g := NewFixtureGenerator()
	teamIDs := []int{1, 2, 3, 4, 5, 6}
	matches := g.Generate(99, teamIDs)

	n := len(teamIDs)
	expectedTotal := n * (n - 1)
	if got := len(matches); got != expectedTotal {
		t.Fatalf("expected %d matches, got %d", expectedTotal, got)
	}

	weeks := map[int]int{}
	for _, m := range matches {
		if m.HomeTeamID == m.AwayTeamID {
			t.Fatalf("self-match: %+v", m)
		}
		if m.LeagueID != 99 {
			t.Fatalf("wrong leagueId: %d", m.LeagueID)
		}
		weeks[m.Week]++
	}

	wantWeeks := 2 * (n - 1)
	if len(weeks) != wantWeeks {
		t.Fatalf("expected %d distinct weeks, got %d", wantWeeks, len(weeks))
	}
	for w, c := range weeks {
		if c != n/2 {
			t.Errorf("week %d has %d matches, want %d", w, c, n/2)
		}
	}

	type pair struct{ a, b int }
	seen := map[pair]int{}
	for _, m := range matches {
		seen[pair{m.HomeTeamID, m.AwayTeamID}]++
	}
	for p, c := range seen {
		if c != 1 {
			t.Errorf("pair %v played %d times, want 1", p, c)
		}
	}

	// Each ordered pair (home, away) exactly once → each team has exactly n-1 home and n-1 away games.
	homeCount := map[int]int{}
	awayCount := map[int]int{}
	for _, m := range matches {
		homeCount[m.HomeTeamID]++
		awayCount[m.AwayTeamID]++
	}
	for _, id := range teamIDs {
		if homeCount[id] != n-1 {
			t.Errorf("team %d home count = %d, want %d", id, homeCount[id], n-1)
		}
		if awayCount[id] != n-1 {
			t.Errorf("team %d away count = %d, want %d", id, awayCount[id], n-1)
		}
	}
}

func TestTotalWeeks(t *testing.T) {
	cases := map[int]int{4: 6, 6: 10, 8: 14}
	for in, want := range cases {
		if got := TotalWeeks(in); got != want {
			t.Errorf("TotalWeeks(%d) = %d, want %d", in, got, want)
		}
	}
}
