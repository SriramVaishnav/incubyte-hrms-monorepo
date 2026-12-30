package insight

import (
	"context"
	"fmt"
	"net/http"

	"github.com/SriramVaishnav/incubyte-hrms-monorepo/apps/api/internal/apperr"
	"github.com/SriramVaishnav/incubyte-hrms-monorepo/apps/api/internal/request"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	minimumPeersPerGender = 3
	minimumPeers          = 5
	underpaidRatio        = 0.75
	overpaidRatio         = 1.35
	maximumOutliers       = 100
)

const scopeFilter = `
	(@department_id = 0 OR active_pay.department_id = @department_id)
	AND (@job_level_id = 0 OR active_pay.job_level_id = @job_level_id)
	AND (@country_code = '' OR active_pay.country_code = @country_code)`

type dimension struct {
	join  string
	key   string
	label string
}

var dimensions = map[string]dimension{
	"country":    {"JOIN countries ON countries.code = active_pay.country_code", "countries.code", "countries.name"},
	"department": {"JOIN departments ON departments.id = active_pay.department_id", "departments.id", "departments.name"},
	"level":      {"JOIN job_levels ON job_levels.id = active_pay.job_level_id", "job_levels.id", "job_levels.name"},
}

type Scope struct {
	DepartmentID int
	JobLevelID   int
	CountryCode  string
}

type Overview struct {
	Headcount       int     `json:"headcount"`
	PayrollUSD      float64 `json:"payrollUsd" db:"payroll_usd"`
	AverageUSD      float64 `json:"averageUsd" db:"average_usd"`
	MedianUSD       float64 `json:"medianUsd" db:"median_usd"`
	RatesAsOf       string  `json:"ratesAsOf"`
	RecentRaises    int     `json:"recentRaises"`
	MedianRaiseRate float64 `json:"medianRaisePercent" db:"median_raise_percent"`
}

type Group struct {
	Key        string  `json:"key"`
	Label      string  `json:"label"`
	Headcount  int     `json:"headcount"`
	PayrollUSD float64 `json:"payrollUsd" db:"payroll_usd"`
	P10USD     float64 `json:"p10Usd" db:"p10_usd"`
	P25USD     float64 `json:"p25Usd" db:"p25_usd"`
	MedianUSD  float64 `json:"medianUsd" db:"median_usd"`
	P75USD     float64 `json:"p75Usd" db:"p75_usd"`
	P90USD     float64 `json:"p90Usd" db:"p90_usd"`
}

type GenderGap struct {
	WomenCount         int                   `json:"womenCount"`
	MenCount           int                   `json:"menCount"`
	RawGapPercent      *float64              `json:"rawGapPercent"`
	AdjustedGapPercent *float64              `json:"adjustedGapPercent"`
	ComparedPeople     int                   `json:"comparedPeople"`
	Levels             []GenderGapByJobLevel `json:"levels" db:"-"`
}

type GenderGapByJobLevel struct {
	Code           string   `json:"code"`
	Label          string   `json:"label"`
	WomenMedianUSD *float64 `json:"womenMedianUsd" db:"women_median_usd"`
	MenMedianUSD   *float64 `json:"menMedianUsd" db:"men_median_usd"`
}

type Outlier struct {
	EmployeeID     int64   `json:"employeeId"`
	FullName       string  `json:"fullName"`
	JobTitle       string  `json:"jobTitle"`
	DepartmentName string  `json:"departmentName"`
	CountryName    string  `json:"countryName"`
	JobLevelName   string  `json:"jobLevelName"`
	AmountUSD      float64 `json:"amountUsd" db:"amount_usd"`
	PeerMedianUSD  float64 `json:"peerMedianUsd" db:"peer_median_usd"`
	PeerCount      int     `json:"peerCount"`
	Ratio          float64 `json:"ratio"`
}

