package server

import (
	"net/http"
	"time"

	"github.com/SriramVaishnav/incubyte-hrms-monorepo/apps/api/internal/apperr"
	"github.com/SriramVaishnav/incubyte-hrms-monorepo/apps/api/internal/auth"
	"github.com/SriramVaishnav/incubyte-hrms-monorepo/apps/api/internal/employee"
	"github.com/SriramVaishnav/incubyte-hrms-monorepo/apps/api/internal/insight"
	"github.com/SriramVaishnav/incubyte-hrms-monorepo/apps/api/internal/reference"
	"github.com/SriramVaishnav/incubyte-hrms-monorepo/apps/api/internal/respond"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
)

const requestTimeout = 30 * time.Second

func NewRouter(pool *pgxpool.Pool, tokens *auth.Tokens, sender auth.CodeSender, codeSecret string) http.Handler {
	router := chi.NewRouter()
	router.Use(middleware.RequestID)
	router.Use(middleware.Logger)
	router.Use(middleware.Recoverer)
	router.Use(middleware.Timeout(requestTimeout))

	router.NotFound(func(w http.ResponseWriter, r *http.Request) {
		respond.Error(w, r, apperr.NotFound("route not found"))
	})
	router.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		respond.Error(w, r, apperr.New(http.StatusMethodNotAllowed, "method not allowed"))
	})

	router.Get("/health", handleHealth)
	router.Route("/api/v1", func(router chi.Router) {
		router.Route("/auth", auth.NewHandler(auth.NewService(pool, tokens, sender, codeSecret)).Routes)
		router.Group(func(router chi.Router) {
			router.Use(tokens.Require)
			router.Get("/reference", reference.Handler(pool))
			router.Route("/employees", employee.NewHandler(employee.NewStore(pool)).Routes)
			router.Route("/insights", insight.NewHandler(insight.NewStore(pool)).Routes)
		})
	})

	return router
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	respond.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
