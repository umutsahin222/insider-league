package service

import (
	"math/rand"
	"testing"

	"github.com/umut/insider-league/internal/domain"
)

func TestPoissonSimulator_DeterministicWithSeed(t *testing.T) {
	a := domain.Team{ID: 1, Name: "Strong", Strength: 90}
	b := domain.Team{ID: 2, Name: "Weak", Strength: 60}

	sim1 := NewPoissonSimulator(rand.New(rand.NewSource(42)))
	sim2 := NewPoissonSimulator(rand.New(rand.NewSource(42)))

	for i := 0; i < 50; i++ {
		h1, a1 := sim1.Simulate(a, b)
		h2, a2 := sim2.Simulate(a, b)
		if h1 != h2 || a1 != a2 {
			t.Fatalf("iter %d: same seed produced different results (%d-%d vs %d-%d)", i, h1, a1, h2, a2)
		}
	}
}

func TestPoissonSimulator_StrongerSideScoresMore(t *testing.T) {
	strong := domain.Team{ID: 1, Name: "Strong", Strength: 95}
	weak := domain.Team{ID: 2, Name: "Weak", Strength: 50}

	sim := NewPoissonSimulator(rand.New(rand.NewSource(7)))

	var strongGoals, weakGoals, strongWins, weakWins int
	const n = 2000
	for i := 0; i < n; i++ {
		hg, ag := sim.Simulate(strong, weak)
		strongGoals += hg
		weakGoals += ag
		if hg > ag {
			strongWins++
		} else if ag > hg {
			weakWins++
		}
	}

	if strongGoals <= weakGoals {
		t.Errorf("expected strong side to score more in aggregate: %d vs %d", strongGoals, weakGoals)
	}
	if strongWins <= weakWins {
		t.Errorf("expected strong side to win more often: %d vs %d", strongWins, weakWins)
	}
}

func TestPoissonSimulator_HomeAdvantage(t *testing.T) {
	a := domain.Team{ID: 1, Name: "A", Strength: 75}
	b := domain.Team{ID: 2, Name: "B", Strength: 75}

	sim := NewPoissonSimulator(rand.New(rand.NewSource(123)))

	var homeWinsAtHome, awayWinsAtHome int
	const n = 2000
	for i := 0; i < n; i++ {
		// A always home.
		hg, ag := sim.Simulate(a, b)
		if hg > ag {
			homeWinsAtHome++
		} else if ag > hg {
			awayWinsAtHome++
		}
	}
	if homeWinsAtHome <= awayWinsAtHome {
		t.Errorf("equal-strength match: home should win more (HA=1.15). home=%d, away=%d", homeWinsAtHome, awayWinsAtHome)
	}
}

func TestPoisson_ZeroLambdaReturnsZero(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	if got := poisson(rng, 0); got != 0 {
		t.Errorf("poisson(0) = %d, want 0", got)
	}
}
