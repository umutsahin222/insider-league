package service

import "github.com/umut/insider-league/internal/domain"

// FixtureGenerator produces a double round-robin schedule using the
// "circle method": one team is fixed and the rest rotate. The second leg
// repeats the first leg's pairings with home/away reversed, so every team
// plays every other team exactly twice (once at home, once away).
type FixtureGenerator struct{}

func NewFixtureGenerator() *FixtureGenerator {
	return &FixtureGenerator{}
}

func (g *FixtureGenerator) Generate(leagueID int, teamIDs []int) []domain.Match {
	n := len(teamIDs)
	if n < 2 || n%2 != 0 {
		return nil
	}

	rounds := n - 1
	half := n / 2

	rotating := make([]int, n-1)
	copy(rotating, teamIDs[:n-1])
	fixed := teamIDs[n-1]

	matches := make([]domain.Match, 0, n*(n-1))

	for r := 0; r < rounds; r++ {
		week := r + 1

		home, away := fixed, rotating[0]
		if r%2 == 1 {
			home, away = rotating[0], fixed
		}
		matches = append(matches, domain.Match{
			LeagueID:   leagueID,
			Week:       week,
			HomeTeamID: home,
			AwayTeamID: away,
		})

		for k := 1; k < half; k++ {
			a, b := rotating[k], rotating[len(rotating)-k]
			if k%2 == 1 {
				a, b = b, a
			}
			matches = append(matches, domain.Match{
				LeagueID:   leagueID,
				Week:       week,
				HomeTeamID: a,
				AwayTeamID: b,
			})
		}

		last := rotating[len(rotating)-1]
		copy(rotating[1:], rotating[:len(rotating)-1])
		rotating[0] = last
	}

	firstLeg := len(matches)
	for i := 0; i < firstLeg; i++ {
		m := matches[i]
		matches = append(matches, domain.Match{
			LeagueID:   leagueID,
			Week:       m.Week + rounds,
			HomeTeamID: m.AwayTeamID,
			AwayTeamID: m.HomeTeamID,
		})
	}

	return matches
}

func TotalWeeks(teamCount int) int {
	if teamCount < 2 || teamCount%2 != 0 {
		return 0
	}
	return 2 * (teamCount - 1)
}
