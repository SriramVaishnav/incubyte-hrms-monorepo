package auth

import (
	"context"
	"net/http"

	"github.com/SriramVaishnav/incubyte-hrms-monorepo/apps/api/internal/request"
	"github.com/SriramVaishnav/incubyte-hrms-monorepo/apps/api/internal/respond"
	"github.com/go-chi/chi/v5"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Routes(router chi.Router) {
	router.Post("/signup", accepting(h.service.SignUp))
	router.Post("/resend-code", accepting(h.service.ResendCode))
	router.Post("/verify", startingSession(h.service.Verify))
	router.Post("/login", startingSession(h.service.LogIn))
	router.Post("/demo", respond.Handle(func(w http.ResponseWriter, r *http.Request) error {
		return writeSession(w)(h.service.StartDemo(r.Context()))
	}))
}

func accepting[T any](action func(ctx context.Context, body T) error) http.HandlerFunc {
	return respond.Handle(func(w http.ResponseWriter, r *http.Request) error {
		var body T
		if err := request.DecodeJSON(w, r, &body); err != nil {
			return err
		}
		if err := action(r.Context(), body); err != nil {
			return err
		}
		w.WriteHeader(http.StatusNoContent)
		return nil
	})
}

func startingSession[T any](action func(ctx context.Context, body T) (Session, error)) http.HandlerFunc {
	return respond.Handle(func(w http.ResponseWriter, r *http.Request) error {
		var body T
		if err := request.DecodeJSON(w, r, &body); err != nil {
			return err
		}
		return writeSession(w)(action(r.Context(), body))
	})
}

func writeSession(w http.ResponseWriter) func(Session, error) error {
	return func(session Session, err error) error {
		if err != nil {
			return err
		}
		respond.JSON(w, http.StatusOK, session)
		return nil
	}
}
