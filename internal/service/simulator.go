package service

import (
	"math"
	"math/rand"
	"sync"

	"github.com/umut/insider-league/internal/domain"
)

// PoissonSimulator generates match scores via a strength-weighted Poisson
// model. The expected goal count (XG) for each side is derived from the
// strength ratio with a home advantage multiplier; the realised score is
// then drawn from a Poisson distribution centred on that XG.
//
// Random source can be injected for deterministic tests; defaults to a
// time-seeded math/rand source guarded by a mutex (safe for concurrent use).
type PoissonSimulator struct {
	HomeAdvantage float64
	BaseGoals     float64

	mu  sync.Mutex
	rng *rand.Rand
}

func NewPoissonSimulator(rng *rand.Rand) *PoissonSimulator {
	if rng == nil {
		rng = rand.New(rand.NewSource(rand.Int63()))
	}
	return &PoissonSimulator{
		HomeAdvantage: 1.15,
		BaseGoals:     1.4,
		rng:           rng,
	}
}

func (s *PoissonSimulator) Simulate(home, away domain.Team) (int, int) {
	hs := float64(home.Strength)
	as := float64(away.Strength)
	if hs <= 0 {
		hs = 1
	}
	if as <= 0 {
		as = 1
	}

	homeXG := s.BaseGoals * (hs / as) * s.HomeAdvantage
	awayXG := s.BaseGoals * (as / hs)

	// Cap XG so a 10:1 strength gap doesn't produce absurd scorelines.
	if homeXG > 5.5 {
		homeXG = 5.5
	}
	if awayXG > 5.5 {
		awayXG = 5.5
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	return poisson(s.rng, homeXG), poisson(s.rng, awayXG)
}

// poisson draws a sample from Poisson(lambda) using Knuth's algorithm.
// Caller must hold the simulator mutex.
func poisson(rng *rand.Rand, lambda float64) int {
	if lambda <= 0 {
		return 0
	}
	l := math.Exp(-lambda)
	k := 0
	p := 1.0
	for {
		k++
		p *= rng.Float64()
		if p <= l {
			return k - 1
		}
		if k > 20 {
			return k - 1
		}
	}
}
