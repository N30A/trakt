package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/N30A/trakt/internal/api"
	"github.com/N30A/trakt/internal/auth"
	"github.com/N30A/trakt/internal/config"
	"github.com/N30A/trakt/internal/database"
	"github.com/N30A/trakt/internal/device"
	"github.com/N30A/trakt/internal/position"
	"github.com/N30A/trakt/internal/protocol/osmand"
	"github.com/N30A/trakt/internal/server"
	"github.com/N30A/trakt/internal/user"
)

const timeout = time.Second * 5

var (
	wg       sync.WaitGroup
	exitCode = 0
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	poolCtx, poolCancel := context.WithCancel(context.Background())
	pool, err := database.Connect(poolCtx, cfg.DB)
	if err != nil {
		log.Fatal(err)
	}

	deviceRepo := device.NewDeviceRepo(pool)
	positionRepo := position.NewPositionRepo(pool)
	userRepo := user.NewUserRepo(pool)

	positionService := position.NewPositionService(deviceRepo, positionRepo)
	jwtService := auth.NewJWTService(cfg)
	authService := auth.NewAuthService(userRepo, jwtService)

	router := api.NewRouter(deviceRepo, positionService, authService)

	go func() {
		if err := router.ListenAndServe(); err != nil {
			slog.Error("failed to start api", "error", err)
		}
	}()

	servers := []server.Server{
		osmand.New(positionService),
	}

	errChan := make(chan error, len(servers))

	for _, srv := range servers {
		wg.Add(1)
		go func(server server.Server) {
			defer wg.Done()
			if err := server.Start(); err != nil {
				errChan <- fmt.Errorf("%s: %w", server.Name(), err)
			}
		}(srv)
	}

	select {
	case err := <-errChan:
		log.Printf("server startup failed: %v\n", err)
		exitCode = 1
	default:
	}

	<-ctx.Done()
	stop() // reactivate force interrupt

	if err := router.Shutdown(); err != nil {
		slog.Error("failed to gracefully shutdown api", "error", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	for _, server := range servers {
		if err := server.Stop(ctx); err != nil {
			log.Printf("failed to stop %s: %v\n", server.Name(), err)
		}
	}

	wg.Wait()
	slog.Info("closing database connection")
	pool.Close()
	poolCancel()
	os.Exit(exitCode)
}
