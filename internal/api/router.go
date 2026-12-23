package api

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/N30A/trakt/internal/auth"
	"github.com/N30A/trakt/internal/device"
	"github.com/N30A/trakt/internal/position"
	"github.com/go-chi/chi/v5"
)

const (
	port            = "8080"
	shutdownTimeout = time.Second * 5
)

type APIRouter struct {
	server          *http.Server
	mux             *chi.Mux
	deviceRepo      *device.DeviceRepo
	positionService *position.PositionService
	authService     *auth.AuthService
}

func NewRouter(deviceRepo *device.DeviceRepo, positionService *position.PositionService, authService *auth.AuthService) *APIRouter {
	mux := chi.NewRouter()
	server := &http.Server{
		Addr:    fmt.Sprintf(":%s", port),
		Handler: mux,
	}
	router := &APIRouter{
		server:          server,
		mux:             mux,
		deviceRepo:      deviceRepo,
		positionService: positionService,
		authService:     authService,
	}

	router.addRoutes()
	return router
}

func (r *APIRouter) ListenAndServe() error {
	slog.Info("api listening on", "port", port)
	if err := r.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}

func (r *APIRouter) Shutdown() error {
	slog.Info("shutting down graceful")
	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := r.server.Shutdown(ctx); err != nil {
		r.server.Close()
		return err
	}
	return nil
}

func (r *APIRouter) addRoutes() {
	r.mux.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	deviceHandler := newDeviceHandler(r.deviceRepo)

	r.mux.Get("/devices", deviceHandler.getDevices)
	r.mux.Get("/devices/{id}", deviceHandler.getDevice)
	r.mux.Post("/devices", deviceHandler.createDevice)
	r.mux.Put("/devices/{id}", deviceHandler.updateDevice)
	r.mux.Delete("/devices/{id}", deviceHandler.deleteDevice)

	positionHandler := newPositionHandler(r.positionService)

	// GET /positions?device_id=1&from=<date>&to=<date>
	// GET /positions?device_id=1&device_id=2&from=<date>&to=<date>
	r.mux.Get("/positions", positionHandler.devicePositions)
	// GET /positions/latest
	r.mux.Get("/positions/latest", positionHandler.latestPositions)

	authHandler := newAuthHandler(r.authService)

	r.mux.Post("/auth/init", authHandler.init)
	r.mux.Post("/auth/login", authHandler.login)
}
