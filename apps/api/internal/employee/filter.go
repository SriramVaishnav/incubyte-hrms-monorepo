package employee

import (
	"net/http"
	"strings"

	"github.com/SriramVaishnav/incubyte-hrms-monorepo/apps/api/internal/apperr"
	"github.com/SriramVaishnav/incubyte-hrms-monorepo/apps/api/internal/request"
)

const (
	defaultPageSize = 25
	maxPageSize     = 100
	defaultSort     = "name"
)

const (
	statusActive   = "active"
	statusInactive = "inactive"
	statusAll      = "all"
)

var sortColumns = map[string]string{
	"name":       "employees.last_name %[1]s, employees.first_name %[1]s",
	"department": "departments.name %[1]s",
	"level":      "employees.job_level_id %[1]s",
	"country":    "countries.name %[1]s",
	"hiredOn":    "employees.hired_on %[1]s",
	"salary":     "current_salaries.annual_amount_usd %[1]s NULLS LAST",
}

type Filter struct {
	Search       string
	DepartmentID int
	JobLevelID   int
	CountryCode  string
	Status       string
	Sort         string
	Descending   bool
	Page         int
	PageSize     int
}

func ParseFilter(r *http.Request) (Filter, error) {
	query := r.URL.Query()
	filter := Filter{
		Search:      strings.TrimSpace(query.Get("search")),
		CountryCode: query.Get("country"),
		Status:      valueOr(query.Get("status"), statusActive),
		Sort:        valueOr(query.Get("sort"), defaultSort),
		Descending:  query.Get("order") == "desc",
	}

	numbers := []struct {
		name     string
		fallback int
		target   *int
	}{
		{"department", 0, &filter.DepartmentID},
		{"level", 0, &filter.JobLevelID},
		{"page", 1, &filter.Page},
		{"pageSize", defaultPageSize, &filter.PageSize},
	}
	for _, number := range numbers {
		value, err := request.QueryInt(r, number.name, number.fallback)
		if err != nil {
			return Filter{}, err
		}
		*number.target = value
	}

	if _, supported := sortColumns[filter.Sort]; !supported {
		return Filter{}, apperr.BadRequest("sort is not supported")
	}
	if filter.Status != statusActive && filter.Status != statusInactive && filter.Status != statusAll {
		return Filter{}, apperr.BadRequest("status is not supported")
	}
	filter.Page = max(filter.Page, 1)
	filter.PageSize = min(max(filter.PageSize, 1), maxPageSize)
	return filter, nil
}

func (f Filter) searchPattern() string {
	if f.Search == "" {
		return ""
	}
	return "%" + strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(f.Search) + "%"
}

func valueOr(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}
