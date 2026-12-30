package employee

import (
	"context"
	"net/http"

	"github.com/SriramVaishnav/incubyte-hrms-monorepo/apps/api/internal/request"
	"github.com/SriramVaishnav/incubyte-hrms-monorepo/apps/api/internal/respond"
	"github.com/go-chi/chi/v5"
)

type Handler struct {
	store *Store
}

func NewHandler(store *Store) *Handler {
	return &Handler{store: store}
}

func (h *Handler) Routes(router chi.Router) {
	router.Get("/", respond.Handle(h.list))
	router.Post("/", respond.Handle(h.create))
	router.Get("/export", respond.Handle(h.exportCSV))
	router.Post("/import", respond.Handle(h.importCSV))
	router.Route("/{id}", func(router chi.Router) {
		router.Get("/", respond.Handle(withID(h.store.Get)))
		router.Put("/", respond.Handle(h.update))
		router.Post("/deactivate", respond.Handle(withID(h.store.Deactivate)))
		router.Post("/reactivate", respond.Handle(withID(h.store.Reactivate)))
		router.Get("/salaries", respond.Handle(withID(h.store.SalaryHistory)))
		router.Post("/salaries", respond.Handle(h.changeSalary))
	})
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) error {
	filter, err := ParseFilter(r)
	if err != nil {
		return err
	}
	page, err := h.store.List(r.Context(), filter)
	if err != nil {
		return err
	}
	respond.JSON(w, http.StatusOK, page)
	return nil
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) error {
	var newEmployee NewEmployee
	if err := request.DecodeJSON(w, r, &newEmployee); err != nil {
		return err
	}
	if err := newEmployee.Validate(); err != nil {
		return err
	}
	created, err := h.store.Create(r.Context(), newEmployee)
	if err != nil {
		return err
	}
	respond.JSON(w, http.StatusCreated, created)
	return nil
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) error {
	var profile Profile
	if err := request.DecodeJSON(w, r, &profile); err != nil {
		return err
	}
	if err := profile.Validate(); err != nil {
		return err
	}
	return withID(func(ctx context.Context, id int64) (Employee, error) {
		return h.store.Update(ctx, id, profile)
	})(w, r)
}

func withID[T any](load func(ctx context.Context, id int64) (T, error)) func(http.ResponseWriter, *http.Request) error {
	return func(w http.ResponseWriter, r *http.Request) error {
		id, err := request.PathID(r, "id")
		if err != nil {
			return err
		}
		result, err := load(r.Context(), id)
		if err != nil {
			return err
		}
		respond.JSON(w, http.StatusOK, result)
		return nil
	}
}
