package main

import (
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/social/internal/store"
)

type application struct {
	config config
	storage store.Storage
}

type databaseConfig struct {
	addr string
	maxOpenConns int
	maxIdleConns int
	maxIdleTime string
}

type config struct {
	addr string
	db databaseConfig
}

func (app *application) mount() http.Handler {
	router := chi.NewRouter()
  // A good base middleware stack
  router.Use(middleware.RequestID)
  router.Use(middleware.ClientIPFromRemoteAddr) // pick one ClientIPFrom* based on your infra, see below
  router.Use(middleware.Logger)
  router.Use(middleware.Recoverer)
	// Set a timeout value on the request context (ctx), that will signal
  // through ctx.Done() that the request has timed out and further
  // processing should be stopped.
  router.Use(middleware.Timeout(60 * time.Second))


	router.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Hello World!"))
	})

	router.Route("/v1", func(r chi.Router) {
		r.Get("/healthz", app.healthCheckHandler)
		r.Get("/health", app.healthCheckHandler)
	})

	return router
}

func (app *application) run(mux http.Handler) error {

	server := &http.Server{
		Addr:         app.config.addr,
		Handler:      mux,
		WriteTimeout: time.Second * 30,
		ReadTimeout:  time.Second * 10,
		IdleTimeout:  time.Minute * 2,
	}

	log.Print("Server running on port", app.config.addr)

	return server.ListenAndServe()
}
