package main

import (
	"context"
	"errors"
	"log"
	"math/rand"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"

	"github.com/umut/insider-league/internal/config"
	"github.com/umut/insider-league/internal/db"
	"github.com/umut/insider-league/internal/handler"
	"github.com/umut/insider-league/internal/repository/postgres"
	"github.com/umut/insider-league/internal/service"
)

func main() {
	_ = godotenv.Load()

	cfg := config.Load()

	rootCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := db.NewPool(rootCtx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("db connect: %v", err)
	}
	defer pool.Close()

	if err := db.RunMigrations(rootCtx, pool); err != nil {
		log.Fatalf("run migrations: %v", err)
	}

	teamRepo := postgres.NewTeamRepo(pool)
	matchRepo := postgres.NewMatchRepo(pool)
	leagueRepo := postgres.NewLeagueRepo(pool)

	fixtures := service.NewFixtureGenerator()
	simulator := service.NewPoissonSimulator(rand.New(rand.NewSource(time.Now().UnixNano())))
	standings := service.NewStandingsCalculator()

	leagueSvc := service.NewLeagueService(
		leagueRepo, matchRepo, teamRepo,
		fixtures, simulator, standings,
	)
	predictor := service.NewMonteCarloPredictor(matchRepo, leagueRepo, teamRepo, standings)

	leagueHandler := handler.NewLeagueHandler(teamRepo, leagueSvc, predictor)
	matchHandler := handler.NewMatchHandler(leagueSvc, predictor)

	router := handler.NewRouter(leagueHandler, matchHandler)

	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("insider-league listening on %s", cfg.HTTPAddr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("http server: %v", err)
		}
	}()

	<-rootCtx.Done()
	log.Println("shutting down...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown error: %v", err)
	}
}
