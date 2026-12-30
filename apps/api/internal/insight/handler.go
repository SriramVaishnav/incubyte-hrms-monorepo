package insight

import (
	"context"
	"net/http"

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
	router.Get("/overview", scoped(h.store.Overview))
	router.Get("/gender-gap", scoped(h.store.GenderGap))
	router.Get("/outliers", scoped(h.store.Outliers))
	router.Get("/breakdown/{by}", func(w http.ResponseWriter, r *http.Request) {
		scoped(func(ctx context.Context, scope Scope) ([]Group, error) {
			return h.store.Breakdown(ctx, chi.URLParam(r, "by"), scope)
		})(w, r)
	})
}

func scoped[T any](load func(ctx context.Context, scope Scope) (T, error)) http.HandlerFunc {
	return respond.Handle(func(w http.ResponseWriter, r *http.Request) error {
		scope, err := ParseScope(r)
		if err != nil {
			return err
		}
		result, err := load(r.Context(), scope)
		if err != nil {
			return err
		}
		respond.JSON(w, http.StatusOK, result)
		return nil
	})
}
