package employee

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/SriramVaishnav/incubyte-hrms-monorepo/apps/api/internal/apperr"
	"github.com/SriramVaishnav/incubyte-hrms-monorepo/apps/api/internal/auth"
	"github.com/SriramVaishnav/incubyte-hrms-monorepo/apps/api/internal/request"
	"github.com/jackc/pgx/v5"
)

const maxNoteLength = 500

var changeReasons = []string{"annual_review", "promotion", "market_adjustment", "correction"}

type SalaryRecord struct {
	ID                int64    `json:"id"`
	AnnualAmountMinor int64    `json:"annualAmountMinor"`
	CurrencyCode      string   `json:"currencyCode"`
	MinorUnitDigits   int      `json:"minorUnitDigits"`
	EffectiveFrom     string   `json:"effectiveFrom"`
	Reason            string   `json:"reason"`
	Note              string   `json:"note"`
	ChangePercent     *float64 `json:"changePercent"`
	IsCurrent         bool     `json:"isCurrent"`
	ChangedBy         *string  `json:"changedBy"`
}

type SalaryChange struct {
	AnnualAmountMinor int64  `json:"annualAmountMinor"`
	EffectiveFrom     string `json:"effectiveFrom"`
	Reason            string `json:"reason"`
	Note              string `json:"note"`
}

func (c *SalaryChange) Validate() error {
	c.Note = strings.TrimSpace(c.Note)
	fields := map[string]string{}
	checkAmount(fields, c.AnnualAmountMinor)
	checkDate(fields, "effectiveFrom", c.EffectiveFrom)
	if !slices.Contains(changeReasons, c.Reason) {
		fields["reason"] = "is not supported"
	}
	if len([]rune(c.Note)) > maxNoteLength {
		fields["note"] = "is too long"
	}
	return asError(fields)
}

func (s *Store) SalaryHistory(ctx context.Context, employeeID int64) ([]SalaryRecord, error) {
	if _, err := s.Get(ctx, employeeID); err != nil {
		return nil, err
	}
	rows, err := s.pool.Query(ctx, `
		SELECT
			salary_records.id, annual_amount_minor, currency_code, minor_unit_digits,
			effective_from::text AS effective_from, reason, note,
			CASE WHEN currency_code = lag(currency_code) OVER timeline
				THEN round((annual_amount_minor::numeric / lag(annual_amount_minor) OVER timeline - 1) * 100, 1)::float8
			END AS change_percent,
			salary_records.id = first_value(salary_records.id) OVER (
				ORDER BY effective_from <= current_date DESC, effective_from DESC, salary_records.id DESC
			) AND effective_from <= current_date AS is_current,
			users.name AS changed_by
		FROM salary_records
		JOIN currencies ON currencies.code = currency_code
		LEFT JOIN users ON users.id = salary_records.created_by
		WHERE employee_id = $1
		WINDOW timeline AS (ORDER BY effective_from, salary_records.id)
		ORDER BY effective_from DESC, salary_records.id DESC`, employeeID)
	if err != nil {
		return nil, fmt.Errorf("read salary history: %w", err)
	}
	return pgx.CollectRows(rows, pgx.RowToStructByName[SalaryRecord])
}

func (s *Store) ChangeSalary(ctx context.Context, employeeID int64, change SalaryChange) error {
	target, err := s.Get(ctx, employeeID)
	if err != nil {
		return err
	}
	if !target.IsActive {
		return apperr.Conflict("reactivate this employee before changing their salary")
	}
	if change.EffectiveFrom < target.HiredOn {
		return apperr.Invalid(map[string]string{"effectiveFrom": "must be on or after the hire date"})
	}
	_, err = s.pool.Exec(ctx, `
		INSERT INTO salary_records (employee_id, annual_amount_minor, currency_code, effective_from, reason, note, created_by)
		SELECT $1, $2, countries.currency_code, $3::date, $4, $5, $6
		FROM employees JOIN countries ON countries.code = employees.country_code
		WHERE employees.id = $1`,
		employeeID, change.AnnualAmountMinor, change.EffectiveFrom, change.Reason, change.Note, auth.UserID(ctx))
	return err
}

func (h *Handler) changeSalary(w http.ResponseWriter, r *http.Request) error {
	var change SalaryChange
	if err := request.DecodeJSON(w, r, &change); err != nil {
		return err
	}
	if err := change.Validate(); err != nil {
		return err
	}
	return withID(func(ctx context.Context, id int64) (Employee, error) {
		if err := h.store.ChangeSalary(ctx, id, change); err != nil {
			return Employee{}, err
		}
		return h.store.Get(ctx, id)
	})(w, r)
}
