package httpapi

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
)

func NewRouter(svc *Service) http.Handler {
	r := chi.NewRouter()

	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{"GET", "POST", "OPTIONS"},
		AllowedHeaders: []string{"Accept", "Authorization", "Content-Type"},
		MaxAge:         300,
	}))

	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	r.Route("/v1", func(r chi.Router) {
		r.Post("/telemetry", svc.handleTelemetry)
		r.Get("/robots/{robotID}/state", svc.handleGetState)

		r.Post("/robots/{robotID}/commands", svc.handleEnqueueCommand)
		r.Get("/commands/poll", svc.handlePollCommand)

		r.Post("/robots/{robotID}/commands/ack", svc.handleAck)
	})

	return r
}
