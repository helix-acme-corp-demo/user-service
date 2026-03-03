package main

import (
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/helix-acme-corp-demo/authtokens"
	"github.com/helix-acme-corp-demo/cachex"
	"github.com/helix-acme-corp-demo/logpipe"

	"github.com/helix-acme-corp-demo/user-service/config"
	"github.com/helix-acme-corp-demo/user-service/internal/handler"
	"github.com/helix-acme-corp-demo/user-service/internal/store"
)

func main() {
	cfg := config.Load()
	logger := logpipe.New()

	secret := []byte(cfg.JWTSecret)
	issuer := authtokens.NewIssuer(
		authtokens.WithSecret(secret),
		authtokens.WithDefaultTTL(24*time.Hour),
	)
	validator := authtokens.NewValidator(authtokens.WithSecret(secret))

	cache := cachex.Memory(
		cachex.WithDefaultTTL(5*time.Minute),
		cachex.WithMaxSize(1000),
	)

	userStore := store.New()
	authHandler := handler.NewAuth(userStore, issuer, validator, logger)
	userHandler := handler.NewUser(userStore, cache, logger)

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(logpipe.Middleware(logger))
	r.Use(middleware.Recoverer)

	r.Get("/health", handler.Health())
	r.Post("/login", authHandler.Login())
	r.Post("/users", userHandler.Create())
	r.Get("/users", userHandler.List())
	r.Get("/users/{id}", userHandler.Get())
	r.Delete("/users/{id}", userHandler.Delete())

	logger.Info("starting user-service", logpipe.String("port", cfg.Port))
	http.ListenAndServe(fmt.Sprintf(":%s", cfg.Port), r)
}
