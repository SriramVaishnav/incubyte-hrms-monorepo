package reference

import (
	"context"
	"net/http"

	"github.com/SriramVaishnav/incubyte-hrms-monorepo/apps/api/internal/respond"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Country struct {
	Code            string `json:"code"`
	Name            string `json:"name"`
	CurrencyCode    string `json:"currencyCode"`
	MinorUnitDigits int    `json:"minorUnitDigits"`
}

type Department struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type JobLevel struct {
	ID   int    `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

type Data struct {
	Countries   []Country    `json:"countries"`
	Departments []Department `json:"departments"`
	JobLevels   []JobLevel   `json:"jobLevels"`
}

func Load(ctx context.Context, pool *pgxpool.Pool) (Data, error) {
	var data Data
	var err error
	if data.Countries, err = collect[Country](ctx, pool, `
		SELECT countries.code, countries.name, currency_code, minor_unit_digits
		FROM countries JOIN currencies ON currencies.code = currency_code
		ORDER BY countries.name`); err != nil {
		return Data{}, err
	}
	if data.Departments, err = collect[Department](ctx, pool, `SELECT id, name FROM departments ORDER BY name`); err != nil {
		return Data{}, err
	}
	if data.JobLevels, err = collect[JobLevel](ctx, pool, `SELECT id, code, name FROM job_levels ORDER BY id`); err != nil {
		return Data{}, err
	}
	return data, nil
}

func Handler(pool *pgxpool.Pool) http.HandlerFunc {
	return respond.Handle(func(w http.ResponseWriter, r *http.Request) error {
		data, err := Load(r.Context(), pool)
		if err != nil {
			return err
		}
		respond.JSON(w, http.StatusOK, data)
		return nil
	})
}

func collect[T any](ctx context.Context, pool *pgxpool.Pool, query string) ([]T, error) {
	rows, err := pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[T])
}