type Store struct {
	pool *pgxpool.Pool
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

func ParseScope(r *http.Request) (Scope, error) {
	departmentID, err := request.QueryInt(r, "department", 0)
	if err != nil {
		return Scope{}, err
	}
	jobLevelID, err := request.QueryInt(r, "level", 0)
	if err != nil {
		return Scope{}, err
	}
	return Scope{DepartmentID: departmentID, JobLevelID: jobLevelID, CountryCode: r.URL.Query().Get("country")}, nil
}

func (s *Store) Overview(ctx context.Context, scope Scope) (Overview, error) {
	return queryOne[Overview](ctx, s.pool, `
		WITH scoped AS (
			SELECT employee_id, annual_amount_usd FROM active_pay WHERE `+scopeFilter+`
		), timeline AS (
			SELECT
				employee_id, effective_from, reason, annual_amount_minor, currency_code,
				lag(annual_amount_minor) OVER history AS previous_amount,
				lag(currency_code) OVER history AS previous_currency
			FROM salary_records
			WHERE effective_from <= current_date
			WINDOW history AS (PARTITION BY employee_id ORDER BY effective_from, id)
		), raises AS (
			SELECT (annual_amount_minor::float8 / previous_amount - 1) * 100 AS raise_percent
			FROM timeline JOIN scoped USING (employee_id)
			WHERE effective_from > current_date - 365
			AND reason <> 'correction'
			AND currency_code = previous_currency
			AND annual_amount_minor > previous_amount
		)
		SELECT
			count(*) AS headcount,
			COALESCE(sum(annual_amount_usd), 0)::float8 AS payroll_usd,
			COALESCE(avg(annual_amount_usd), 0)::float8 AS average_usd,
			COALESCE(percentile_cont(0.5) WITHIN GROUP (ORDER BY annual_amount_usd), 0)::float8 AS median_usd,
			(SELECT min(rate_as_of)::text FROM currencies) AS rates_as_of,
			(SELECT count(*) FROM raises) AS recent_raises,
			(SELECT COALESCE(percentile_cont(0.5) WITHIN GROUP (ORDER BY raise_percent), 0) FROM raises) AS median_raise_percent
		FROM scoped`, scope.arguments())
}

func (s *Store) Breakdown(ctx context.Context, by string, scope Scope) ([]Group, error) {
	selected, supported := dimensions[by]
	if !supported {
		return nil, apperr.BadRequest("breakdown must be by country, department or level")
	}
	return queryAll[Group](ctx, s.pool, fmt.Sprintf(`
		SELECT
			%[1]s::text AS key,
			%[2]s AS label,
			count(*) AS headcount,
			sum(annual_amount_usd)::float8 AS payroll_usd,
			percentile_cont(0.10) WITHIN GROUP (ORDER BY annual_amount_usd)::float8 AS p10_usd,
			percentile_cont(0.25) WITHIN GROUP (ORDER BY annual_amount_usd)::float8 AS p25_usd,
			percentile_cont(0.50) WITHIN GROUP (ORDER BY annual_amount_usd)::float8 AS median_usd,
			percentile_cont(0.75) WITHIN GROUP (ORDER BY annual_amount_usd)::float8 AS p75_usd,
			percentile_cont(0.90) WITHIN GROUP (ORDER BY annual_amount_usd)::float8 AS p90_usd
		FROM active_pay %[3]s
		WHERE %[4]s
		GROUP BY %[1]s, %[2]s
		ORDER BY %[1]s`, selected.key, selected.label, selected.join, scopeFilter), scope.arguments())
}

func (s *Store) GenderGap(ctx context.Context, scope Scope) (GenderGap, error) {
	arguments := scope.arguments()
	arguments["minimum_peers"] = minimumPeersPerGender
	gap, err := queryOne[GenderGap](ctx, s.pool, `
		WITH scoped AS (
			SELECT * FROM active_pay WHERE gender IN ('female', 'male') AND `+scopeFilter+`
		), totals AS (
			SELECT
				count(*) FILTER (WHERE gender = 'female') AS women_count,
				count(*) FILTER (WHERE gender = 'male') AS men_count,
				percentile_cont(0.5) WITHIN GROUP (ORDER BY annual_amount_usd) FILTER (WHERE gender = 'female') AS women_median,
				percentile_cont(0.5) WITHIN GROUP (ORDER BY annual_amount_usd) FILTER (WHERE gender = 'male') AS men_median
			FROM scoped
		), peer_groups AS (
			SELECT
				count(*) AS people,
				avg(annual_amount_usd) FILTER (WHERE gender = 'female') / avg(annual_amount_usd) FILTER (WHERE gender = 'male') AS pay_ratio
			FROM scoped
			GROUP BY country_code, department_id, job_level_id
			HAVING count(*) FILTER (WHERE gender = 'female') >= @minimum_peers
			AND count(*) FILTER (WHERE gender = 'male') >= @minimum_peers
		)
		SELECT
			women_count, men_count,
			((1 - women_median / men_median) * 100)::float8 AS raw_gap_percent,
			(SELECT ((1 - sum(pay_ratio * people) / sum(people)) * 100)::float8 FROM peer_groups) AS adjusted_gap_percent,
			(SELECT COALESCE(sum(people), 0)::int FROM peer_groups) AS compared_people
		FROM totals`, arguments)
	if err != nil {
		return GenderGap{}, err
	}
	gap.Levels, err = queryAll[GenderGapByJobLevel](ctx, s.pool, `
		SELECT
			job_levels.code AS code,
			job_levels.name AS label,
			percentile_cont(0.5) WITHIN GROUP (ORDER BY annual_amount_usd) FILTER (WHERE gender = 'female')::float8 AS women_median_usd,
			percentile_cont(0.5) WITHIN GROUP (ORDER BY annual_amount_usd) FILTER (WHERE gender = 'male')::float8 AS men_median_usd
		FROM active_pay JOIN job_levels ON job_levels.id = active_pay.job_level_id
		WHERE `+scopeFilter+`
		GROUP BY job_levels.id
		ORDER BY job_levels.id`, scope.arguments())
	return gap, err
}

func (s *Store) Outliers(ctx context.Context, scope Scope) ([]Outlier, error) {
	arguments := scope.arguments()
	arguments["minimum_peers"] = minimumPeers
	arguments["underpaid_ratio"] = underpaidRatio
	arguments["overpaid_ratio"] = overpaidRatio
	arguments["limit"] = maximumOutliers
	return queryAll[Outlier](ctx, s.pool, `
		WITH peer_groups AS (
			SELECT
				country_code, department_id, job_level_id, count(*) AS peer_count,
				percentile_cont(0.5) WITHIN GROUP (ORDER BY annual_amount_usd) AS peer_median
			FROM active_pay
			WHERE `+scopeFilter+`
			GROUP BY country_code, department_id, job_level_id
			HAVING count(*) >= @minimum_peers
		), compared AS (
			SELECT active_pay.*, peer_count, peer_median, annual_amount_usd / peer_median AS ratio
			FROM active_pay JOIN peer_groups USING (country_code, department_id, job_level_id)
		)
		SELECT
			employees.id AS employee_id,
			employees.first_name || ' ' || employees.last_name AS full_name,
			employees.job_title,
			departments.name AS department_name,
			countries.name AS country_name,
			job_levels.name AS job_level_name,
			annual_amount_usd::float8 AS amount_usd,
			peer_median::float8 AS peer_median_usd,
			peer_count,
			ratio::float8 AS ratio
		FROM compared
		JOIN employees ON employees.id = compared.employee_id
		JOIN departments ON departments.id = compared.department_id
		JOIN countries ON countries.code = compared.country_code
		JOIN job_levels ON job_levels.id = compared.job_level_id
		WHERE ratio < @underpaid_ratio OR ratio > @overpaid_ratio
		ORDER BY abs(ln(ratio::float8)) DESC, employees.id
		LIMIT @limit`, arguments)
}

func (s Scope) arguments() pgx.NamedArgs {
	return pgx.NamedArgs{"department_id": s.DepartmentID, "job_level_id": s.JobLevelID, "country_code": s.CountryCode}
}

func queryOne[T any](ctx context.Context, pool *pgxpool.Pool, query string, arguments pgx.NamedArgs) (T, error) {
	rows, err := pool.Query(ctx, query, arguments)
	if err != nil {
		var empty T
		return empty, err
	}
	return pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[T])
}

func queryAll[T any](ctx context.Context, pool *pgxpool.Pool, query string, arguments pgx.NamedArgs) ([]T, error) {
	rows, err := pool.Query(ctx, query, arguments)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByName[T])
}
